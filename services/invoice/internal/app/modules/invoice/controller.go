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
	Edit(ctx context.Context, id string, req invoiceapi.EditInvoiceRequest) (Invoice, error)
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

func (ctl *Controller) create(c *gin.Context) {
	var req invoiceapi.CreateInvoiceRequest
	if !filters.BindJSON(c, &req) {
		return
	}

	inv, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	dto.WriteJSON(c, http.StatusCreated, toResponse(inv))
}

func (ctl *Controller) get(c *gin.Context) {
	var p invoiceapi.IDParam
	if !filters.BindURI(c, &p) {
		return
	}

	inv, err := ctl.service.Get(c.Request.Context(), p.ID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(inv))
}

func (ctl *Controller) edit(c *gin.Context) {
	var p invoiceapi.IDParam
	if !filters.BindURI(c, &p) {
		return
	}
	var req invoiceapi.EditInvoiceRequest
	if !filters.BindJSON(c, &req) {
		return
	}

	inv, err := ctl.service.Edit(c.Request.Context(), p.ID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(inv))
}

func (ctl *Controller) delete(c *gin.Context) {
	var p invoiceapi.IDParam
	if !filters.BindURI(c, &p) {
		return
	}
	var q invoiceapi.DeleteQuery
	if !filters.BindQuery(c, &q) {
		return
	}

	if err := ctl.service.Delete(c.Request.Context(), p.ID, q.Hard); err != nil {
		_ = c.Error(err)
		return
	}
	// 204 has no body, so no envelope. c.Status is the same call as c.Writer.WriteHeader in Gin.
	c.Status(http.StatusNoContent)
}

func (ctl *Controller) list(c *gin.Context) {
	var q invoiceapi.ListQuery
	if !filters.BindQuery(c, &q) {
		return
	}

	page, err := ctl.service.List(c.Request.Context(), q)
	if err != nil {
		_ = c.Error(err)
		return
	}

	// Same page and meta, but the items go from stored documents to the JSON contract.
	response := listquery.Page[invoiceapi.Invoice]{Items: toListResponse(page.Items), Meta: page.Meta}
	dto.WriteJSON(c, http.StatusOK, response)
}
