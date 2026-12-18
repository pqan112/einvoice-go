package role

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// roleService is what the handler needs from the business layer (the layer boundary, same as the product module).
type roleService interface {
	Get(ctx context.Context, id string) (db.GetRoleRow, error)
	List(ctx context.Context) ([]db.ListRolesRow, error)
}

// Controller is the HTTP layer of the role module.
type Controller struct {
	service roleService
}

func newController(service roleService) *Controller {
	return &Controller{service: service}
}

func (ctl *Controller) get(c *gin.Context) error {
	p, err := filters.Bind[userapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}

	role, err := ctl.service.Get(c.Request.Context(), p.ID)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toResponse(role))
	return nil
}

func (ctl *Controller) list(c *gin.Context) error {
	roles, err := ctl.service.List(c.Request.Context())
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusOK, toListResponse(roles))
	return nil
}
