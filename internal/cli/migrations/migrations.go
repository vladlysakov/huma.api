package migrations

import (
	"context"
	"errors"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/urfave/cli/v3"
	"huma.api/internal/configs"
)

const (
	op = "internal.cli.migrations.migrations"
)

type Migrations struct {
	config *configs.Env
}

func New() *Migrations {
	return &Migrations{config: configs.Config}
}

func (m *Migrations) Config() *configs.Env {
	return m.config
}

func (m *Migrations) SetConfig(config *configs.Env) {
	m.config = config
}

func (m *Migrations) DbConfig() configs.DB { return m.Config().Database }

func (m *Migrations) migrationsURL() string {
	return m.DbConfig().GetMigrationsURL()
}

func (m *Migrations) dbURI() string {
	return m.DbConfig().GetURI()
}

func (m *Migrations) Cli() *cli.Command {
	return &cli.Command{
		Name:    "migrations",
		Usage:   "Run migrations",
		Aliases: []string{"m", "migrate"},
		Action:  m.Migrate,
	}
}

func (m *Migrations) Migrate(context.Context, *cli.Command) error {
	migrations, err := migrate.New(m.migrationsURL(), m.dbURI())
	if err != nil {
		log.Fatalf("%s: Failed to crate migration: %v", op, err)
	}

	if err := migrations.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("%s: Failed to apply migrations: %v", op, err)
	}

	srcErr, dbErr := migrations.Close()
	if srcErr != nil {
		log.Fatalf("%s: Failed to close migration's source: %v", op, srcErr)
	}
	if dbErr != nil {
		log.Fatalf("%s: Failed to close database: %v", op, dbErr)
	}

	log.Println("Migrations applied successfully!")

	return nil
}
