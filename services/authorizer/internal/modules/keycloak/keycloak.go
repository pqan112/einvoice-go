// Package keycloak is the keycloak module: controller -> service -> client (the Admin REST client plays the repo role).
package keycloak

import (
	"net/http"

	"github.com/pqan/einvoice/services/authorizer/internal/config"
)

// New wires client, service and controller. base is the shared outbound http.Client.
func New(cfg config.Config, base *http.Client) *Controller {
	keycloakClient := newClient(cfg, base)
	svc := newService(keycloakClient)
	return newController(svc)
}
