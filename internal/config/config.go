package config

import "github.com/Cobeguel/frazonae/internal/config/env"

type Postgres struct {
	Host     env.EnvVar
	Port     env.EnvVar
	User     env.EnvVar
	Password env.EnvVar
	DB       env.EnvVar
}

type Config struct {
	Postgres Postgres
}

func Load() (Config, error) {
	var cfg Config
	var err error

	if cfg.Postgres.Host, err = env.ReadEnvVar("POSTGRES_HOST"); err != nil {
		return Config{}, err
	}
	if cfg.Postgres.Port, err = env.ReadEnvVar("POSTGRES_PORT"); err != nil {
		return Config{}, err
	}
	if cfg.Postgres.User, err = env.ReadEnvVar("POSTGRES_USER"); err != nil {
		return Config{}, err
	}
	if cfg.Postgres.Password, err = env.ReadEnvVar("POSTGRES_PASSWORD"); err != nil {
		return Config{}, err
	}
	if cfg.Postgres.DB, err = env.ReadEnvVar("POSTGRES_DB"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
