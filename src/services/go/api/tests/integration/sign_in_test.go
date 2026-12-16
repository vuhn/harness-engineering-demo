package integration

import (
	"context"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// signIn sends one attempt as the gateway would for the client address.
func signIn(t *testing.T, client apiv1.AuthServiceClient, address, username, password string) (*apiv1.SignInResponse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-forwarded-for", address)
	return client.SignIn(ctx, &apiv1.SignInRequest{Username: username, Password: password})
}

// signInStep is one attempt. Steps run in order, because the limit on failed
// attempts depends on the ones before.
type signInStep struct {
	address  string
	username string
	password string
	wantCode codes.Code
	wantMsg  string // the message of the error, empty when the attempt succeeds
	wantUser string // the user the token is for, empty when the attempt fails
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

// runSteps sends the steps in order. A success answers a token for the wanted
// user that lives 3600 seconds; a failure answers its error and no data.
func runSteps(t *testing.T, client apiv1.AuthServiceClient, steps []signInStep) {
	t.Helper()
	for i, s := range steps {
		resp, err := signIn(t, client, s.address, s.username, s.password)
		if e := status.Convert(err); e.Code() != s.wantCode || e.Message() != s.wantMsg {
			t.Fatalf("step %d (%s): error = %v %q, want %v %q", i, s.username, e.Code(), e.Message(), s.wantCode, s.wantMsg)
		}
		if s.wantUser == "" {
			if diff := diffProto(&apiv1.SignInResponse{}, resp); diff != "" {
				t.Fatalf("step %d (%s): a failed attempt returned data (-want +got):\n%s", i, s.username, diff)
			}
			continue
		}
		checkToken(t, resp.GetAccessToken(), s.wantUser)
		if diff := diffProto(&apiv1.SignInResponse{ExpiresIn: 3600}, resp, protocmp.IgnoreFields(&apiv1.SignInResponse{}, "access_token")); diff != "" {
			t.Fatalf("step %d (%s): response (-want +got):\n%s", i, s.username, diff)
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

// The api command against the base fixtures.
func TestIntegrationSignIn(t *testing.T) {
	url := newDatabase(t) // david is deactivated in the base fixtures
	// sign-in asks OpenFGA nothing, so nothing listens here
	client := apiv1.NewAuthServiceClient(startAPI(t, url, openfga.Config{APIURL: "http://127.0.0.1:1", APIToken: "k",
		StoreID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", ModelID: "01ARZ3NDEKTSV4RRFFQ69G5FAW"}))
	const invalid = "invalid username or password"
	steps := []signInStep{
		{address: "10.0.0.3", username: "admin", password: "demo-password", wantUser: admin},
		{address: "10.0.0.1", username: "Admin", password: "demo-password", wantUser: admin},
		{address: "10.0.0.1", username: "alice", password: "demo-password", wantUser: alice},
		{address: "10.0.0.1", username: "david", password: "demo-password", wantCode: codes.Unauthenticated, wantMsg: invalid},
		{address: "10.0.0.1", username: "nobody", password: "demo-password", wantCode: codes.Unauthenticated, wantMsg: invalid},
		{address: "10.0.0.1", username: "admin\x00", password: "demo-password", wantCode: codes.Unauthenticated, wantMsg: invalid},
	}
	steps = append(steps, repeat(5, signInStep{address: "10.0.0.1", username: "admin", password: "wrong", wantCode: codes.Unauthenticated, wantMsg: invalid})...)
	steps = append(steps, signInStep{address: "10.0.0.1", username: "admin", password: "demo-password", wantCode: codes.ResourceExhausted, wantMsg: "too many attempts"})
	runSteps(t, client, steps)
}
