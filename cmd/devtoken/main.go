// Command devtoken is a fake login and PIN server. It stands in for Cognito (access tokens,
// RS256) and for the security service (transaction tokens, ES256), with the same claims both use.
// It asks for no password or PIN. Locally it does both jobs and trusts any caller.
//
// In the cluster, until the security service exists, it runs with TXN_ONLY=true (transaction
// tokens only) and AUTH_ISSUER + AUTH_JWKS_URL: a caller needs a valid access token and gets a
// transaction token for that customer only (ADR 0007, 0008).
//
//	GET /.well-known/jwks.json                     Cognito-like keys
//	GET /token?sub=user-1&name=Nguyen+Van+An       access token
//	GET /security/.well-known/jwks.json            security-like keys
//	GET /txn-token?sub=user-1&to=7020113549&amount=500000&key=k1
//	                                               transaction token, valid 60s, no PIN asked
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"

	"github.com/ducnghiaaa/minibank/internal/platform/auth"
)

func main() {
	issuer := os.Getenv("ISSUER") // must match AUTH_ISSUER; transaction tokens use ISSUER + "/security"
	if issuer == "" {
		issuer = "http://localhost:9000"
	}
	txnOnly := os.Getenv("TXN_ONLY") == "true"

	var user *auth.Verifier
	if jwksURL := os.Getenv("AUTH_JWKS_URL"); jwksURL != "" {
		authIssuer := os.Getenv("AUTH_ISSUER")
		if authIssuer == "" {
			log.Fatal("AUTH_ISSUER is required with AUTH_JWKS_URL")
		}
		jwks, err := keyfunc.NewDefaultCtx(context.Background(), []string{jwksURL})
		if err != nil {
			log.Fatal(err)
		}
		user = &auth.Verifier{Issuer: authIssuer, Keyfunc: jwks.Keyfunc}
	}

	log.Printf("devtoken: issuer %s, txn only %t, checks customer token %t, listening on :9000", issuer, txnOnly, user != nil)
	log.Fatal(http.ListenAndServe(":9000", newMux(issuer, txnOnly, user)))
}

// user, when set, makes /txn-token require a customer's access token and ignore ?sub.
func newMux(issuer string, txnOnly bool, user *auth.Verifier) *http.ServeMux {
	// new keys and key ids on each start: an unknown id makes account fetch the JWKS again
	accessKID, txnKID := "devtoken-access-"+randomID()[:8], "devtoken-txn-"+randomID()[:8]
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	login := func(pattern string, h http.HandlerFunc) {
		if !txnOnly {
			mux.HandleFunc(pattern, h)
		}
	}

	login("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		writeJWKS(w, map[string]string{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": accessKID,
			"n": b64(rsaKey.N.Bytes()), "e": b64(big.NewInt(int64(rsaKey.E)).Bytes()),
		})
	})

	mux.HandleFunc("GET /security/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		writeJWKS(w, map[string]string{
			"kty": "EC", "use": "sig", "alg": "ES256", "kid": txnKID, "crv": "P-256",
			"x": b64(ecKey.X.FillBytes(make([]byte, 32))), "y": b64(ecKey.Y.FillBytes(make([]byte, 32))),
		})
	})

	login("GET /token", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("sub") == "" {
			http.Error(w, "sub is required", http.StatusBadRequest)
			return
		}
		now := time.Now()
		writeToken(w, jwt.SigningMethodRS256, accessKID, rsaKey, jwt.MapClaims{
			"iss": issuer, "sub": q.Get("sub"), "name": q.Get("name"),
			"token_use": "access", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		})
	})

	mux.HandleFunc("GET /txn-token", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sub := q.Get("sub")
		if user != nil {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				http.Error(w, "missing bearer token", http.StatusUnauthorized)
				return
			}
			c, err := user.Verify(raw)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			sub = c.Sub
		}
		amount, err := strconv.ParseInt(q.Get("amount"), 10, 64)
		if sub == "" || q.Get("to") == "" || q.Get("key") == "" || err != nil {
			http.Error(w, "sub, to, amount and key are required", http.StatusBadRequest)
			return
		}
		typ := q.Get("type")
		if typ == "" {
			typ = "TRANSFER"
		}
		now := time.Now()
		writeToken(w, jwt.SigningMethodES256, txnKID, ecKey, jwt.MapClaims{
			"iss": issuer + "/security", "aud": "account", "sub": sub, "jti": randomID(),
			"iat": now.Unix(), "exp": now.Add(60 * time.Second).Unix(),
			"txn": map[string]any{"type": typ, "to_account": q.Get("to"), "amount": amount, "idempotency_key": q.Get("key")},
		})
	})

	return mux
}

func writeJWKS(w http.ResponseWriter, key map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{key}})
}

func writeToken(w http.ResponseWriter, m jwt.SigningMethod, kid string, key any, claims jwt.MapClaims) {
	tok := jwt.NewWithClaims(m, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte(s + "\n"))
}

func randomID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
