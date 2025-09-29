package friends

import "huma.api/internal/storage/db"

type PaginatedFriends struct {
	Friends []db.CoreUser
	Total   int64
}

func NewPaginatedFriends(friends []db.CoreUser, total int64) PaginatedFriends {
	return PaginatedFriends{
		Friends: friends,
		Total:   total,
	}
}
