// Command security runs the security service: PINs and transaction tokens.
//
//	security          serve HTTP
//	security migrate  apply database migrations, then exit
//
// In AWS the pepper and the signing key are KMS keys (PEPPER_KEY_ID, SIGNING_KEY_ID). Locally set
// SOFT_KMS=true to use in-memory keys instead; it is for laptops only.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MicahParks/keyfunc/v3"

	"github.com/ducnghiaaa/minibank/internal/platform/auth"
	"github.com/ducnghiaaa/minibank/internal/platform/db"
	"github.com/ducnghiaaa/minibank/internal/platform/httpserver"
	"github.com/ducnghiaaa/minibank/internal/platform/logging"
	"github.com/ducnghiaaa/minibank/services/security/internal/api"
	"github.com/ducnghiaaa/minibank/services/security/internal/awskms"
	"github.com/ducnghiaaa/minibank/services/security/internal/pin"
	"github.com/ducnghiaaa/minibank/services/security/internal/softkms"
	"github.com/ducnghiaaa/minibank/services/security/internal/token"
	"github.com/ducnghiaaa/minibank/services/security/migrations"
)

func main() {
	log := logging.New("security")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, log, db.Config{
		URL:         mustEnv(log, "DATABASE_URL"),
		IAMAuth:     os.Getenv("DB_IAM_AUTH") == "true",
		Region:      getenv("AWS_REGION", "ap-southeast-1"),
		IAMEndpoint: os.Getenv("DB_IAM_ENDPOINT"),
		WakeTimeout: 60 * time.Second,
	})
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
			log.Error("migrate", "err", err)
			os.Exit(1)
		}
		log.Info("migrations applied")
		return
	}

	var pepper pin.Pepper
	var signer token.Signer
	pepperID := "soft"
	if os.Getenv("SOFT_KMS") == "true" {
		log.Warn("SOFT_KMS: keys live in memory and change on restart; laptops only")
		keys, err := softkms.New()
		if err != nil {
			log.Error("soft kms", "err", err)
			os.Exit(1)
		}
		pepper, signer = keys, keys
	} else {
		pepperID = mustEnv(log, "PEPPER_KEY_ID")
		c, err := awskms.New(ctx, getenv("AWS_REGION", "ap-southeast-1"), pepperID, mustEnv(log, "SIGNING_KEY_ID"))
		if err != nil {
			log.Error("kms", "err", err)
			os.Exit(1)
		}
		pepper, signer = c, c
	}

	issuer := &token.Issuer{Issuer: mustEnv(log, "TXN_ISSUER"), Signer: signer}
	if err := issuer.Init(ctx); err != nil { // stops here if the key or the permission is wrong
		log.Error("signing key", "err", err)
		os.Exit(1)
	}

	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{mustEnv(log, "AUTH_JWKS_URL")})
	if err != nil {
		log.Error("jwks", "err", err)
		os.Exit(1)
	}
	verifier := auth.Verifier{Issuer: mustEnv(log, "AUTH_ISSUER"), Keyfunc: jwks.Keyfunc}

	router := api.NewRouter(api.Deps{
		DB:     pool,
		Pins:   pin.New(pool, pepper, pepperID, pin.DefaultParams),
		Tokens: issuer,
		Auth:   verifier.Middleware,
		Log:    log,
	})
	if err := httpserver.Run(ctx, log, ":"+getenv("PORT", "8080"), router); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func mustEnv(log interface{ Error(string, ...any) }, key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Error(key + " is not set")
		os.Exit(1)
	}
	return v
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
