package invoice

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
)

// invoiceService is what the handler needs from the business layer.
type invoiceService interface {
	Create(ctx context.Context, req CreateInvoiceRequest) (Invoice, error)
	Get(ctx context.Context, id string) (Invoice, error)
	List(ctx context.Context, q ListInvoicesQuery) (listquery.Page[Invoice], error)
}

// Controller is the HTTP layer of the invoice module.
type Controller struct {
	service invoiceService
	logger  *slog.Logger
}

func newController(service invoiceService, logger *slog.Logger) *Controller {
	return &Controller{service: service, logger: logger.With("component", "invoice.controller")}
}

func (ctl *Controller) create(c *gin.Context) {
	var req CreateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Two %w wrap both errors: errors.Is(bindErr, apperr.ErrInvalid) is true and the validator text stays in the message.
		bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
		filters.WriteError(c, ctl.logger, bindErr)
		return
	}

	inv, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		filters.WriteError(c, ctl.logger, err)
		return
	}
	dto.WriteJSON(c, http.StatusCreated, toResponse(inv))
}

func (ctl *Controller) get(c *gin.Context) {
	inv, err := ctl.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		filters.WriteError(c, ctl.logger, err)
		return
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(inv))
}

func (ctl *Controller) list(c *gin.Context) {
	var q ListInvoicesQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		bindErr := fmt.Errorf("%w: %w", apperr.ErrInvalid, err)
		filters.WriteError(c, ctl.logger, bindErr)
		return
	}

	page, err := ctl.service.List(c.Request.Context(), q)
	if err != nil {
		filters.WriteError(c, ctl.logger, err)
		return
	}

	// Same page and meta, but the items go from stored documents to the JSON contract.
	response := listquery.Page[invoiceapi.Invoice]{Items: toListResponse(page.Items), Meta: page.Meta}
	dto.WriteJSON(c, http.StatusOK, response)
}
