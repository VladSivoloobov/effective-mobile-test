// Package config for app configuration
package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	AppPort    string `env:"APP_PORT" env-default:"5432"`
	PgPassword string `env:"POSTGRES_PASSWORD"`
	PgUser     string `env:"POSTGRES_USER"`
	PgDatabase string `env:"POSTGRES_DB"`
	PgHost     string `env:"POSTGRES_HOST"`
	PgPort     string `env:"POSTGRES_PORT"`
}

func MustCreate() *Config {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		panic(err.Error())
	}

	return &cfg
}
