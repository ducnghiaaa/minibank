// Package awskms is the real thing: the pepper and the signing key stay inside AWS KMS.
package awskms

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
)

// Client calls KMS with the pod's own credentials (Pod Identity). Keys are given by ARN, key id
// or alias.
type Client struct {
	api        *kms.Client
	pepperKey  string
	signingKey string
}

// New builds a client for the two keys.
func New(ctx context.Context, region, pepperKey, signingKey string) (*Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("aws config: %w", err)
	}
	return &Client{api: kms.NewFromConfig(cfg), pepperKey: pepperKey, signingKey: signingKey}, nil
}

// MAC is KMS GenerateMac with HMAC_SHA_256: the pepper never leaves KMS.
func (c *Client) MAC(ctx context.Context, msg []byte) ([]byte, error) {
	out, err := c.api.GenerateMac(ctx, &kms.GenerateMacInput{
		KeyId: aws.String(c.pepperKey), MacAlgorithm: types.MacAlgorithmSpecHmacSha256, Message: msg,
	})
	if err != nil {
		return nil, fmt.Errorf("kms generate mac: %w", err)
	}
	return out.Mac, nil
}

// SignDigest signs a SHA-256 digest with ECDSA; KMS answers in ASN.1 DER.
func (c *Client) SignDigest(ctx context.Context, digest []byte) ([]byte, error) {
	out, err := c.api.Sign(ctx, &kms.SignInput{
		KeyId: aws.String(c.signingKey), Message: digest,
		MessageType: types.MessageTypeDigest, SigningAlgorithm: types.SigningAlgorithmSpecEcdsaSha256,
	})
	if err != nil {
		return nil, fmt.Errorf("kms sign: %w", err)
	}
	return out.Signature, nil
}

// PublicKey fetches the verification key for the JWKS.
func (c *Client) PublicKey(ctx context.Context) (*ecdsa.PublicKey, error) {
	out, err := c.api.GetPublicKey(ctx, &kms.GetPublicKeyInput{KeyId: aws.String(c.signingKey)})
	if err != nil {
		return nil, fmt.Errorf("kms get public key: %w", err)
	}
	pub, err := x509.ParsePKIXPublicKey(out.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	ec, ok := pub.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("signing key is not an ECDSA key")
	}
	return ec, nil
}
