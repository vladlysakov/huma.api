package jwt

import (
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

var (
	missingAuthHeader = huma.Error401Unauthorized("missing or invalid Authorization header")
	invalidToken      = huma.Error401Unauthorized("invalid token")
)

func NewAuthMiddleware(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		auth := ctx.Header("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			ctx.SetStatus(401)
			_ = huma.WriteErr(api, ctx, missingAuthHeader.GetStatus(), missingAuthHeader.Error())
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := Verify(tokenStr)
		if err != nil {
			ctx.SetStatus(401)
			_ = huma.WriteErr(api, ctx, invalidToken.GetStatus(), invalidToken.Error())
			return
		}

		id, err := token.Claims.GetSubject()
		if err != nil {
			ctx.SetStatus(401)
			_ = huma.WriteErr(api, ctx, invalidToken.GetStatus(), invalidToken.Error()+": subject is missing")
		}

		ctx = huma.WithValue(ctx, "id", id)

		next(ctx)
	}
}
