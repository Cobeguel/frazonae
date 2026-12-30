package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/go-errors/errors"
	_ "github.com/joho/godotenv/autoload"

	"github.com/Cobeguel/frazonae/internal/adapters/postgres"
	"github.com/Cobeguel/frazonae/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(errorStack(err))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	slog.Info("Initializing postgres connection")
	db, err := postgres.Open(ctx, cfg.Postgres)
	if err != nil {
		log.Fatal(errorStack(err))
	}
	defer db.Close()
	slog.Info("Initialized postgres connection")
}

func errorStack(err error) string {
	var ge *errors.Error
	if errors.As(err, &ge) {
		return ge.ErrorStack()
	}
	return errors.Wrap(err, 0).ErrorStack()
}
