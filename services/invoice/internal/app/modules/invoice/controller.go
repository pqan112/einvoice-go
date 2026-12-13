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
)

// invoiceService is what the handler needs from the business layer.
type invoiceService interface {
	Create(ctx context.Context, req CreateInvoiceRequest) (Invoice, error)
	Get(ctx context.Context, id string) (Invoice, error)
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
