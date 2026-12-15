package main

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ducnghiaaa/minibank/internal/platform/auth"
)

func status(h http.Handler, path string) int {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Code
}

// In the cluster it only stands in for security: it must not hand out login tokens.
func TestTxnOnlyServesNoLoginTokens(t *testing.T) {
	local, cluster := newMux("http://x", false, nil), newMux("http://x", true, nil)
	for _, path := range []string{"/token?sub=u1", "/.well-known/jwks.json"} {
		if got := status(local, path); got != http.StatusOK {
			t.Errorf("local %s = %d, want 200", path, got)
		}
		if got := status(cluster, path); got != http.StatusNotFound {
			t.Errorf("cluster %s = %d, want 404", path, got)
		}
	}
	for _, path := range []string{"/txn-token?sub=u1&to=1&amount=5&key=k", "/security/.well-known/jwks.json"} {
		if got := status(cluster, path); got != http.StatusOK {
			t.Errorf("cluster %s = %d, want 200", path, got)
		}
	}
}

func accessToken(t *testing.T, key *rsa.PrivateKey, issuer, sub string) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": issuer, "sub": sub, "token_use": "access", "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// With a user verifier the signer signs only for the customer whose token it checked.
func TestSignerChecksTheCustomerToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	verifier := &auth.Verifier{Issuer: "https://idp", Keyfunc: func(*jwt.Token) (any, error) { return &key.PublicKey, nil }}
	mux := newMux("http://x", true, verifier)

	call := func(bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/txn-token?sub=bob&to=1&amount=5&key=k", nil)
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}

	if got := call("").Code; got != http.StatusUnauthorized {
		t.Errorf("no token = %d, want 401", got)
	}
	if got := call("garbage").Code; got != http.StatusUnauthorized {
		t.Errorf("bad token = %d, want 401", got)
	}
	if got := call(accessToken(t, key, "https://other", "alice")).Code; got != http.StatusUnauthorized {
		t.Errorf("wrong issuer = %d, want 401", got)
	}

	w := call(accessToken(t, key, "https://idp", "alice"))
	if w.Code != http.StatusOK {
		t.Fatalf("good token = %d, want 200", w.Code)
	}
	var claims jwt.MapClaims
	if _, _, err := jwt.NewParser().ParseUnverified(w.Body.String(), &claims); err != nil {
		t.Fatal(err)
	}
	// the query asked for bob; the token says alice
	if claims["sub"] != "alice" {
		t.Errorf("signed for %v, want alice", claims["sub"])
	}
}
