package role

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
)

const (
	rolesPath = "/roles"
	rolePath  = "/roles/:id"
)

// Register lists every role route. Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, ctl *Controller) {
	// filters.Wrap(ctl.<method>) passes a method value (a function bound to ctl, not called here); Wrap turns it into a gin.HandlerFunc.
	r.GET(rolesPath, filters.Wrap(ctl.list))
	r.GET(rolePath, filters.Wrap(ctl.get))
}
