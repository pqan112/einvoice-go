// Package userapi is the typed client and shared DTOs for the user service.
package userapi

import "time"

// Role is the contract of GET /roles and GET /roles/{id}. Permissions is never null: a role without permissions gives [].
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// IDParam is the path parameter :id of /roles/{id} and /users/{id}. A Postgres id is a uuid.
type IDParam struct {
	ID string `uri:"id" binding:"required,uuid" path:"id" format:"uuid"`
}
