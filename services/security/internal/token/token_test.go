package token

import (
	"context"
	"encoding/asn1"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ducnghiaaa/minibank/services/security/internal/softkms"
)

func newIssuer(t *testing.T) *Issuer {
	t.Helper()
	keys, err := softkms.New()
	if err != nil {
		t.Fatal(err)
	}
	i := &Issuer{Issuer: "http://security", Signer: keys}
	if err := i.Init(context.Background()); err != nil {
		t.Fatal(err)
	}
	return i
}

// The account service verifies with golang-jwt and the JWKS key; so does this test.
func TestIssuedTokenVerifiesAndCarriesTheTransaction(t *testing.T) {
	i := newIssuer(t)
	raw, err := i.Issue(context.Background(), "user-1", Intent{
		Type: "TRANSFER", ToAccount: "7020113549", Amount: 500_000, IdempotencyKey: "k1",
	})
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := i.Signer.PublicKey(context.Background())
	var claims struct {
		jwt.RegisteredClaims
		Txn Intent `json:"txn"`
	}
	tok, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return pub, nil },
		jwt.WithValidMethods([]string{"ES256"}), jwt.WithIssuer("http://security"),
		jwt.WithAudience("account"), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatal(err)
	}
	if tok.Header["kid"] != i.KeyID() || tok.Header["kid"] == "" {
		t.Errorf("kid = %v, want %q", tok.Header["kid"], i.KeyID())
	}
	if claims.Subject != "user-1" || claims.ID == "" {
		t.Errorf("sub/jti = %q/%q", claims.Subject, claims.ID)
	}
	if claims.Txn != (Intent{Type: "TRANSFER", ToAccount: "7020113549", Amount: 500_000, IdempotencyKey: "k1"}) {
		t.Errorf("txn = %+v", claims.Txn)
	}
	if ttl := claims.ExpiresAt.Sub(claims.IssuedAt.Time); ttl != 60*time.Second {
		t.Errorf("ttl = %v, want 60s", ttl)
	}
}

func TestEachTokenHasItsOwnID(t *testing.T) {
	i := newIssuer(t)
	a, _ := i.Issue(context.Background(), "u", Intent{Type: "TRANSFER"})
	b, _ := i.Issue(context.Background(), "u", Intent{Type: "TRANSFER"})
	if a == b {
		t.Error("two tokens are identical")
	}
}

// KMS answers in DER, where R and S have no fixed length; a JWT needs exactly 32+32 bytes.
func TestDerToRawPadsShortNumbers(t *testing.T) {
	r, s := big.NewInt(0x0102), new(big.Int).Lsh(big.NewInt(1), 255) // 2 bytes, and 32 bytes with a leading 0x00 in DER
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := derToRaw(der)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 64 {
		t.Fatalf("len = %d, want 64", len(raw))
	}
	if new(big.Int).SetBytes(raw[:32]).Cmp(r) != 0 || new(big.Int).SetBytes(raw[32:]).Cmp(s) != 0 {
		t.Errorf("r/s changed: %x", raw)
	}
	if raw[0] != 0 || raw[30] != 1 || raw[31] != 2 {
		t.Errorf("r is not left-padded: %x", raw[:32])
	}
}

func TestDerToRawRejectsGarbage(t *testing.T) {
	for _, bad := range [][]byte{nil, {1, 2, 3}} {
		if _, err := derToRaw(bad); err == nil {
			t.Errorf("derToRaw(%x) = nil error", bad)
		}
	}
	tooBig, _ := asn1.Marshal(struct{ R, S *big.Int }{new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)})
	if _, err := derToRaw(tooBig); err == nil {
		t.Error("a 33-byte R was accepted")
	}
}

func TestJWKSPublishesTheSigningKey(t *testing.T) {
	i := newIssuer(t)
	set := i.JWKS()
	if len(set.Keys) != 1 {
		t.Fatalf("keys = %d", len(set.Keys))
	}
	k := set.Keys[0]
	if k.Kty != "EC" || k.Crv != "P-256" || k.Alg != "ES256" || k.Use != "sig" || k.Kid != i.KeyID() || k.X == "" || k.Y == "" {
		t.Errorf("jwk = %+v", k)
	}
}
