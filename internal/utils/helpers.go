package utils

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

func StringToPgUUID(s string) (pgtype.UUID, error) {
	var _uuid pgtype.UUID
	err := _uuid.Scan(s)
	if err != nil {
		return pgtype.UUID{}, huma.Error400BadRequest("invalid id")
	}
	return _uuid, nil
}
