package httpclient

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/pqan/einvoice/libs/middlewares"
)

// loggingTransport logs one line per outbound call. It never reads or closes resp.Body.
type loggingTransport struct {
	next   http.RoundTripper
	logger *slog.Logger
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.next.RoundTrip(req)

	attrs := []any{
		"process_id", middlewares.ProcessIDFrom(req.Context()),
		"method", req.Method,
		"host", req.URL.Host,
		"path", req.URL.Path,
		"duration", time.Since(start),
	}
	if err != nil {
		t.logger.Error("outbound http call failed", append(attrs, "err", err)...)
		return resp, err
	}

	attrs = append(attrs, "status", resp.StatusCode)
	switch {
	case resp.StatusCode >= 500:
		t.logger.Error("outbound http call", attrs...)
	case resp.StatusCode >= 400:
		t.logger.Warn("outbound http call", attrs...)
	default:
		t.logger.Info("outbound http call", attrs...)
	}
	return resp, nil
}
