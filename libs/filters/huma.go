package filters

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pqan/einvoice/libs/middlewares"
)

// Short rule codes sent to the client in errors[].rule (same names as the Gin validator tags).
const (
	ruleRequired = "required"
	ruleNotBlank = "notblank"
	ruleMongoDB  = "mongodb"
	ruleMax      = "max"
	ruleMin      = "min"
	ruleOneOf    = "oneof"
	ruleEmail    = "email"
	ruleUUID     = "uuid"
)

// Patterns of the huma tags in libs/*api; the table below recognises them by the huma message.
const (
	patternNotBlank = `\S`
	patternMongoID  = `^[a-f0-9]{24}$`
)

// Prefixes of huma's own message texts. Pinned to huma v2.41.0 (libs/validation/messages.go in huma):
// re-check this table when huma is upgraded.
const (
	msgRequiredPrefix = "expected required property "
	msgRequiredSuffix = " to be present"
)

// ruleRow maps the start of a huma message to a rule code and a default human text.
// {N} in text is replaced by what follows the prefix in the huma message (a number, or the list for oneof).
type ruleRow struct {
	prefix string
	rule   string
	text   string
}

var ruleRows = []ruleRow{
	{"expected length <= ", ruleMax, "must be at most {N} characters"},
	{"expected length >= ", ruleMin, "must be at least {N} characters"},
	{"expected array length <= ", ruleMax, "must have at most {N} items"},
	{"expected array length >= ", ruleMin, "must have at least {N} items"},
	{"expected number >= ", ruleMin, "must be at least {N}"},
	{"expected number > ", ruleMin, "must be greater than {N}"},
	{"expected number <= ", ruleMax, "must be at most {N}"},
	{"expected number < ", ruleMax, "must be less than {N}"},
	{"expected value to be one of ", ruleOneOf, "must be one of {N}"},
	{"expected string to be RFC 5322 email", ruleEmail, "must be a valid email address"},
	{"expected string to be RFC 4122 uuid", ruleUUID, "must be a valid uuid"},
	{"expected string to match pattern " + patternNotBlank, ruleNotBlank, "must not be blank"},
	{"expected string to match pattern " + patternMongoID, ruleMongoDB, "must be a 24-character hex id"},
}

// locationPrefixes are the huma Location starts that are not part of the field name (body.client.name -> client.name).
var locationPrefixes = []string{"body", "query", "path"}

// UseHuma makes huma build its errors with our envelope. huma keeps its error builders in two package variables;
// replacing them is the documented way to change the error shape. Call it once, before the first huma.Register:
// huma reads the error type at register time to write the error schema of the OpenAPI spec.
func UseHuma() {
	huma.NewErrorWithContext = newHumaError
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		return newHumaError(nil, status, msg, errs...)
	}
}

// newHumaError is huma.NewErrorWithContext. hctx is nil when huma has no request (schema building).
// A handler returns its error unchanged: huma calls this with status 500 and the error, and we map it like writeError does.
func newHumaError(hctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
	ctx := context.Background()
	if hctx != nil {
		ctx = hctx.Context()
	}

	if status == http.StatusInternalServerError && len(errs) > 0 {
		return newHandlerError(ctx, errs[0])
	}
	if status == http.StatusRequestEntityTooLarge {
		return newErrorResponse(ctx, status, TooLargeMessage, nil)
	}
	if status == http.StatusUnprocessableEntity {
		// huma answers 422 for a failed validation; our contract (and NestJS ValidationPipe) is 400.
		return newErrorResponse(ctx, http.StatusBadRequest, validationMessage, fieldErrorsOf(errs))
	}
	return newErrorResponse(ctx, status, msg, fieldErrorsOf(errs))
}

// newHandlerError maps an error returned by a handler: apperr errors to 4xx with their text,
// anything else to a generic 500 (the cause goes to the log only, like writeError).
func newHandlerError(ctx context.Context, err error) *ErrorResponse {
	status := statusOf(err)
	switch status {
	case http.StatusInternalServerError:
		slog.ErrorContext(
			ctx, "unhandled error",
			"process_id", middlewares.ProcessIDFrom(ctx),
			"error", err,
		)
		return newErrorResponse(ctx, status, internalMessage, nil)
	default:
		if message, fixed := fixedMessages[status]; fixed {
			return newErrorResponse(ctx, status, message, nil)
		}
		return newErrorResponse(ctx, status, err.Error(), nil)
	}
}

// fieldErrorsOf turns huma validation details into errors[]; errors without details are skipped.
func fieldErrorsOf(errs []error) []FieldError {
	var fields []FieldError
	for _, err := range errs {
		var detailer huma.ErrorDetailer
		// errors.As with an interface target finds the first error in the chain that has ErrorDetail().
		if !errors.As(err, &detailer) {
			continue
		}
		fields = append(fields, fieldErrorOf(detailer.ErrorDetail()))
	}
	return fields
}

func fieldErrorOf(detail *huma.ErrorDetail) FieldError {
	field := stripLocationPrefix(detail.Location)

	// For a missing field huma points at the parent object; the name is only in the message.
	if name, ok := requiredProperty(detail.Message); ok {
		return FieldError{
			Field:   joinField(field, name),
			Rule:    ruleRequired,
			Message: "is required",
		}
	}

	for _, row := range ruleRows {
		arg, found := strings.CutPrefix(detail.Message, row.prefix)
		if found {
			return FieldError{
				Field:   field,
				Rule:    row.rule,
				Message: strings.ReplaceAll(row.text, "{N}", arg),
			}
		}
	}
	// Unknown message: pass huma's text through, so nothing is hidden.
	return FieldError{Field: field, Rule: detail.Message, Message: detail.Message}
}

// requiredProperty extracts X from "expected required property X to be present".
func requiredProperty(message string) (string, bool) {
	rest, found := strings.CutPrefix(message, msgRequiredPrefix)
	if !found {
		return "", false
	}
	return strings.CutSuffix(rest, msgRequiredSuffix)
}

// stripLocationPrefix turns "body.client.name" into "client.name"; a bare "body" becomes "".
func stripLocationPrefix(location string) string {
	for _, prefix := range locationPrefixes {
		if location == prefix {
			return ""
		}
		if rest, found := strings.CutPrefix(location, prefix+"."); found {
			return rest
		}
	}
	return location
}

func joinField(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}
