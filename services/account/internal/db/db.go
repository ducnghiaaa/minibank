// Package db applies the account service's own migrations; the connection code is shared.
package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	platform "github.com/ducnghiaaa/minibank/internal/platform/db"
	"github.com/ducnghiaaa/minibank/services/account/migrations"
)

// Migrate applies all pending account migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return platform.Migrate(ctx, pool, migrations.FS)
}

// Reset rolls back every migration. Tests only.
func Reset(ctx context.Context, pool *pgxpool.Pool) error {
	return platform.Reset(ctx, pool, migrations.FS)
}
