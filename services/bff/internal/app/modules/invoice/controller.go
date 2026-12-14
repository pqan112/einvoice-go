package invoice

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// GetInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
// client.GetInvoice is the method declared on *invoiceapi.Client (libs/invoiceapi); the client already knows invoice's URL.
func GetInvoice(client *invoiceapi.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		inv, err := client.GetInvoice(c.Request.Context(), c.Param("id"))
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, inv)
	}
}

// ListInvoices answers GET /api/invoices. bff checks the shape of the query (binding tags);
// invoice still owns the domain rules (sortBy whitelist, date range) and bff repeats its 400 message.
func ListInvoices(client *invoiceapi.Client) gin.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) {
		var q invoiceapi.ListQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			// Two %w wrap both errors: errors.Is(bindErr, apperr.ErrInvalid) is true and the validator text stays in the message.
			bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
			filters.WriteError(c, bindErr)
			return
		}

		page, err := client.ListInvoices(c.Request.Context(), q)
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, page)
	}
}

// CreateInvoice answers POST /api/invoices with 201. bff checks the shape of the body (binding tags);
// invoice still owns the rules and bff repeats its error message.
func CreateInvoice(client *invoiceapi.Client) gin.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) {
		var req invoiceapi.CreateInvoiceRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
			filters.WriteError(c, bindErr)
			return
		}

		inv, err := client.CreateInvoice(c.Request.Context(), req)
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusCreated, inv)
	}
}

// EditInvoice answers PUT /api/invoices/{id}. bff checks the shape of the body (binding tags);
// invoice owns the rules (only a created invoice can change) and bff repeats its 404/409 message.
func EditInvoice(client *invoiceapi.Client) gin.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) {
		var req invoiceapi.EditInvoiceRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
			filters.WriteError(c, bindErr)
			return
		}

		inv, err := client.EditInvoice(c.Request.Context(), c.Param("id"), req)
		if err != nil {
			filters.WriteError(c, err)
			return
		}
		dto.WriteJSON(c, http.StatusOK, inv)
	}
}

// DeleteInvoice answers DELETE /api/invoices/{id}[?hard=true] with 204 and no body.
func DeleteInvoice(client *invoiceapi.Client) gin.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) {
		var q invoiceapi.DeleteQuery
		if err := c.ShouldBindQuery(&q); err != nil {
			bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
			filters.WriteError(c, bindErr)
			return
		}

		if err := client.DeleteInvoice(c.Request.Context(), c.Param("id"), q.Hard); err != nil {
			filters.WriteError(c, err)
			return
		}
		c.Writer.WriteHeader(http.StatusNoContent)
	}
}
