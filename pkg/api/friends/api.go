package friends

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"huma.api/internal/auth/jwt"
	"huma.api/internal/services/friends"
)

type Service interface {
	GetFriends(context.Context, string, int32, int32) (friends.PaginatedFriends, error)
}

type API struct {
	api      huma.API
	apiGroup *huma.Group
	service  Service
}

func NewAPI(api huma.API, service Service) API {
	module := &API{api: api, service: service}
	module.WithAuth()
	module.register()
	return *module
}

func (a *API) WithAuth() {
	group := huma.NewGroup(a.api, "/friends")
	group.UseMiddleware(jwt.NewAuthMiddleware(a.api))
	a.apiGroup = group
}

func (a *API) register() {
	huma.Register(
		a.apiGroup,
		huma.Operation{
			OperationID: "get-friends",
			Method:      http.MethodGet,
			Path:        "/friends",
			Summary:     "Retrieve friends",
			Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
		},
		a.GetFriends,
	)
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "get-users",
	//		Method:      http.MethodGet,
	//		Path:        "/users",
	//		Summary:     "Retrieve paginated users",
	//		Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
	//	},
	//	a.GetMany,
	//)
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "delete-user",
	//		Method:      http.MethodDelete,
	//		Path:        "/users/{id}",
	//		Summary:     "Delete a particular user",
	//		Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
	//	},
	//	a.Delete,
	//)
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "patch-user",
	//		Method:      http.MethodPatch,
	//		Path:        "/users/{id}",
	//		Summary:     "Update a particular user",
	//		Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
	//	},
	//	a.Patch,
	//)
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "create-user",
	//		Method:      http.MethodPost,
	//		Path:        "/users",
	//		Summary:     "Create a user",
	//		Errors:      []int{http.StatusBadRequest, http.StatusInternalServerError},
	//	},
	//	a.Create,
	//)
	//
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "user-login",
	//		Method:      http.MethodPost,
	//		Path:        "/users/login",
	//		Summary:     "User login",
	//		Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
	//	},
	//	a.Login,
	//)
	//
	//huma.Register(
	//	a.api,
	//	huma.Operation{
	//		OperationID: "endpoint-with-authentication",
	//		Method:      http.MethodPost,
	//		Path:        "/users/authenticate",
	//		Summary:     "User authenticate",
	//		Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
	//		Middlewares: huma.Middlewares{jwt.NewAuthMiddleware(a.api)},
	//	},
	//	a.Auth,
	//)
}
