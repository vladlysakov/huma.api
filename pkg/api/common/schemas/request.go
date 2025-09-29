package schemas

import (
	"huma.api/internal/auth/request/schemas"
)

type ListInput struct {
	Limit  int32 `query:"limit"  minimum:"0" maximum:"100"`
	Offset int32 `query:"offset" minimum:"0" maximum:"100"`
	schemas.AuthenticationInput
}

func (l *ListInput) WithDefaults() {
	if l.Limit == 0 {
		l.Limit = 10
	}
}
