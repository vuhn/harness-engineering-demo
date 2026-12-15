package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// the hash of "demo-password" in seeds/00001_identity.sql
const demoHash = "$argon2id$v=19$m=65536,t=3,p=2$eELOEAfGBgheZAqXNj4ttw$IjfAIkmlgwmbjeiboCrnIKNExT0DvKIQgXLd6vCTIH8"

func serveSignIn(t *testing.T, srv *grpc.Server) apiv1.AuthServiceClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return apiv1.NewAuthServiceClient(conn)
}

// signIn sends one attempt as the gateway would for the client address.
func signIn(t *testing.T, client apiv1.AuthServiceClient, address, username, password string) (*apiv1.SignInResponse, codes.Code) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-forwarded-for", address)
	resp, err := client.SignIn(ctx, &apiv1.SignInRequest{Username: username, Password: password})
	return resp, status.Code(err)
}

type signInStep struct {
	address  string
	username string
	password string
	wantCode codes.Code
}

// checkToken verifies the token as T4 will have to: signed by the configured
// secret with HS256, from this issuer, for the user.
func checkToken(t *testing.T, token, userID string) {
	t.Helper()
	var claims gojwt.RegisteredClaims
	_, err := gojwt.ParseWithClaims(token, &claims, func(*gojwt.Token) (any, error) { return []byte(testSecret), nil },
		gojwt.WithValidMethods([]string{"HS256"}), gojwt.WithExpirationRequired())
	if err != nil {
		t.Fatal(err)
	}
	if claims.Issuer != "knowledge-hub-api" || claims.Subject != userID {
		t.Errorf("iss %q sub %q, want knowledge-hub-api %q", claims.Issuer, claims.Subject, userID)
	}
}

// runSteps sends the steps in order and checks that only a success answers a token.
func runSteps(t *testing.T, client apiv1.AuthServiceClient, steps []signInStep) {
	t.Helper()
	for i, s := range steps {
		resp, code := signIn(t, client, s.address, s.username, s.password)
		hasToken := strings.Count(resp.GetAccessToken(), ".") == 2 && resp.GetExpiresIn() == 3600
		if code != s.wantCode || hasToken != (s.wantCode == codes.OK) {
			t.Fatalf("step %d (%s): code %v, token %v; want %v", i, s.username, code, hasToken, s.wantCode)
		}
	}
}

func repeat(n int, s signInStep) []signInStep {
	steps := make([]signInStep, n)
	for i := range steps {
		steps[i] = s
	}
	return steps
}

func mockedSignIn(t *testing.T, find func(ctx context.Context, username string) (*model.User, error)) apiv1.AuthServiceClient {
	t.Helper()
	users := gatewaymocks.NewMockUserRepository(gomock.NewController(t))
	users.EXPECT().FindUser(gomock.Any(), gomock.Any()).DoAndReturn(find).AnyTimes()
	srv, err := newServer(config{tokenSecret: testSecret}, stores{users: users}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return serveSignIn(t, srv)
}

func oneUser(_ context.Context, username string) (*model.User, error) {
	if !strings.EqualFold(username, "admin") {
		return nil, nil
	}
	return &model.User{ID: "u1", PasswordHash: demoHash, Status: model.UserActive}, nil
}

func TestSignInEndToEnd(t *testing.T) {
	client := mockedSignIn(t, oneUser)
	wrong := signInStep{address: "10.0.0.1", username: "Admin", password: "wrong", wantCode: codes.Unauthenticated}

	steps := []signInStep{
		{address: "10.0.0.1", username: "ADMIN", password: "demo-password", wantCode: codes.OK},
		{address: "10.0.0.1", username: "nobody", password: "demo-password", wantCode: codes.Unauthenticated},
		{address: "10.0.0.1", username: "admin", password: "", wantCode: codes.InvalidArgument},
		{address: "10.0.0.1", username: "admin", password: strings.Repeat("x", 129), wantCode: codes.InvalidArgument},
	}
	resp, _ := signIn(t, client, "10.0.0.3", "admin", "demo-password")
	checkToken(t, resp.GetAccessToken(), "u1")

	steps = append(steps, repeat(5, wrong)...)
	steps = append(steps,
		// closed for this username and address, even with the right password
		signInStep{address: "10.0.0.1", username: "admin", password: "demo-password", wantCode: codes.ResourceExhausted},
		// the client's own x-forwarded-for entries change nothing
		signInStep{address: "9.9.9.9, 10.0.0.1", username: "admin", password: "demo-password", wantCode: codes.ResourceExhausted},
		signInStep{address: "10.0.0.2", username: "admin", password: "demo-password", wantCode: codes.OK},
	)
	runSteps(t, client, steps)
}

// T3.tla BoundedFailures through the real limiter and argon2: with one attempt
// left, wrong passwords sent at once get one verdict between them. The four
// failures come first because the four slots alone would hide the race.
func TestSignInConcurrentWrongPasswords(t *testing.T) {
	client := mockedSignIn(t, oneUser)
	runSteps(t, client, repeat(4, signInStep{address: "10.0.0.1", username: "admin", password: "wrong", wantCode: codes.Unauthenticated}))
	var mu sync.Mutex
	got := map[codes.Code]int{}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			_, code := signIn(t, client, "10.0.0.1", "admin", "wrong")
			mu.Lock()
			defer mu.Unlock()
			got[code]++
		})
	}
	wg.Wait()

	if got[codes.Unauthenticated] != 1 || got[codes.ResourceExhausted] != 19 {
		t.Errorf("codes = %v, want one Unauthenticated and 19 ResourceExhausted", got)
	}
}

func TestSignInStoreDown(t *testing.T) {
	client := mockedSignIn(t, func(context.Context, string) (*model.User, error) {
		return nil, errors.New("connection refused")
	})

	// not counted as failures, so never 429
	runSteps(t, client, repeat(8, signInStep{address: "10.0.0.1", username: "admin", password: "x", wantCode: codes.Unavailable}))
}

// The real composition root against a seeded Postgres.
func TestIntegrationSignIn(t *testing.T) {
	url := postgrestest.NewDatabase(t, "../../migrations")
	postgrestest.Seed(t, url, "../../seeds")
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("UPDATE users SET status = 'deactivated' WHERE username = 'david'"); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(func(k string) string {
		return map[string]string{"DATABASE_URL": url, "AUTH_TOKEN_SECRET": testSecret,
			// sign-in asks OpenFGA nothing, so nothing listens here
			"FGA_API_URL": "http://127.0.0.1:1", "FGA_API_TOKEN": "k",
			"FGA_STORE_ID": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "FGA_MODEL_ID": "01ARZ3NDEKTSV4RRFFQ69G5FAW"}[k]
	})
	if err != nil {
		t.Fatal(err)
	}
	srv, closeStore, err := build(context.Background(), *cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeStore)
	client := serveSignIn(t, srv)
	var adminID string
	if err := db.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	resp, _ := signIn(t, client, "10.0.0.3", "admin", "demo-password")
	checkToken(t, resp.GetAccessToken(), adminID)

	steps := []signInStep{
		{address: "10.0.0.1", username: "Admin", password: "demo-password", wantCode: codes.OK},
		{address: "10.0.0.1", username: "david", password: "demo-password", wantCode: codes.Unauthenticated},
		{address: "10.0.0.1", username: "nobody", password: "demo-password", wantCode: codes.Unauthenticated},
		{address: "10.0.0.1", username: "admin\x00", password: "demo-password", wantCode: codes.Unauthenticated},
	}
	steps = append(steps, repeat(5, signInStep{address: "10.0.0.1", username: "admin", password: "wrong", wantCode: codes.Unauthenticated})...)
	steps = append(steps, signInStep{address: "10.0.0.1", username: "admin", password: "demo-password", wantCode: codes.ResourceExhausted})
	runSteps(t, client, steps)
}
