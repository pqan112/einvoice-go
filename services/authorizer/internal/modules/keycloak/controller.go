package keycloak

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/authorizerapi"
	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
)

// keycloakService is what the handler needs from the business layer.
type keycloakService interface {
	CreateUser(ctx context.Context, req authorizerapi.CreateKeycloakUserRequest) (string, error)
	DeleteUser(ctx context.Context, id string) error
}

// Controller is the HTTP layer of the keycloak module.
type Controller struct {
	service keycloakService
}

func newController(service keycloakService) *Controller {
	return &Controller{service: service}
}

func (ctl *Controller) createUser(c *gin.Context) error {
	req, err := filters.Bind[authorizerapi.CreateKeycloakUserRequest](c.ShouldBindJSON)
	if err != nil {
		return err
	}

	id, err := ctl.service.CreateUser(c.Request.Context(), req)
	if err != nil {
		return err
	}
	dto.WriteJSON(c, http.StatusCreated, authorizerapi.KeycloakUser{ID: id})
	return nil
}

func (ctl *Controller) deleteUser(c *gin.Context) error {
	p, err := filters.Bind[authorizerapi.IDParam](c.ShouldBindUri)
	if err != nil {
		return err
	}

	if err := ctl.service.DeleteUser(c.Request.Context(), p.ID); err != nil {
		return err
	}
	// 204 has no body, so no envelope.
	c.Status(http.StatusNoContent)
	return nil
}
