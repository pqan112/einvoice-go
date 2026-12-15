package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/pqan/einvoice/libs/postgres"
	"github.com/pqan/einvoice/services/product/db/migrations"
	"github.com/pqan/einvoice/services/product/internal/app"
	"github.com/pqan/einvoice/services/product/internal/config"
)

// envFile is relative to the working directory (the repo root for go run and air).
const envFile = "services/product/.env"

func main() {
	cfg, err := config.Load(envFile)
	if err != nil {
		// Fail fast: the real logger needs the config, so use a plain one here.
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("invalid config", "error", err)
		os.Exit(1)
	}

	logOpts := &slog.HandlerOptions{Level: cfg.SlogLevel()}
	logHandler := slog.NewTextHandler(os.Stdout, logOpts)
	logger := slog.New(logHandler).With("service", cfg.AppName)
	// Every package logs with slog.Info/Error/...; they all use this logger from now on.
	slog.SetDefault(logger)
	addr := ":" + strconv.Itoa(cfg.Port)

	// ctx is cancelled on Ctrl+C or SIGTERM (what Docker sends); created first so Ctrl+C aborts a hanging connect.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("postgres connect failed", "error", err)
		os.Exit(1)
	}
	logger.Info("postgres connected")

	// migrations.FS is an embed.FS; it satisfies fs.FS, which goose reads.
	err = postgres.Migrate(ctx, pool, migrations.FS)
	if err != nil {
		logger.Error("postgres migrate failed", "error", err)
		pool.Close()
		os.Exit(1)
	}

	handler, err := app.New(cfg, pool)
	if err != nil {
		logger.Error("app init failed", "error", err)
		pool.Close()
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// The server goroutine reports its error here; buffered so it never blocks.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	// select blocks until one case happens: the server stopped by itself (errCh) or a signal came (ctx.Done()).
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown failed", "error", err)
			os.Exit(1)
		}
		// No defer for this: os.Exit skips defers, and on a crash the OS closes the sockets.
		pool.Close()
		logger.Info("stopped")
	}
}
