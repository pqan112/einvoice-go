package invoice

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// getInvoice answers GET /api/invoices/{id} by calling invoice through the typed client.
// client.GetInvoice is the method declared on *invoiceapi.Client (libs/invoiceapi); the client already knows invoice's URL.
func getInvoice(client *invoiceapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		// Bind[T]: T is the type argument; c.ShouldBindUri is a method value bound to c (passed, not called).
		p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}

		inv, err := client.GetInvoice(c.Request.Context(), p.ID)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, inv)
		return nil
	}
}

// listInvoices answers GET /api/invoices. bff checks the shape of the query (binding tags);
// invoice still owns the domain rules (sortBy whitelist, date range) and bff repeats its 400 message.
func listInvoices(client *invoiceapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		q, err := filters.Bind[invoiceapi.ListQuery](c.ShouldBindQuery)
		if err != nil {
			return err
		}

		page, err := client.ListInvoices(c.Request.Context(), q)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, page)
		return nil
	}
}

// createInvoice answers POST /api/invoices with 201. bff checks the shape of the body (binding tags);
// invoice still owns the rules and bff repeats its error message.
func createInvoice(client *invoiceapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		req, err := filters.Bind[invoiceapi.CreateInvoiceRequest](c.ShouldBindJSON)
		if err != nil {
			return err
		}

		inv, err := client.CreateInvoice(c.Request.Context(), req)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusCreated, inv)
		return nil
	}
}

// editInvoice answers PUT /api/invoices/{id}. bff checks the shape of the body (binding tags);
// invoice owns the rules (only a created invoice can change) and bff repeats its 404/409 message.
func editInvoice(client *invoiceapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}
		req, err := filters.Bind[invoiceapi.EditInvoiceRequest](c.ShouldBindJSON)
		if err != nil {
			return err
		}

		inv, err := client.EditInvoice(c.Request.Context(), p.ID, req)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, inv)
		return nil
	}
}

// deleteInvoice answers DELETE /api/invoices/{id}[?hard=true] with 204 and no body.
func deleteInvoice(client *invoiceapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}
		q, err := filters.Bind[invoiceapi.DeleteQuery](c.ShouldBindQuery)
		if err != nil {
			return err
		}

		if err := client.DeleteInvoice(c.Request.Context(), p.ID, q.Hard); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}
}
