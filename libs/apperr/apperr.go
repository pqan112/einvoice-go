// Package apperr holds the domain errors services return; libs/filters maps them to HTTP statuses.
// Services wrap them with fmt.Errorf("...: %w", apperr.ErrNotFound) and never import net/http.
package apperr

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid input")
	// ErrUnavailable and ErrTimeout: a downstream call failed at transport level; filters map them to 502 and 504.
	ErrUnavailable = errors.New("upstream unavailable")
	ErrTimeout     = errors.New("upstream timeout")
)
