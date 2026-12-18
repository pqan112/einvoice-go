package role

import (
	"github.com/pqan/einvoice/libs/userapi"
	"github.com/pqan/einvoice/services/user/internal/db"
)

// toResponse maps the stored row to the shared JSON contract.
func toResponse(r db.GetRoleRow) userapi.Role {
	// A nil slice would be JSON null; the SQL already returns {}, this guards the JSON boundary.
	permissions := r.Permissions
	if permissions == nil {
		permissions = []string{}
	}
	return userapi.Role{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		Permissions: permissions,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

// toListResponse maps stored rows to the JSON contract. The result is never nil, so JSON shows [] and not null.
func toListResponse(roles []db.ListRolesRow) []userapi.Role {
	result := make([]userapi.Role, 0, len(roles))
	for _, r := range roles {
		// Struct conversion: ListRolesRow and GetRoleRow have the same fields in the same order, so Go copies the value.
		result = append(result, toResponse(db.GetRoleRow(r)))
	}
	return result
}
