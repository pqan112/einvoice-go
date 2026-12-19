package user

import (
	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/filters"
)

const (
	usersPath = "/users"
	userPath  = "/users/:id"
)

// Register lists every user route. Global middleware is set in app.go, not here.
func Register(r gin.IRoutes, ctl *Controller) {
	// filters.Wrap(ctl.<method>) passes a method value (a function bound to ctl, not called here); Wrap turns it into a gin.HandlerFunc.
	r.POST(usersPath, filters.Wrap(ctl.create))
	r.GET(usersPath, filters.Wrap(ctl.list))
	r.GET(userPath, filters.Wrap(ctl.get))
}
