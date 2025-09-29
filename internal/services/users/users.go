package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"huma.api/internal/auth/jwt"
	"huma.api/internal/auth/utils/password"
	"huma.api/internal/auth/utils/uuid"
	"huma.api/internal/storage"
	"huma.api/internal/storage/db"
	"huma.api/internal/utils"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(pool *pgxpool.Pool) Service {
	return Service{pool: pool, queries: db.New(pool)}
}

func (s Service) Get(ctx context.Context, id string) (db.CoreUser, error) {
	uuid, err := utils.StringToPgUUID(id)
	if err != nil {
		return db.CoreUser{}, err
	}

	user, err := s.queries.Get(ctx, uuid)
	if errors.Is(err, storage.NotFoundErr) {
		return db.CoreUser{}, huma.Error404NotFound("not found")
	}

	return user, err
}

func (s Service) GetMany(ctx context.Context, limit, offset int32) ([]db.CoreUser, error) {
	users, err := s.queries.List(ctx, db.ListParams{Limit: limit, Offset: offset})
	if err != nil {
		return users, huma.Error500InternalServerError("Failed to load users")
	}
	return users, nil
}

func (s Service) Count(ctx context.Context) (int64, error) {
	count, err := s.queries.Count(ctx)
	if err != nil {
		return 0, huma.Error500InternalServerError("Failed to count users")
	}
	return count, nil
}

func (s Service) Create(ctx context.Context, user *db.CreateParams) (db.CoreUser, error) {
	_, err := s.FindByEmail(ctx, user.Email)

	if err == nil {
		return db.CoreUser{}, huma.Error400BadRequest("User already exists")
	}

	passw, err := password.GeneratePasswordHash(user.Password)
	if err != nil {
		return db.CoreUser{}, fmt.Errorf("failed to generate password: %w", err)
	}

	user.Password = passw
	user.ID = uuid.GenerateUUID()

	return s.queries.Create(ctx, *user)
}

func (s Service) FindByEmail(ctx context.Context, email string) (db.CoreUser, error) {
	user, err := s.queries.GetByEmail(ctx, email)
	if errors.Is(err, storage.NotFoundErr) {
		return db.CoreUser{}, huma.Error404NotFound("not found")
	}
	return user, err
}

func (s Service) Patch(ctx context.Context, id string, data db.UpdateParams) (db.CoreUser, error) {
	user, err := s.Get(ctx, id)
	if err != nil {
		return db.CoreUser{}, err
	}
	data.ID = user.ID
	return s.queries.Update(ctx, data)
}

func (s Service) Delete(ctx context.Context, id string) error {
	user, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	err = s.queries.Delete(ctx, user.ID)
	if err != nil {
		return huma.Error500InternalServerError("Failed to delete user")
	}
	return nil
}

func (s Service) Login(ctx context.Context, email, pass string) (token string, err error) {
	user, err := s.FindByEmail(ctx, email)
	if err != nil {
		return token, err
	}

	err = password.CompareHashAndPassword(user.Password, pass)
	if err != nil {
		return token, huma.Error401Unauthorized("Authentication failed")
	}

	token, err = jwt.Create(user)
	if err != nil {
		return token, huma.Error500InternalServerError("Failed to create a token")
	}
	return token, nil
}
