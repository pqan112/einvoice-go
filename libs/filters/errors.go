// Package filters turns errors and panics into the error response (NestJS AllExceptionFilter).
package filters

import (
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
)

// FieldError names one field that failed validation and the rule it broke (the validator tag, e.g. "required").
type FieldError struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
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

// errorBody is the error envelope {message, statusCode, processId} plus the optional field list.
type errorBody struct {
	Message    string       `json:"message"`
	StatusCode int          `json:"statusCode"`
	ProcessID  string       `json:"processId,omitempty"`
	Errors     []FieldError `json:"errors,omitempty"`
}

// Write sends the error envelope with the given status.
func Write(w http.ResponseWriter, r *http.Request, status int, message string) {
	writeBody(w, r, status, message, nil)
}

func writeBody(w http.ResponseWriter, r *http.Request, status int, message string, fields []FieldError) {
	dto.Write(w, status, errorBody{
		Message:    message,
		StatusCode: status,
		ProcessID:  middlewares.ProcessIDFrom(r.Context()),
		Errors:     fields,
	})
}

// NoRoute answers a request that matched no route with the 404 envelope.
func NoRoute(c *gin.Context) {
	Write(c.Writer, c.Request, http.StatusNotFound, "route not found")
}

// Errors is the one error path: a handler calls c.Error(err) and returns, this middleware writes the response.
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

	if status == http.StatusRequestEntityTooLarge {
		// Fixed text: the Go error text (*http.MaxBytesError) must not reach the client.
		Write(c.Writer, c.Request, status, "request body too large")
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
	default:
		return http.StatusInternalServerError
	}
}

// BindJSON decodes and validates the JSON body into obj. On failure it records a 400 (or 413)
// for the Errors middleware and returns false; the handler just returns.
func BindJSON(c *gin.Context, obj any) bool {
	err := c.ShouldBindJSON(obj)
	return recordBindError(c, err)
}

// BindURI validates the path parameters (:id) into obj by their `uri` tags. Same contract as BindJSON.
func BindURI(c *gin.Context, obj any) bool {
	err := c.ShouldBindUri(obj)
	return recordBindError(c, err)
}

// BindQuery decodes and validates the query string into obj. Same contract as BindJSON.
func BindQuery(c *gin.Context, obj any) bool {
	err := c.ShouldBindQuery(obj)
	return recordBindError(c, err)
}

func recordBindError(c *gin.Context, err error) bool {
	if err == nil {
		return true
	}
	_ = c.Error(toBindError(err)) // c.Error stores err for the Errors middleware; its return value is the same error
	return false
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
