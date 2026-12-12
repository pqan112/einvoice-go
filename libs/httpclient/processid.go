package httpclient

import (
	"net/http"

	"github.com/pqan/einvoice/libs/middlewares"
)

// processIDTransport copies the process ID from the request context to the X-Process-Id header,
// so one ID follows a call from bff to the next service.
type processIDTransport struct {
	next http.RoundTripper
}

func (t *processIDTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if id := middlewares.ProcessIDFrom(req.Context()); id != "" {
		// A RoundTripper must not modify the caller's request, so set the header on a clone.
		req = req.Clone(req.Context())
		req.Header.Set(middlewares.ProcessIDHeader, id)
	}
	return t.next.RoundTrip(req)
}
