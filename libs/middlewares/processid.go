// Package middlewares holds HTTP middleware shared by all services.
package middlewares

import (
	"context"
	"net/http"
	"uuid"
)

// ProcessIDHeader carries the process ID on requests and responses.
const ProcessIDHeader = "X-Process-Id"

// ctxKey is private so no other package can read or overwrite the value by accident.
type ctxKey struct{}

// ProcessID gives every request a process ID: it reuses a valid incoming X-Process-Id
// (so one ID follows a call from bff to invoice) or generates a UUIDv7.
// The ID is stored in the request context and sent back in the response header.
func ProcessID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := incomingProcessID(r)
		if id == "" {
			id = uuid.NewV7().String()
		}
		// Headers are frozen after the first write, so set it before next runs.
		w.Header().Set(ProcessIDHeader, id)
		// Context is immutable: WithProcessID returns a new context, WithContext returns a new request.
		r = r.WithContext(WithProcessID(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}

// WithProcessID returns a copy of ctx that carries the process ID; read it back with ProcessIDFrom.
func WithProcessID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// ProcessIDFrom returns the process ID stored by ProcessID, or "" when there is none.
func ProcessIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// incomingProcessID returns the client-sent ID in canonical form, or "" when it is
// missing or not a UUID (so arbitrary or huge values never reach the logs).
func incomingProcessID(r *http.Request) string {
	parsed, err := uuid.Parse(r.Header.Get(ProcessIDHeader))
	if err != nil {
		return ""
	}
	return parsed.String()
}
