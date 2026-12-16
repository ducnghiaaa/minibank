package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ducnghiaaa/minibank/internal/platform/auth"
	"github.com/ducnghiaaa/minibank/services/security/internal/pin"
	"github.com/ducnghiaaa/minibank/services/security/internal/softkms"
	"github.com/ducnghiaaa/minibank/services/security/internal/token"
)

type fakePins struct {
	set      bool
	setErr   error
	verify   error
	verified string // the sub last verified
	pinSeen  string
}

func (f *fakePins) IsSet(context.Context, string) (bool, error) { return f.set, nil }
func (f *fakePins) Set(_ context.Context, _, p string) error    { f.pinSeen = p; return f.setErr }
func (f *fakePins) Verify(_ context.Context, sub, p string) error {
	f.verified, f.pinSeen = sub, p
	return f.verify
}

type okPing struct{}

func (okPing) Ping(context.Context) error { return nil }

func newHandler(t *testing.T, pins *fakePins) http.Handler {
	t.Helper()
	keys, _ := softkms.New()
	issuer := &token.Issuer{Issuer: "http://security", Signer: keys}
	if err := issuer.Init(context.Background()); err != nil {
		t.Fatal(err)
	}
	// stands in for the Cognito check: "Bearer ok" is customer user-1
	authn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer ok" {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), auth.Claims{Sub: "user-1"})))
		})
	}
	return NewRouter(Deps{DB: okPing{}, Pins: pins, Tokens: issuer, Auth: authn,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func do(h http.Handler, method, path, body, bearer string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

const intent = `{"pin":"483920","type":"TRANSFER","to_account":"7020113549","amount":500000,"idempotency_key":"k1"}`

func TestEverythingButJWKSNeedsALogin(t *testing.T) {
	h := newHandler(t, &fakePins{})
	for _, c := range [][2]string{{"GET", "/pin"}, {"PUT", "/pin"}, {"POST", "/transaction-tokens"}} {
		if w := do(h, c[0], c[1], "{}", ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without login = %d", c[0], c[1], w.Code)
		}
	}
	if w := do(h, "GET", "/.well-known/jwks.json", "", ""); w.Code != http.StatusOK {
		t.Errorf("jwks = %d", w.Code)
	}
}

func TestPinStatus(t *testing.T) {
	w := do(newHandler(t, &fakePins{set: true}), "GET", "/pin", "", "ok")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"set":true}` {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

func TestSetPin(t *testing.T) {
	cases := []struct {
		err  error
		code int
		slug string
	}{
		{nil, 204, ""},
		{pin.ErrAlreadySet, 409, "pin_already_set"},
		{pin.ErrInvalidPIN, 400, "invalid_pin"},
		{pin.ErrWeakPIN, 400, "weak_pin"},
		{errors.New("db down"), 500, "internal"},
	}
	for _, c := range cases {
		w := do(newHandler(t, &fakePins{setErr: c.err}), "PUT", "/pin", `{"pin":"483920"}`, "ok")
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.slug) {
			t.Errorf("err %v: %d %s, want %d %q", c.err, w.Code, w.Body, c.code, c.slug)
		}
	}
	if w := do(newHandler(t, &fakePins{}), "PUT", "/pin", `not json`, "ok"); w.Code != 400 {
		t.Errorf("bad json = %d", w.Code)
	}
}

func TestTokenIsIssuedForTheLoggedInCustomerAfterTheRightPIN(t *testing.T) {
	pins := &fakePins{}
	w := do(newHandler(t, pins), "POST", "/transaction-tokens", intent, "ok")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var out struct {
		Token     string `json:"token"`
		ExpiresIn int    `json:"expires_in"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Token == "" || out.ExpiresIn != 60 {
		t.Errorf("body = %s", w.Body)
	}
	if pins.verified != "user-1" || pins.pinSeen != "483920" {
		t.Errorf("verified %q with %q", pins.verified, pins.pinSeen)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("a token response must not be cached")
	}
	// the sub in a body is ignored: the token is for the caller only
	body := strings.Replace(intent, `{`, `{"sub":"user-2",`, 1)
	do(newHandler(t, pins), "POST", "/transaction-tokens", body, "ok")
	if pins.verified != "user-1" {
		t.Errorf("verified %q, want user-1", pins.verified)
	}
}

func TestTokenRefusals(t *testing.T) {
	cases := []struct {
		name string
		pins *fakePins
		body string
		code int
		slug string
	}{
		{"wrong pin", &fakePins{verify: pin.WrongPINError{Remaining: 3}}, intent, 403, `"remaining":3`},
		{"locked", &fakePins{verify: pin.LockedError{Until: time.Date(2026, 12, 15, 10, 15, 0, 0, time.UTC)}}, intent, 423, "2026-12-15T10:15:00Z"},
		{"no pin yet", &fakePins{verify: pin.ErrNotSet}, intent, 409, "pin_not_set"},
		{"kms down", &fakePins{verify: errors.New("kms down")}, intent, 500, "internal"},
		{"bad type", &fakePins{}, strings.Replace(intent, "TRANSFER", "REFUND", 1), 400, "invalid_request"},
		{"zero amount", &fakePins{}, strings.Replace(intent, "500000", "0", 1), 400, "invalid_request"},
		{"no key", &fakePins{}, strings.Replace(intent, `"k1"`, `""`, 1), 400, "invalid_request"},
		{"bad account", &fakePins{}, strings.Replace(intent, "7020113549", "12", 1), 400, "invalid_request"},
		{"bad pin format", &fakePins{verify: pin.ErrInvalidPIN}, intent, 400, "invalid_pin"},
	}
	for _, c := range cases {
		w := do(newHandler(t, c.pins), "POST", "/transaction-tokens", c.body, "ok")
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.slug) {
			t.Errorf("%s: %d %s, want %d %q", c.name, w.Code, w.Body, c.code, c.slug)
		}
		if strings.Contains(w.Body.String(), "token\":\"ey") {
			t.Errorf("%s: a token was issued", c.name)
		}
	}
}

func TestNoPINInTheResponses(t *testing.T) {
	w := do(newHandler(t, &fakePins{verify: pin.WrongPINError{Remaining: 3}}), "POST", "/transaction-tokens", intent, "ok")
	if strings.Contains(w.Body.String(), "483920") {
		t.Error("the PIN is echoed back")
	}
}
