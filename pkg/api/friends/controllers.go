package friends

import (
	"context"

	"huma.api/internal/dto"
	cSchemas "huma.api/pkg/api/common/schemas"
)

func (a *API) GetFriends(ctx context.Context, input *cSchemas.ListInput) (*cSchemas.PaginatedListOutput, error) {
	input.WithDefaults()
	limit := input.Limit
	offset := input.Offset

	paginatedFriends, err := a.service.GetFriends(ctx, ctx.Value("id").(string), limit, offset)
	if err != nil {
		return nil, err
	}

	response := cSchemas.NewPaginatedListOutput(
		dto.ToJSONUsers(paginatedFriends.Friends),
		limit,
		offset,
		paginatedFriends.Total,
	)

	return response, nil
}
