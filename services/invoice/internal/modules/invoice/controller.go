package invoice

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
)

// invoiceService is what the handler needs from the business layer.
type invoiceService interface {
	Create(ctx context.Context, req invoiceapi.CreateInvoiceRequest) (Invoice, error)
	Get(ctx context.Context, id string) (Invoice, error)
	Update(ctx context.Context, id string, req invoiceapi.UpdateInvoiceRequest) (Invoice, error)
	Delete(ctx context.Context, id string, hard bool) error
	List(ctx context.Context, q invoiceapi.ListQuery) (listquery.Page[Invoice], error)
}

// Controller is the HTTP layer of the invoice module.
type Controller struct {
	service invoiceService
}

func newController(service invoiceService) *Controller {
	return &Controller{service: service}
}

func (ctl *Controller) create(c *gin.Context) error {
	// Bind[T]: T is the type argument; c.ShouldBindJSON is a method value bound to c (passed, not called).
	req, err := filters.Bind[invoiceapi.CreateInvoiceRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	inv, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusCreated, toResponse(inv))
	return nil
}

func (ctl *Controller) get(c *gin.Context) error {
	p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}

	inv, err := ctl.service.Get(c.Request.Context(), p.ID)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(inv))
	return nil
}

func (ctl *Controller) update(c *gin.Context) error {
	p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}
	req, err := filters.Bind[invoiceapi.UpdateInvoiceRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	inv, err := ctl.service.Update(c.Request.Context(), p.ID, req)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(inv))
	return nil
}

func (ctl *Controller) delete(c *gin.Context) error {
	p, err := filters.Bind[invoiceapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}
	q, err := filters.Bind[invoiceapi.DeleteQuery](c.ShouldBindQuery)
	if err != nil {
		return err
	}

	if err := ctl.service.Delete(c.Request.Context(), p.ID, q.Hard); err != nil {
		return err
	}
	// 204 has no body, so no envelope. c.Status is the same call as c.Writer.WriteHeader in Gin.
	c.Status(http.StatusNoContent)
	return nil
}

func (ctl *Controller) list(c *gin.Context) error {
	q, err := filters.Bind[invoiceapi.ListQuery](c.ShouldBindQuery)
	if err != nil {
		return err
	}

	page, err := ctl.service.List(c.Request.Context(), q)
	if err != nil {
		return err
	}

	// Same page and meta, but the items go from stored documents to the JSON contract.
	response := listquery.Page[invoiceapi.Invoice]{Items: toListResponse(page.Items), Meta: page.Meta}
	dto.WriteJSON(c, http.StatusOK, response)
	return nil
}
