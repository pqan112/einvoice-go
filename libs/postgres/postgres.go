// Package postgres opens the one PostgreSQL connection pool a service shares and runs its migrations.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Config is embedded in a service Config as a named field; env and validator walk into it.
type Config struct {
	// URL holds the password: never log it. Pool size goes in the URL: ?pool_max_conns=10&pool_min_conns=2.
	URL string `env:"POSTGRES_URL,required,notEmpty"`
	// Timeout limits the startup ping.
	Timeout time.Duration `env:"POSTGRES_TIMEOUT" envDefault:"5s" validate:"min=100ms"`
}

// Connect returns a pool whose server answered a ping.
// pgxpool.NewWithConfig never dials, so the ping is what proves the server is reachable.
// Errors never include cfg.URL: it holds the password.
func Connect(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		// Not wrapped with %w: pgx parse errors can echo the URL (and the password).
		return nil, errors.New("postgres parse url: invalid POSTGRES_URL")
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("postgres connect: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	err = pool.Ping(pingCtx)
	if err != nil {
		// Release the pool's background goroutines before giving up.
		pool.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	return pool, nil
}

// Migrate applies every pending goose migration found in fsys (an embed.FS satisfies fs.FS).
func Migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	// *sql.DB adapter over the pool, because goose speaks database/sql.
	// Closing it does not close the pool (pgx docs), so defer Close is safe.
	db := stdlib.OpenDBFromPool(pool)
	// defer runs when Migrate returns: it releases the adapter, not the pool.
	// The closure captures db; the Close error is ignored because the migration result is already known.
	defer func() { _ = db.Close() }()

	// The session lock (Postgres advisory lock) stops two replicas migrating at the same time.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migrate lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("migrate provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("migrate up: %w", err)
	}
	for _, result := range results {
		slog.Info("migration applied", "version", result.Source.Version, "file", result.Source.Path, "duration", result.Duration)
	}
	return nil
}
