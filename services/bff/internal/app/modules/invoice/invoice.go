// Package invoice is the bff invoice module: typed-client handlers (routes.go) and the reverse proxy for the other paths.
package invoice

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/middlewares"
)

// New returns a reverse proxy to target.
// transport comes from libs/httpclient (shared connection pool); no overall timeout, so streamed bodies are not cut.
func New(target *url.URL, transport http.RoundTripper) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.SetXForwarded()
			// Invoice reuses this ID, so one ID follows the call; it also overwrites a client-sent value.
			pr.Out.Header.Set(middlewares.ProcessIDHeader, middlewares.ProcessIDFrom(pr.In.Context()))
		},
		// bff already set X-Process-Id on its own response; drop invoice's copy so the header appears once.
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del(middlewares.ProcessIDHeader)
			return nil
		},
		// The default handler logs with the log package; use slog and answer 502 in the error envelope.
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// The body limit failed the copy mid-stream: that is the client's fault (413), not an upstream outage.
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				filters.Write(w, r, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			slog.Error("proxy error",
				"method", r.Method,
				"path", r.URL.Path,
				"target", target.String(),
				"error", err,
			)
			filters.Write(w, r, http.StatusBadGateway, "upstream service unavailable")
		},
	}
}
