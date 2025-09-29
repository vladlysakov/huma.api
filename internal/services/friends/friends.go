package friends

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"huma.api/internal/storage/db"
)

type UserService interface {
	Get(ctx context.Context, id string) (db.CoreUser, error)
}

type Service struct {
	pool        *pgxpool.Pool
	queries     *db.Queries
	userService UserService
}

func New(pool *pgxpool.Pool, service UserService) Service {
	return Service{pool: pool, queries: db.New(pool), userService: service}
}

func (s Service) GetFriends(ctx context.Context, requesterID string, limit, offset int32) (PaginatedFriends, error) {
	user, err := s.userService.Get(ctx, requesterID)
	if err != nil {
		return PaginatedFriends{}, err
	}

	params := db.ListFriendsParams{
		RequesterID: user.ID,
		Limit:       limit,
		Offset:      offset,
	}

	friends, err := s.queries.ListFriends(ctx, params)

	if err != nil {
		return PaginatedFriends{}, err
	}

	count, err := s.queries.CountFriends(ctx, user.ID)
	if err != nil {
		return PaginatedFriends{}, err
	}

	return NewPaginatedFriends(friends, count), nil
}
