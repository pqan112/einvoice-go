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

	"github.com/pqan/einvoice/libs/health"
	"github.com/pqan/einvoice/libs/openapi"
	"github.com/pqan/einvoice/services/bff/internal/apidocs"
	"github.com/pqan/einvoice/services/bff/internal/config"
	"github.com/pqan/einvoice/services/bff/internal/proxy"
)

const (
	// envFile is relative to the working directory (the repo root for go run).
	envFile = "services/bff/.env"
	// apiPrefix is the public prefix; bff strips it before forwarding.
	apiPrefix = "/api"
)

func main() {
	cfg, err := config.Load(envFile)
	if err != nil {
		// Fail fast: the real logger needs the config, so use a plain one here.
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("invalid config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.SlogLevel()}))
	addr := ":" + strconv.Itoa(cfg.Port)

	mux := http.NewServeMux()
	health.Register(mux)
	if cfg.DocsEnabled {
		openapi.Register(mux, apiPrefix, "eInvoice bff API", apidocs.Spec)
	}

	// /api/invoices and /api/invoices/... reach invoice as /invoices and /invoices/...
	invoiceProxy := http.StripPrefix(apiPrefix, proxy.New(cfg.InvoiceURL, logger))
	mux.Handle(apiPrefix+"/invoices", invoiceProxy)
	mux.Handle(apiPrefix+"/invoices/", invoiceProxy)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ctx is cancelled on Ctrl+C or SIGTERM (what Docker sends).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The server goroutine reports its error here; buffered so it never blocks.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "service", cfg.AppName, "addr", addr, "invoice_url", cfg.InvoiceURL.String())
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
		logger.Info("stopped")
	}
}
