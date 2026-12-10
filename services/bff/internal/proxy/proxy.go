// Package proxy builds the reverse proxy that forwards bff requests to an internal service.
package proxy

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/pqan/einvoice/libs/httpx"
)

// New returns a reverse proxy to target.
// It uses the default transport (dial and TLS timeouts, no overall timeout) for now;
// libs/httpclient will own the transport settings later.
func New(target *url.URL, logger *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.SetXForwarded()
			// Invoice reuses this ID, so one ID follows the call; it also overwrites a client-sent value.
			pr.Out.Header.Set(httpx.ProcessIDHeader, httpx.ProcessIDFrom(pr.In.Context()))
		},
		// bff already set X-Process-Id on its own response; drop invoice's copy so the header appears once.
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del(httpx.ProcessIDHeader)
			return nil
		},
		// The default handler logs with the log package; use slog and answer 502.
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("proxy error", "method", r.Method, "path", r.URL.Path, "target", target.String(), "error", err)
			w.WriteHeader(http.StatusBadGateway)
		},
	}
}
