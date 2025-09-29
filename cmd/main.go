package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
	"huma.api/internal/cli/application"
	"huma.api/internal/cli/migrations"
)

const op = "cmd.main"

func main() {
	cmd := &cli.Command{
		Name:  "Application",
		Usage: "Start application",
		Commands: []*cli.Command{
			migrations.New().Cli(),
			application.New().Cli(),
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("%s: %v", op, err)
	}
}
