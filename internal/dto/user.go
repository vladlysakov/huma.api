package dto

import (
	"github.com/jackc/pgx/v5/pgtype"
	"huma.api/internal/storage/db"
)

type User struct {
	ID        pgtype.UUID        `json:"id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt pgtype.Timestamptz `json:"updatedAt"`
}

func NewJSONUser(in db.CoreUser) User {
	return User{
		ID:        in.ID,
		Name:      in.Name,
		Email:     in.Email,
		CreatedAt: in.CreatedAt,
		UpdatedAt: in.UpdatedAt,
	}
}

func ToJSONUsers(in []db.CoreUser) []User {
	out := make([]User, len(in))
	for i := range in {
		out[i] = NewJSONUser(in[i])
	}
	return out
}
