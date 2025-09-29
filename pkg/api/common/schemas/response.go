package schemas

import "huma.api/internal/dto"

type SingleRetrieveOutput struct {
	Body dto.User `json:"body"`
}

func NewSingleRetrieveOutput(user dto.User) *SingleRetrieveOutput {
	return &SingleRetrieveOutput{Body: user}
}

type PageMeta struct {
	Limit   int32 `json:"limit"`
	Offset  int32 `json:"offset"`
	HasNext bool  `json:"hasNext"`
	HasPrev bool  `json:"hasPrev"`
	Total   int32 `json:"total,omitempty"`
}

type listOutput struct {
	Users []dto.User `json:"users"`
	Meta  PageMeta   `json:"meta"`
}
type PaginatedListOutput struct {
	Body listOutput `json:"body"`
}

func NewPaginatedListOutput(
	users []dto.User,
	limit, offset int32,
	total int64,
) *PaginatedListOutput {
	totalCount := int32(total)
	meta := PageMeta{
		Limit:   limit,
		Offset:  offset,
		HasNext: int32(len(users)) > limit,
		HasPrev: offset > 0,
		Total:   totalCount,
	}
	return &PaginatedListOutput{Body: listOutput{Users: users, Meta: meta}}
}
