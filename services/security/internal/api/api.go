// Package api holds the HTTP handlers of the security service.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/ducnghiaaa/minibank/internal/platform/auth"
	"github.com/ducnghiaaa/minibank/services/security/internal/pin"
	"github.com/ducnghiaaa/minibank/services/security/internal/token"
)

// Pinger reports whether the database answers.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Pins stores and checks PINs.
type Pins interface {
	IsSet(ctx context.Context, sub string) (bool, error)
	Set(ctx context.Context, sub, pin string) error
	Verify(ctx context.Context, sub, pin string) error
}

// Tokens signs transaction tokens and publishes the key that checks them.
type Tokens interface {
	Issue(ctx context.Context, sub string, intent token.Intent) (string, error)
	JWKS() token.JWKSet
}

// Deps are what the handlers need.
type Deps struct {
	DB     Pinger
	Pins   Pins
	Tokens Tokens
	Auth   func(http.Handler) http.Handler // checks the customer's access token
	Log    *slog.Logger
}

var accountNumber = regexp.MustCompile(`^[0-9]{10}$`)

// NewRouter wires the routes. The customer is always the `sub` of the access token, never a
// field of the body.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { text(w, http.StatusOK, "ok") })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := d.DB.Ping(ctx); err != nil {
			text(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		text(w, http.StatusOK, "ok")
	})

	// the account service reads this inside the cluster; it holds a public key only
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=300")
		writeJSON(w, http.StatusOK, d.Tokens.JWKS())
	})

	mux.Handle("GET /pin", d.Auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := auth.FromContext(r.Context())
		set, err := d.Pins.IsSet(r.Context(), c.Sub)
		if err != nil {
			d.fail(w, "pin status", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"set": set})
	})))

	mux.Handle("PUT /pin", d.Auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			PIN string `json:"pin"`
		}
		if !decode(w, r, &body) {
			return
		}
		c, _ := auth.FromContext(r.Context())
		switch err := d.Pins.Set(r.Context(), c.Sub, body.PIN); {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, pin.ErrAlreadySet):
			writeError(w, http.StatusConflict, "pin_already_set", "this customer already has a PIN")
		case errors.Is(err, pin.ErrInvalidPIN):
			writeError(w, http.StatusBadRequest, "invalid_pin", err.Error())
		case errors.Is(err, pin.ErrWeakPIN):
			writeError(w, http.StatusBadRequest, "weak_pin", err.Error())
		default:
			d.fail(w, "set pin", err)
		}
	})))

	mux.Handle("POST /transaction-tokens", d.Auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			PIN            string `json:"pin"`
			Type           string `json:"type"`
			ToAccount      string `json:"to_account"`
			Amount         int64  `json:"amount"`
			IdempotencyKey string `json:"idempotency_key"`
		}
		if !decode(w, r, &body) {
			return
		}
		intent := token.Intent{Type: body.Type, ToAccount: body.ToAccount, Amount: body.Amount, IdempotencyKey: body.IdempotencyKey}
		if msg := invalid(intent); msg != "" {
			writeError(w, http.StatusBadRequest, "invalid_request", msg)
			return
		}
		c, _ := auth.FromContext(r.Context())
		var wrong pin.WrongPINError
		var locked pin.LockedError
		switch err := d.Pins.Verify(r.Context(), c.Sub, body.PIN); {
		case err == nil:
		case errors.As(err, &wrong):
			// 403, not 401: the login is fine, and the web app signs the customer out on 401
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "wrong_pin", "remaining": wrong.Remaining})
			return
		case errors.As(err, &locked):
			writeJSON(w, http.StatusLocked, map[string]any{"error": "pin_locked", "locked_until": locked.Until.UTC().Format(time.RFC3339)})
			return
		case errors.Is(err, pin.ErrNotSet):
			writeError(w, http.StatusConflict, "pin_not_set", "set a PIN first")
			return
		case errors.Is(err, pin.ErrInvalidPIN):
			writeError(w, http.StatusBadRequest, "invalid_pin", err.Error())
			return
		default:
			d.fail(w, "verify pin", err)
			return
		}
		raw, err := d.Tokens.Issue(r.Context(), c.Sub, intent)
		if err != nil {
			d.fail(w, "issue token", err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"token": raw, "expires_in": 60})
	})))

	return mux
}

// invalid says what is wrong with an intent; the account service checks it again against the
// request, so this only keeps nonsense from being signed.
func invalid(i token.Intent) string {
	switch {
	case i.Type != "TRANSFER":
		return "type must be TRANSFER"
	case !accountNumber.MatchString(i.ToAccount):
		return "to_account must be 10 digits"
	case i.Amount <= 0:
		return "amount must be positive"
	case i.IdempotencyKey == "" || len(i.IdempotencyKey) > 128:
		return "idempotency_key must be 1 to 128 characters"
	}
	return ""
}

// fail logs the cause (never the PIN: it is not in any error) and answers with a generic 500.
func (d Deps) fail(w http.ResponseWriter, what string, err error) {
	d.Log.Error(what, "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "body must be JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, slug, msg string) {
	writeJSON(w, code, map[string]string{"error": slug, "message": msg})
}

func text(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(msg))
}
