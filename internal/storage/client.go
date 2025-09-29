package storage

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"huma.api/internal/configs"
)

const (
	opc = "internal.storage.client.config"
	opp = "internal.storage.client.pool"
)

func NewPool(ctx context.Context, cfg configs.DB) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.GetURI())
	if err != nil {
		log.Fatalf("%s: %s", opc, err.Error())
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatalf("%s: %s", opp, err.Error())
		return nil, err
	}
	return pool, nil
}
