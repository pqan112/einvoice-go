package filters

import "github.com/gin-gonic/gin"

// HandlerFunc is a Gin handler that returns its error instead of calling c.Error itself.
// It is a function type: any func(c *gin.Context) error can be used as one.
type HandlerFunc func(c *gin.Context) error

// Wrap adapts h to gin.HandlerFunc: a returned error goes to c.Error, and the Errors middleware writes it.
func Wrap(h HandlerFunc) gin.HandlerFunc {
	// Closure: captures h; Gin calls it once per request.
	return func(c *gin.Context) {
		if err := h(c); err != nil {
			_ = c.Error(err) // c.Error stores err for the Errors middleware; its return value is the same err
		}
	}
}

// Bind runs one Gin bind method into a new T and maps a failure to a 400 (or 413) error.
// Pass the method value, not a call: filters.Bind[invoiceapi.IDParam](c.ShouldBindUri).
// c.ShouldBindUri is a function that remembers c; T is the type argument, Go cannot infer it from bind.
func Bind[T any](bind func(obj any) error) (T, error) {
	var value T
	if err := bind(&value); err != nil {
		return value, toBindError(err)
	}
	return value, nil
}
