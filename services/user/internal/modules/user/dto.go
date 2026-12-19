package user

import (
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// toResponse maps the stored row to the shared JSON contract.
func toResponse(u db.GetUserRow) userapi.User {
	// The SQL returns {} for no roles; the result is never nil, so JSON shows [] and not null.
	roles := make([]string, 0, len(u.Roles))
	for _, roleID := range u.Roles {
		roles = append(roles, roleID.String())
	}
	return userapi.User{
		ID:        u.ID.String(),
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		Roles:     roles,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// toListResponse maps stored rows to the JSON contract. The result is never nil, so JSON shows [] and not null.
func toListResponse(users []db.ListUsersRow) []userapi.User {
	result := make([]userapi.User, 0, len(users))
	for _, u := range users {
		// Struct conversion: ListUsersRow and GetUserRow have the same fields in the same order, so Go copies the value.
		result = append(result, toResponse(db.GetUserRow(u)))
	}
	return result
}
