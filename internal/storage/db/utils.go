package db

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func GeneratePgTypeTimeStampTz() pgtype.Timestamptz {
	var stamp pgtype.Timestamptz
	_ = stamp.Scan(time.Now())
	return stamp
}
