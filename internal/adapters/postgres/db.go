package postgres

import (
	"context"
	"database/sql"
	"net"
	"net/url"

	"github.com/go-errors/errors"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Cobeguel/frazonae/internal/config"
)

func dsn(cfg config.Postgres) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User.Value(), cfg.Password.Value()),
		Host:   net.JoinHostPort(cfg.Host.Value(), cfg.Port.Value()),
		Path:   cfg.DB.Value(),
	}
	return u.String()
}

func Open(ctx context.Context, cfg config.Postgres) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn(cfg))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, errors.Wrap(err, 0)
	}
	return db, nil
}
