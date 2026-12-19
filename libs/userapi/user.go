package userapi

import "time"

// User is the contract of POST /users, GET /users and GET /users/{id}. Roles holds role ids and is never null: a user without roles gives [].
type User struct {
	ID        string    `json:"id"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Email     string    `json:"email"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CreateUserRequest is the body of POST /users. There is no password: credentials live in Keycloak (commit 27).
// binding tags = Gin rules in the user service, huma tags = the same rules for bff and its OpenAPI spec. Change both together.
// The uuid format of each role id is checked only by the user service (bff repeats its 400).
type CreateUserRequest struct {
	FirstName string   `json:"firstName" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	LastName  string   `json:"lastName" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	Email     string   `json:"email" binding:"required,email,max=254" format:"email" maxLength:"254"`
	Roles     []string `json:"roles" binding:"max=10,unique,dive,uuid" maxItems:"10" uniqueItems:"true" required:"false"`
}
