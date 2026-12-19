package user

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// userService is what the handler needs from the business layer (the layer boundary, same as the product module).
type userService interface {
	Create(ctx context.Context, req userapi.CreateUserRequest) (db.GetUserRow, error)
	Get(ctx context.Context, id string) (db.GetUserRow, error)
	List(ctx context.Context, q listquery.Params) (listquery.Page[db.ListUsersRow], error)
}

// Controller is the HTTP layer of the user module.
type Controller struct {
	service userService
}

func newController(service userService) *Controller {
	return &Controller{service: service}
}

func (ctl *Controller) create(c *gin.Context) error {
	// Bind[T]: T is the type argument; c.ShouldBindJSON is a method value bound to c (passed, not called).
	req, err := filters.Bind[userapi.CreateUserRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	user, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusCreated, toResponse(user))
	return nil
}

func (ctl *Controller) get(c *gin.Context) error {
	p, err := filters.Bind[userapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}

	user, err := ctl.service.Get(c.Request.Context(), p.ID)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(user))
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
	response := listquery.Page[userapi.User]{Items: toListResponse(page.Items), Meta: page.Meta}
	dto.WriteJSON(c, http.StatusOK, response)
	return nil
}
