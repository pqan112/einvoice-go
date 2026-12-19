package user

import (
	"context"
	"net/http"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/userapi"
)

// Input struct for huma: huma fills a struct from the request and validates it with the huma tags.
// A field named Body is the JSON body.
type createInput struct {
	Body userapi.CreateUserRequest
}

// Every handler returns the typed-client error unchanged: filters.UseHuma maps it to the error envelope.
// Each factory below is a closure that keeps client; huma calls the returned function once per request.

// createUser answers POST /api/users with 201 (DefaultStatus in routes.go; the envelope repeats it).
// user still owns the rules (unique email, known role ids) and bff repeats its error message.
func createUser(client *userapi.Client) func(context.Context, *createInput) (*dto.Output[userapi.User], error) {
	return func(ctx context.Context, in *createInput) (*dto.Output[userapi.User], error) {
		user, err := client.CreateUser(ctx, in.Body)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusCreated, user)
		return &dto.Output[userapi.User]{Body: body}, nil
	}
}

// listUsers answers GET /api/users. user still owns the sortBy whitelist and bff repeats its 400 message.
func listUsers(client *userapi.Client) func(context.Context, *listquery.Params) (*dto.Output[listquery.Page[userapi.User]], error) {
	return func(ctx context.Context, in *listquery.Params) (*dto.Output[listquery.Page[userapi.User]], error) {
		page, err := client.ListUsers(ctx, *in)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, page)
		return &dto.Output[listquery.Page[userapi.User]]{Body: body}, nil
	}
}

// getUser answers GET /api/users/{id} by calling user through the typed client.
func getUser(client *userapi.Client) func(context.Context, *userapi.IDParam) (*dto.Output[userapi.User], error) {
	return func(ctx context.Context, in *userapi.IDParam) (*dto.Output[userapi.User], error) {
		user, err := client.GetUser(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		body := dto.NewResponse(ctx, http.StatusOK, user)
		return &dto.Output[userapi.User]{Body: body}, nil
	}
}
