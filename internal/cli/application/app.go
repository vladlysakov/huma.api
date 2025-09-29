package application

import (
	"context"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/urfave/cli/v3"
	"huma.api/internal/auth"
	"huma.api/internal/configs"
	friendServices "huma.api/internal/services/friends"
	userServices "huma.api/internal/services/users"
	"huma.api/internal/storage"
	"huma.api/pkg/api/friends"
	"huma.api/pkg/api/users"
)

const op = "internal.cli.application"

type Application struct {
	api             huma.API
	router          *chi.Mux
	config          *configs.Env
	db              *pgxpool.Pool
	handlerRegistry []interface{}
}

func New() *Application { return &Application{config: configs.Config} }

func (a *Application) Config() *configs.Env { return a.config }

func (a *Application) SetConfig(config *configs.Env) {
	a.config = config
}

func (a *Application) AppConfig() configs.Application {
	return a.Config().Application
}

func (a *Application) DBConfig() configs.DB { return a.Config().Database }

func (a *Application) ServerAddress() string { return a.AppConfig().ServerAddress }

func (a *Application) Cli() *cli.Command {
	return &cli.Command{
		Name:    "server",
		Usage:   "Start the API server",
		Aliases: []string{"s", "serv"},
		Action:  a.Serve,
	}
}

func (a *Application) Serve(ctx context.Context, _ *cli.Command) error {
	a.setUp(ctx)

	// validate = validator.New()

	if err := a.serve(); err != nil {
		log.Fatalf("%s: an error occured during starting the server: %s", op, err)
	}
	return nil
}

func (a *Application) serve() error {
	return http.ListenAndServe(a.ServerAddress(), a.router)
}

func (a *Application) setUp(ctx context.Context) {
	a.setUpApi()
	a.mustSetUpDB(ctx)
	a.registerHandlers()
}

func (a *Application) setUpApi() {
	config := huma.DefaultConfig(a.AppConfig().Name, a.AppConfig().Version)
	config.Components.SecuritySchemes = auth.Schemas
	a.router = chi.NewMux()
	a.api = humachi.New(a.router, config)
}

func (a *Application) mustSetUpDB(ctx context.Context) {
	var err error
	a.db, err = storage.NewPool(ctx, a.DBConfig())
	if err != nil {
		log.Fatalf("%s: an error occured while connecting to the database: %s", op, err)
	}
}

func (a *Application) registerHandlers() {
	userService := userServices.New(a.db)
	a.handlerRegistry = []any{
		users.NewAPI(a.api, userService),
		friends.NewAPI(a.api, friendServices.New(a.db, userService)),
	}
}
