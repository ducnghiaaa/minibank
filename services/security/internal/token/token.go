// Package token signs transaction tokens (app spec §6.3): 60-second ES256 JWTs, each bound to one
// exact transaction. The private key stays in KMS; this package only asks it to sign a digest.
package token

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"
)

const (
	ttl       = 60 * time.Second
	audience  = "account"
	coordSize = 32 // P-256: R, S and the public key coordinates are 32 bytes each
)

// Signer is the signing key. KMS in AWS; softkms locally.
type Signer interface {
	SignDigest(ctx context.Context, digest []byte) (der []byte, err error)
	PublicKey(ctx context.Context) (*ecdsa.PublicKey, error)
}

// Intent is the transaction a token approves. The account service checks every field.
type Intent struct {
	Type           string `json:"type"`
	ToAccount      string `json:"to_account"`
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// Issuer signs tokens. Call Init once before use.
type Issuer struct {
	Issuer string // iss claim; must equal TXN_ISSUER of the account service
	Signer Signer
	Now    func() time.Time // for tests; defaults to time.Now

	point []byte
	kid   string
}

// Init fetches the public key, so a wrong key or missing permission stops the service at start-up.
func (i *Issuer) Init(ctx context.Context) error {
	pub, err := i.Signer.PublicKey(ctx)
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return err
	}
	point, err := pub.Bytes() // uncompressed point: 0x04, X, Y
	if err != nil {
		return err
	}
	if len(point) != 1+2*coordSize {
		return errors.New("signing key is not P-256")
	}
	sum := sha256.Sum256(der)
	i.point, i.kid = point, base64.RawURLEncoding.EncodeToString(sum[:12])
	return nil
}

// KeyID names the signing key in the token header and in the JWKS.
func (i *Issuer) KeyID() string { return i.kid }

// Issue signs a token for customer sub that approves exactly intent.
func (i *Issuer) Issue(ctx context.Context, sub string, intent Intent) (string, error) {
	now := time.Now
	if i.Now != nil {
		now = i.Now
	}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}
	iat := now()
	header := map[string]string{"alg": "ES256", "typ": "JWT", "kid": i.kid}
	claims := map[string]any{
		"iss": i.Issuer, "aud": audience, "sub": sub, "jti": hex.EncodeToString(jti),
		"iat": iat.Unix(), "exp": iat.Add(ttl).Unix(), "txn": intent,
	}
	input, err := encode(header, claims)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(input))
	der, err := i.Signer.SignDigest(ctx, digest[:])
	if err != nil {
		return "", err
	}
	raw, err := derToRaw(der)
	if err != nil {
		return "", err
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(raw), nil
}

func encode(parts ...any) (string, error) {
	out := ""
	for n, p := range parts {
		b, err := json.Marshal(p)
		if err != nil {
			return "", err
		}
		if n > 0 {
			out += "."
		}
		out += base64.RawURLEncoding.EncodeToString(b)
	}
	return out, nil
}

// derToRaw turns the ASN.1 DER signature KMS returns into the R‖S form a JWT needs (RFC 7518 §3.4).
// R and S are 32 bytes each in the JWT, but DER drops leading zeros, so they must be padded back.
func derToRaw(der []byte) ([]byte, error) {
	var sig struct{ R, S *big.Int }
	rest, err := asn1.Unmarshal(der, &sig)
	if err != nil {
		return nil, fmt.Errorf("bad DER signature: %w", err)
	}
	if len(rest) != 0 || sig.R == nil || sig.S == nil || sig.R.Sign() <= 0 || sig.S.Sign() <= 0 {
		return nil, errors.New("bad DER signature")
	}
	if sig.R.BitLen() > coordSize*8 || sig.S.BitLen() > coordSize*8 {
		return nil, errors.New("signature is not P-256")
	}
	raw := make([]byte, 2*coordSize)
	sig.R.FillBytes(raw[:coordSize])
	sig.S.FillBytes(raw[coordSize:])
	return raw, nil
}

// JWK is one public key in a JWKS (RFC 7517).
type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

// JWKSet is the body of /.well-known/jwks.json.
type JWKSet struct {
	Keys []JWK `json:"keys"`
}

// JWKS lists the public key that verifies tokens from Issue.
func (i *Issuer) JWKS() JWKSet {
	return JWKSet{Keys: []JWK{{
		Kty: "EC", Crv: "P-256", Alg: "ES256", Use: "sig", Kid: i.kid,
		X: base64.RawURLEncoding.EncodeToString(i.point[1 : 1+coordSize]),
		Y: base64.RawURLEncoding.EncodeToString(i.point[1+coordSize:]),
	}}}
}
