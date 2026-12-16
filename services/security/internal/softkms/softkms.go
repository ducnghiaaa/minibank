// Package softkms stands in for KMS on a laptop and in tests: the same two jobs (HMAC and ES256
// signing) with keys held in memory. Never use it in AWS; main refuses it unless asked.
package softkms

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
)

// Keys holds one HMAC key and one P-256 key, both made at start-up.
type Keys struct {
	hmacKey []byte
	signing *ecdsa.PrivateKey
}

// New makes fresh random keys.
func New() (*Keys, error) {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Keys{hmacKey: k, signing: priv}, nil
}

// MAC is HMAC-SHA256, like KMS GenerateMac with HMAC_SHA_256.
func (k *Keys) MAC(_ context.Context, msg []byte) ([]byte, error) {
	m := hmac.New(sha256.New, k.hmacKey)
	m.Write(msg)
	return m.Sum(nil), nil
}

// SignDigest returns an ASN.1 DER signature, the same shape KMS returns for ECDSA.
func (k *Keys) SignDigest(_ context.Context, digest []byte) ([]byte, error) {
	return ecdsa.SignASN1(rand.Reader, k.signing, digest)
}

// PublicKey is the verification key.
func (k *Keys) PublicKey(context.Context) (*ecdsa.PublicKey, error) {
	return &k.signing.PublicKey, nil
}
