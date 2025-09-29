package auth

import "github.com/danielgtaylor/huma/v2"

var Schemas = map[string]*huma.SecurityScheme{
	"bearer": {
		Type:         "http",
		Scheme:       "bearer",
		In:           "header",
		BearerFormat: "JWT",
	},
}
