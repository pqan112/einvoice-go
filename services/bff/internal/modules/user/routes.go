package user

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pqan/einvoice/libs/userapi"
)

const (
	usersPath = "/users"
	userPath  = "/users/{id}"
	tagUsers  = "users"
)

// Register adds every user route as a huma operation; the OpenAPI spec is built from these and the input/output structs.
// api paths are relative to the /api group. Global middleware is set in app.go, not here.
func Register(api huma.API, client *userapi.Client) {
	tags := []string{tagUsers}

	huma.Register(api, huma.Operation{
		OperationID:   "createUser",
		Method:        http.MethodPost,
		Path:          usersPath,
		Summary:       "Create a user. password is stored in Keycloak only; roles holds role ids.",
		Tags:          tags,
		DefaultStatus: http.StatusCreated,
	}, createUser(client))

	huma.Register(api, huma.Operation{
		OperationID: "listUsers",
		Method:      http.MethodGet,
		Path:        usersPath,
		Summary:     "List users with pagination, search and sort.",
		Tags:        tags,
	}, listUsers(client))

	huma.Register(api, huma.Operation{
		OperationID: "getUser",
		Method:      http.MethodGet,
		Path:        userPath,
		Summary:     "Get one user.",
		Tags:        tags,
	}, getUser(client))
}
