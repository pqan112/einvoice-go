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
	"github.com/pqan/einvoice/libs/httpx"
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

	invoiceProxy := proxy.New(cfg.InvoiceURL, logger)

	mux := http.NewServeMux()
	health.Register(mux)
	if cfg.DocsEnabled {
		// The browser only reaches bff (in Docker invoice is private, and a call to another port needs CORS),
		// so bff forwards the invoice spec: /api/docs/invoice/openapi.yaml reaches invoice as /openapi.yaml.
		invoiceDocs := apiPrefix + "/docs/invoice"
		openapi.Register(mux, apiPrefix, "eInvoice bff API", apidocs.Spec,
			openapi.Link{Name: "eInvoice invoice API", URL: invoiceDocs + "/openapi.yaml"})
		mux.Handle("GET "+invoiceDocs+"/openapi.yaml", http.StripPrefix(invoiceDocs, invoiceProxy))
	}

	// /api/invoices and /api/invoices/... reach invoice as /invoices and /invoices/...
	mux.Handle(apiPrefix+"/invoices", http.StripPrefix(apiPrefix, invoiceProxy))
	mux.Handle(apiPrefix+"/invoices/", http.StripPrefix(apiPrefix, invoiceProxy))

	// Wrap from the inside out: mux first, then RequestLog, then ProcessID.
	// ProcessID ends up outermost, so it runs first and the log line already sees the ID.
	logMiddleware := httpx.RequestLog(logger)
	handler := logMiddleware(mux)
	handler = httpx.ProcessID(handler)

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ctx is cancelled on Ctrl+C or SIGTERM (what Docker sends).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The server goroutine reports its error here; buffered so it never blocks.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "service", cfg.AppName, "addr", addr, "invoice_url", cfg.InvoiceURL.String())
		if cfg.DocsEnabled {
			logger.Info("api docs available", "url", "http://localhost"+addr+apiPrefix+"/docs")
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
		logger.Info("stopped")
	}
}
