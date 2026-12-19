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

// CreateUserRequest is the body of POST /users. Password goes to Keycloak (via the authorizer) and is never stored in Postgres.
// min=3 is a dev rule (no password policy in the Keycloak realm); raise it for production.
// binding tags = Gin rules in the user service, huma tags = the same rules for bff and its OpenAPI spec. Change both together.
// The uuid format of each role id is checked only by the user service (bff repeats its 400).
type CreateUserRequest struct {
	FirstName string   `json:"firstName" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	LastName  string   `json:"lastName" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	Email     string   `json:"email" binding:"required,email,max=254" format:"email" maxLength:"254"`
	Password  string   `json:"password" binding:"required,min=3,max=128" minLength:"3" maxLength:"128"`
	Roles     []string `json:"roles" binding:"max=10,unique,dive,uuid" maxItems:"10" uniqueItems:"true" required:"false"`
}
