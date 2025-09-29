package schemas

import (
	"huma.api/internal/auth/request/schemas"
	"huma.api/internal/storage/db"
)

type SingleRetrieveInput struct {
	ID string `path:"id" maxLength:"50" doc:"User id"`
	schemas.AuthenticationInput
}

type CreateInput struct {
	Body *struct {
		Name     string `json:"name" maxLength:"255" minLength:"5" nullable:"true"`
		Email    string `json:"email" maxLength:"255" minLength:"5" required:"true" format:"email"`
		Password string `json:"password" maxLength:"255" minLength:"5" required:"true" format:"password"`
	} `json:"body" required:"true"`
}

type LoginInput struct {
	Body *struct {
		Email    string `json:"email" maxLength:"255" minLength:"5" required:"true" format:"email"`
		Password string `json:"password" maxLength:"255" minLength:"5" required:"true" format:"password"`
	} `json:"body" required:"true"`
}

func (ci CreateInput) AsDBParams(role string) *db.CreateParams {
	return &db.CreateParams{
		Name:     ci.Body.Name,
		Email:    ci.Body.Email,
		Password: ci.Body.Password,
		Role:     role,
	}
}

type PatchPayload struct {
	Name  string `json:"name" maxLength:"255" minLength:"5" nullable:"true"`
	Email string `json:"email" maxLength:"255" minLength:"5" nullable:"true" format:"email"`
}

type PatchUser struct {
	ID   string        `path:"id" maxLength:"50" doc:"User id"`
	Body *PatchPayload `json:"body" required:"true"`
	schemas.AuthenticationInput
}

func (p PatchUser) AsDBParams() db.UpdateParams {
	return db.UpdateParams{
		Name:  p.Body.Name,
		Email: p.Body.Email,
	}
}

type AuthInput struct {
	ID string `path:"id" maxLength:"50" doc:"User id"`
	schemas.AuthenticationInput
}
