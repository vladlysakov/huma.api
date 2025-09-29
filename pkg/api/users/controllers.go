package users

import (
	"context"

	"huma.api/internal/dto"
	cSchemas "huma.api/pkg/api/common/schemas"
	"huma.api/pkg/api/users/schemas"
)

func (a API) Get(
	ctx context.Context,
	input *schemas.SingleRetrieveInput,
) (*cSchemas.SingleRetrieveOutput, error) {
	user, err := a.service.Get(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return cSchemas.NewSingleRetrieveOutput(dto.NewJSONUser(user)), nil
}

func (a API) GetMany(
	ctx context.Context,
	input *cSchemas.ListInput,
) (*cSchemas.PaginatedListOutput, error) {
	input.WithDefaults()
	limit := input.Limit
	offset := input.Offset

	users, err := a.service.GetMany(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	total, err := a.service.Count(ctx)
	if err != nil {
		return nil, err
	}

	return cSchemas.NewPaginatedListOutput(dto.ToJSONUsers(users), limit, offset, total), nil
}

func (a API) Delete(ctx context.Context, input *schemas.SingleRetrieveInput) (*struct{}, error) {
	return nil, a.service.Delete(ctx, input.ID)
}

func (a API) Patch(ctx context.Context, input *schemas.PatchUser) (*cSchemas.SingleRetrieveOutput, error) {
	user, err := a.service.Patch(ctx, input.ID, input.AsDBParams())

	if err != nil {
		return nil, err
	}

	return cSchemas.NewSingleRetrieveOutput(dto.NewJSONUser(user)), nil
}

func (a API) Create(ctx context.Context, input *schemas.CreateInput) (*cSchemas.SingleRetrieveOutput, error) {
	user, err := a.service.Create(ctx, input.AsDBParams("user"))
	if err != nil {
		return nil, err
	}
	return cSchemas.NewSingleRetrieveOutput(dto.NewJSONUser(user)), nil
}

func (a API) Login(ctx context.Context, input *schemas.LoginInput) (*schemas.LoginOutput, error) {
	token, err := a.service.Login(ctx, input.Body.Email, input.Body.Password)
	if err != nil {
		return nil, err
	}
	return schemas.NewLoginOutput(token), nil
}

func (a API) Auth(ctx context.Context, _ *schemas.AuthInput) (*cSchemas.SingleRetrieveOutput, error) {
	id := ctx.Value("id").(string)
	input := &schemas.SingleRetrieveInput{ID: id}

	return a.Get(ctx, input)
}
