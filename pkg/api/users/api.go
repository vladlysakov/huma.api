package users

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"huma.api/internal/auth/jwt"
	"huma.api/internal/storage/db"
)

type Service interface {
	Get(context.Context, string) (db.CoreUser, error)
	GetMany(context.Context, int32, int32) ([]db.CoreUser, error)
	Count(context.Context) (int64, error)
	Delete(context.Context, string) error
	Patch(context.Context, string, db.UpdateParams) (db.CoreUser, error)
	FindByEmail(context.Context, string) (db.CoreUser, error)
	Create(context.Context, *db.CreateParams) (db.CoreUser, error)
	Login(context.Context, string, string) (string, error)
}

type API struct {
	api     huma.API
	service Service
}

func NewAPI(api huma.API, service Service) API {
	module := API{api: api, service: service}
	module.register()
	return module
}

func (a API) register() {
	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "get-user-by-id",
			Method:      http.MethodGet,
			Path:        "/users/{id}",
			Summary:     "Retrieve a user by id",
			Errors:      []int{http.StatusBadRequest, http.StatusNotFound},
		},
		a.Get,
	)
	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "get-users",
			Method:      http.MethodGet,
			Path:        "/users",
			Summary:     "Retrieve paginated users",
			Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
		},
		a.GetMany,
	)
	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "delete-user",
			Method:      http.MethodDelete,
			Path:        "/users/{id}",
			Summary:     "Delete a particular user",
			Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
		},
		a.Delete,
	)
	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "patch-user",
			Method:      http.MethodPatch,
			Path:        "/users/{id}",
			Summary:     "Update a particular user",
			Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
		},
		a.Patch,
	)
	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "create-user",
			Method:      http.MethodPost,
			Path:        "/users",
			Summary:     "Create a user",
			Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
		},
		a.Create,
	)

	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "user-login",
			Method:      http.MethodPost,
			Path:        "/users/login",
			Summary:     "User login",
			Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
		},
		a.Login,
	)

	huma.Register(
		a.api,
		huma.Operation{
			OperationID: "endpoint-with-authentication",
			Method:      http.MethodPost,
			Path:        "/users/authenticate",
			Summary:     "User authenticate",
			Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
			Middlewares: huma.Middlewares{jwt.NewAuthMiddleware(a.api)},
		},
		a.Auth,
	)
}
