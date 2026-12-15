package product

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
	"github.com/pqan/einvoice/services/product/internal/db"
)

// productService is what the handler needs from the business layer. It has more than 3 methods on purpose: it is the layer boundary (mirrors the invoice module) and lets commit 53 fake the service.
type productService interface {
	Create(ctx context.Context, req productapi.CreateProductRequest) (db.Product, error)
	Get(ctx context.Context, id string) (db.Product, error)
	Update(ctx context.Context, id string, req productapi.UpdateProductRequest) (db.Product, error)
	Delete(ctx context.Context, id string, hard bool) error
	List(ctx context.Context, q listquery.Params) (listquery.Page[db.Product], error)
	Lookup(ctx context.Context, ids []string) ([]db.Product, error)
}

// Controller is the HTTP layer of the product module.
type Controller struct {
	service productService
}

func newController(service productService) *Controller {
	return &Controller{service: service}
}

func (ctl *Controller) create(c *gin.Context) error {
	// Bind[T]: T is the type argument; c.ShouldBindJSON is a method value bound to c (passed, not called).
	req, err := filters.Bind[productapi.CreateProductRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	product, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		return err
	}
	resp := toResponse(product)
	dto.WriteJSON(c, http.StatusCreated, resp)
	return nil
}

func (ctl *Controller) get(c *gin.Context) error {
	p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}

	product, err := ctl.service.Get(c.Request.Context(), p.ID)
	if err != nil {
		return err
	}
	resp := toResponse(product)
	dto.WriteJSON(c, http.StatusOK, resp)
	return nil
}

func (ctl *Controller) update(c *gin.Context) error {
	p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}
	req, err := filters.Bind[productapi.UpdateProductRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	product, err := ctl.service.Update(c.Request.Context(), p.ID, req)
	if err != nil {
		return err
	}
	resp := toResponse(product)
	dto.WriteJSON(c, http.StatusOK, resp)
	return nil
}

func (ctl *Controller) delete(c *gin.Context) error {
	p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}
	q, err := filters.Bind[productapi.DeleteQuery](c.ShouldBindQuery)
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
	q, err := filters.Bind[listquery.Params](c.ShouldBindQuery)
	if err != nil {
		return err
	}

	page, err := ctl.service.List(c.Request.Context(), q)
	if err != nil {
		return err
	}

	// Same page and meta, but the items go from stored rows to the JSON contract.
	response := listquery.Page[productapi.Product]{Items: toListResponse(page.Items), Meta: page.Meta}
	dto.WriteJSON(c, http.StatusOK, response)
	return nil
}

// lookup answers with the products that exist; ids that are missing or soft-deleted are simply not in data.
func (ctl *Controller) lookup(c *gin.Context) error {
	req, err := filters.Bind[productapi.LookupRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	products, err := ctl.service.Lookup(c.Request.Context(), req.IDs)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toListResponse(products))
	return nil
}
