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

	"github.com/pqan/einvoice/libs/mongodb"
	"github.com/pqan/einvoice/services/invoice/internal/app"
	"github.com/pqan/einvoice/services/invoice/internal/config"
)

// envFile is relative to the working directory (the repo root for go run and air).
const envFile = "services/invoice/.env"

func main() {
	cfg, err := config.Load(envFile)
	if err != nil {
		// Fail fast: the real logger needs the config, so use a plain one here.
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("invalid config", "error", err)
		os.Exit(1)
	}

	logOpts := &slog.HandlerOptions{Level: cfg.SlogLevel()}
	logHandler := slog.NewTextHandler(os.Stdout, logOpts)
	logger := slog.New(logHandler)
	addr := ":" + strconv.Itoa(cfg.Port)

	// ctx is cancelled on Ctrl+C or SIGTERM (what Docker sends); created first so Ctrl+C aborts a hanging connect.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mongoClient, err := mongodb.Connect(ctx, cfg.Mongo)
	if err != nil {
		logger.Error("mongodb connect failed", "error", err)
		os.Exit(1)
	}
	logger.Info("mongodb connected", "database", cfg.Mongo.Database)

	srv := &http.Server{
		Addr:              addr,
		Handler:           app.New(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// The server goroutine reports its error here; buffered so it never blocks.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "service", cfg.AppName, "addr", addr)
		if cfg.DocsEnabled {
			docsURL := "http://localhost" + addr + "/docs"
			logger.Info("api docs available", "url", docsURL)
		}
		errCh <- srv.ListenAndServe()
	}()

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
		// No defer for this: os.Exit skips defers, and on a crash the OS closes the socket.
		if err := mongoClient.Disconnect(shutdownCtx); err != nil {
			logger.Error("mongodb disconnect failed", "error", err)
		}
		logger.Info("stopped")
	}
}
