// Package config loads the invoice service settings from env vars (and an optional .env file).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

// Config is the typed view of the environment.
// Tags: `env` = variable name, `envDefault` = value when unset, `validate` = rule checked after parsing.
// `required` only checks that the variable is set; `notEmpty` also rejects APP_NAME="".
type Config struct {
	AppName         string        `env:"APP_NAME,required,notEmpty"`
	Port            int           `env:"PORT"             envDefault:"8081" validate:"min=1,max=65535"`
	LogLevel        string        `env:"LOG_LEVEL"        envDefault:"info" validate:"oneof=debug info warn error"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"  validate:"min=1s"`
}

// Load reads envFile if it exists, then parses and validates the environment.
// Real env vars win over the file. A missing file is fine; missing or invalid values are errors.
func Load(envFile string) (Config, error) {
	if err := godotenv.Load(envFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("parse env: %w", err)
	}

	if err := validator.New(validator.WithRequiredStructEnabled()).Struct(cfg); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}
	return cfg, nil
}

// SlogLevel converts LogLevel (already validated) to a slog level.
func (c Config) SlogLevel() slog.Level {
	switch c.LogLevel {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
