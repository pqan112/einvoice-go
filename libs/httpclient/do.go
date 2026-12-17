package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
)

const (
	headerContentType = "Content-Type"
	mimeJSON          = "application/json"
)

// DoJSON sends method to u and decodes the service envelope. T is the type of "data" at the call site,
// for example invoiceapi.Invoice. client is a pointer because one http.Client is shared and only read. what names the call in error messages.
// body is JSON-encoded when it is not nil (any: PUT sends a request struct, GET and DELETE send nothing).
// It is a function, not a method, because Go methods cannot have their own type parameters.
// It is a pipeline of three steps: buildRequest, send, decode (which calls mapError on a bad status).
func DoJSON[T any](ctx context.Context, client *http.Client, method string, u *url.URL, body any, what string) (T, error) {
	var zero T
	req, err := buildRequest(ctx, method, u, body, what)
	if err != nil {
		return zero, err
	}

	resp, err := send(client, req, what)
	if err != nil {
		return zero, err
	}
	// defer runs when DoJSON returns; the body must be closed to give the connection back to the pool.
	// The function that gets the response closes it, so decode only reads.
	// The Close error is ignored: nothing useful can be done once the body is read.
	defer func() { _ = resp.Body.Close() }()

	return decode[T](resp, what)
}

// buildRequest turns the arguments into an *http.Request. A nil body sends nothing (GET, DELETE).
func buildRequest(ctx context.Context, method string, u *url.URL, body any, what string) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("httpclient: encode %s: %w", what, err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("httpclient: build request to %s: %w", what, err)
	}
	if bodyReader != nil {
		req.Header.Set(headerContentType, mimeJSON)
	}
	return req, nil
}

// send runs the request through the shared http.Client (timeouts, logging and X-Process-Id transports live there).
// ctx is already inside req (NewRequestWithContext), so it cancels the call.
// A transport failure becomes apperr.ErrTimeout (504) or apperr.ErrUnavailable (502); the original error stays in the chain.
func send(client *http.Client, req *http.Request, what string) (*http.Response, error) {
	resp, err := client.Do(req)
	if err == nil {
		return resp, nil
	}

	// The caller hung up: not an upstream fault. Check first: *url.Error wraps it and would become 502.
	if errors.Is(err, context.Canceled) {
		return nil, fmt.Errorf("httpclient: %s: %w", what, err)
	}

	// net.Error is an interface; *url.Error (what Client.Do returns) satisfies it with Timeout().
	// Timeout() is true for Client.Timeout and for a dial timeout.
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		// Two %w (Go 1.20): errors.Is finds ErrTimeout and the original error.
		return nil, fmt.Errorf("httpclient: %s: %w: %w", what, apperr.ErrTimeout, err)
	}
	return nil, fmt.Errorf("httpclient: %s: %w: %w", what, apperr.ErrUnavailable, err)
}

// decode reads the answer: 204 gives the zero value, 200 and 201 give envelope.Data, other statuses go to mapError.
// It does not close the body: DoJSON does.
// T is the type of the envelope "data", set at the call site (for example invoiceapi.Invoice).
func decode[T any](resp *http.Response, what string) (T, error) {
	var zero T

	// 204 No Content has no body, so there is nothing to decode.
	if resp.StatusCode == http.StatusNoContent {
		return zero, nil
	}

	// Decode before the status check: an error answer also has an envelope, and its message is what we repeat.
	var envelope dto.Response[T]
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	// 200 for reads and edits, 201 for create.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return zero, mapError(what, resp.StatusCode, envelope.Message)
	}
	if decodeErr != nil {
		return zero, fmt.Errorf("httpclient: decode %s: %w", what, decodeErr)
	}
	return envelope.Data, nil
}

// upstreamError is a 4xx answer of another service. Error() is the upstream message as is,
// so bff repeats it to its client; Unwrap() is the domain sentinel for errors.Is.
type upstreamError struct {
	message  string
	sentinel error
}

func (e *upstreamError) Error() string {
	if e.message == "" {
		return e.sentinel.Error()
	}
	return e.message
}

func (e *upstreamError) Unwrap() error { return e.sentinel }

// mapError maps an upstream 404/400/409 to a domain error so bff answers 404/400 and not 500.
// The envelope message is best effort: a decode failure leaves it empty.
func mapError(what string, status int, message string) error {
	switch status {
	case http.StatusNotFound:
		return &upstreamError{message: message, sentinel: apperr.ErrNotFound}
	case http.StatusBadRequest:
		return &upstreamError{message: message, sentinel: apperr.ErrInvalid}
	case http.StatusConflict:
		return &upstreamError{message: message, sentinel: apperr.ErrConflict}
	default:
		return fmt.Errorf("httpclient: %s: status %d: %s", what, status, message)
	}
}
