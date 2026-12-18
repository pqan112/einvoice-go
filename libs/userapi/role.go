// Package userapi holds the shared DTOs of the user service. The typed HTTP client comes with its first caller.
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

// IDParam is the path parameter :id of /roles/{id}. A Postgres id is a uuid.
type IDParam struct {
	ID string `uri:"id" binding:"required,uuid" path:"id" format:"uuid"`
}
