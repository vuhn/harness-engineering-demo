package integration

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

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

// The api command against a seeded Postgres.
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
	// sign-in asks OpenFGA nothing, so nothing listens here
	client := apiv1.NewAuthServiceClient(startAPI(t, url, openfga.Config{APIURL: "http://127.0.0.1:1", APIToken: "k",
		StoreID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", ModelID: "01ARZ3NDEKTSV4RRFFQ69G5FAW"}))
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
