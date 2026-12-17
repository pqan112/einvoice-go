// Package filters turns errors and panics into the error response (NestJS AllExceptionFilter).
package filters

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/middlewares"
)

const (
	internalMessage   = "internal server error"
	validationMessage = "validation failed"
	// TooLargeMessage, UnavailableMessage and TimeoutMessage are fixed texts: Go error text must not reach the client.
	TooLargeMessage    = "request body too large"
	UnavailableMessage = "upstream service unavailable"
	TimeoutMessage     = "upstream service timeout"
)

// fixedMessages maps a status to its fixed client text (see the const block above).
var fixedMessages = map[int]string{
	http.StatusRequestEntityTooLarge: TooLargeMessage,
	http.StatusBadGateway:            UnavailableMessage,
	http.StatusGatewayTimeout:        TimeoutMessage,
}

// FieldError names one field that failed validation and the rule it broke (a short code, e.g. "required").
// Message is a human text for the rule; only the huma path (bff) fills it, the Gin services leave it empty.
type FieldError struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message,omitempty"`
}

// ValidationError is a bind error with the failed fields; it is an apperr.ErrInvalid (400).
type ValidationError struct {
	cause  error
	Fields []FieldError
}

// Error makes *ValidationError an error; pointer receiver, so errors.As finds it through the chain.
func (e *ValidationError) Error() string {
	return validationMessage + ": " + e.cause.Error()
}

// Unwrap returns two errors, so errors.Is(err, apperr.ErrInvalid) and errors.As for the validator error both work.
func (e *ValidationError) Unwrap() []error {
	return []error{apperr.ErrInvalid, e.cause}
}

// ErrorResponse is the error envelope {message, statusCode, processId} plus the optional field list.
// It is exported because huma names the error schema in the OpenAPI spec after this type.
type ErrorResponse struct {
	Message    string       `json:"message"`
	StatusCode int          `json:"statusCode"`
	ProcessID  string       `json:"processId,omitempty"`
	Errors     []FieldError `json:"errors,omitempty"`
}

// Error and GetStatus (pointer receiver) make *ErrorResponse satisfy huma.StatusError, so huma can return it.
func (e *ErrorResponse) Error() string {
	return e.Message
}

func (e *ErrorResponse) GetStatus() int {
	return e.StatusCode
}

func newErrorResponse(ctx context.Context, status int, message string, fields []FieldError) *ErrorResponse {
	return &ErrorResponse{
		Message:    message,
		StatusCode: status,
		ProcessID:  middlewares.ProcessIDFrom(ctx),
		Errors:     fields,
	}
}

// Write sends the error envelope with the given status.
func Write(w http.ResponseWriter, r *http.Request, status int, message string) {
	writeBody(w, r, status, message, nil)
}

func writeBody(w http.ResponseWriter, r *http.Request, status int, message string, fields []FieldError) {
	dto.Write(w, status, newErrorResponse(r.Context(), status, message, fields))
}

// NoRoute answers a request that matched no route with the 404 envelope.
func NoRoute(c *gin.Context) {
	Write(c.Writer, c.Request, http.StatusNotFound, "route not found")
}

// Errors is the one error path: a handler returns an error (Wrap passes it to c.Error) or calls c.Error itself,
// and this middleware writes the response.
// Register it inside RequestLog (so the log line sees the final status) and outside the handlers.
func Errors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		writeError(c, c.Errors.Last().Err)
	}
}

// writeError maps err to a status and writes it. Only mapped (4xx) errors show their text;
// anything else is a 500 with a generic message, and the cause goes to the log only.
func writeError(c *gin.Context, err error) {
	ctx := c.Request.Context()
	status := statusOf(err)
	if status == http.StatusInternalServerError {
		slog.ErrorContext(
			ctx, "unhandled error",
			"process_id", middlewares.ProcessIDFrom(ctx),
			"error", err,
		)
		Write(c.Writer, c.Request, status, internalMessage)
		return
	}

	if message, fixed := fixedMessages[status]; fixed {
		Write(c.Writer, c.Request, status, message)
		return
	}

	// errors.As finds *ValidationError anywhere in the chain; the pointer target is filled when it matches.
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		writeBody(c.Writer, c.Request, status, validationMessage, validationErr.Fields)
		return
	}
	Write(c.Writer, c.Request, status, err.Error())
}

func statusOf(err error) int {
	// Before ErrInvalid: a too-large body is also wrapped as ErrInvalid by the bind helpers.
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return http.StatusRequestEntityTooLarge
	}
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, apperr.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, apperr.ErrTimeout):
		return http.StatusGatewayTimeout
	case errors.Is(err, apperr.ErrUnavailable):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

func toBindError(err error) error {
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		// Two %w wrap both errors: errors.Is(bindErr, apperr.ErrInvalid) is true and the original text stays in the message.
		return fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
	}

	fields := make([]FieldError, 0, len(invalid))
	for _, fieldErr := range invalid {
		fields = append(fields, FieldError{Field: fieldPath(fieldErr), Rule: fieldErr.Tag()})
	}
	return &ValidationError{cause: err, Fields: fields}
}

// fieldPath turns "CreateInvoiceRequest.client.name" into "client.name" (the namespace starts with the struct name).
func fieldPath(fieldErr validator.FieldError) string {
	_, path, found := strings.Cut(fieldErr.Namespace(), ".")
	if !found {
		return fieldErr.Field()
	}
	return path
}

// RegisterValidators adds the "notblank" rule and makes validator report json/form/uri tag names.
// Call it once at startup, before the first bind (Gin caches struct tags on first use).
func RegisterValidators() error {
	// Engine returns any; for Gin's default validator it is a *validator.Validate.
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return errors.New("gin validator engine is not *validator.Validate")
	}
	engine.RegisterTagNameFunc(tagName)
	if err := engine.RegisterValidation("notblank", validators.NotBlank); err != nil {
		// %w keeps the validator error, so errors.Is/As can still find the cause.
		return fmt.Errorf("register notblank: %w", err)
	}
	return nil
}

// wireTagKeys are the struct tags that name a field on the wire, in lookup order.
const (
	tagJSON = "json"
	tagForm = "form"
	tagURI  = "uri"
)

var wireTagKeys = []string{tagJSON, tagForm, tagURI}

// tagName is the name a field has on the wire: its json, form or uri tag, else the Go name.
func tagName(field reflect.StructField) string {
	for _, key := range wireTagKeys {
		name, _, _ := strings.Cut(field.Tag.Get(key), ",")
		if name != "" && name != "-" {
			return name
		}
	}
	return field.Name
}
