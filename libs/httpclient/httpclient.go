// Package httpclient builds the one outbound HTTP client every service shares.
//
// http.DefaultClient has no timeout, so one slow upstream would hang a request forever.
// New sets an overall timeout and a dial timeout, and owns the Transport (the connection pool).
// The Transport is wrapped by a logging RoundTripper, so every outbound call logs one line.
package httpclient

import (
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Config is embedded in a service Config as a named field; env and validator walk into it.
type Config struct {
	// Timeout covers the whole call: connect, send, wait and read the body.
	Timeout time.Duration `env:"HTTP_CLIENT_TIMEOUT" envDefault:"5s" validate:"min=1s"`
	// DialTimeout covers only opening the TCP connection.
	DialTimeout time.Duration `env:"HTTP_CLIENT_DIAL_TIMEOUT" envDefault:"2s" validate:"min=1ms"`
	// MaxIdleConnsPerHost is how many keep-alive connections to one host stay in the pool.
	MaxIdleConnsPerHost int `env:"HTTP_CLIENT_MAX_IDLE_CONNS_PER_HOST" envDefault:"20" validate:"min=1"`
}

// New returns a client with its own Transport cloned from the default one.
// A reverse proxy should reuse client.Transport but not client.Timeout, which would cut streamed bodies.
func New(cfg Config, logger *slog.Logger) *http.Client {
	// DefaultTransport is typed as the RoundTripper interface; .(*http.Transport) says "it is really a *Transport" so Clone is available.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	dialer := &net.Dialer{Timeout: cfg.DialTimeout, KeepAlive: 30 * time.Second}
	transport.DialContext = dialer.DialContext
	transport.MaxIdleConnsPerHost = cfg.MaxIdleConnsPerHost
	// Each layer wraps the next one. A request goes: logging -> process ID header -> real transport.
	withProcessID := &processIDTransport{next: transport}
	withLogging := &loggingTransport{next: withProcessID, logger: logger}
	return &http.Client{Transport: withLogging, Timeout: cfg.Timeout}
}
