// Package config holds the settings every service shares and the env loading steps.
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

// Base is embedded in each service Config: the service struct lists `sharedconfig.Base` without a field name.
// Go then promotes the fields and methods of Base to the service Config, so cfg.AppName and cfg.GinMode() work
// (cfg.Base.GinMode() is the long form of the same call).
// Tags: `env` = variable name, `envDefault` = value when unset, `validate` = rule checked after parsing.
// `required` only checks that the variable is set; `notEmpty` also rejects APP_NAME="".
type Base struct {
	AppName         string        `env:"APP_NAME,required,notEmpty"`
	LogLevel        string        `env:"LOG_LEVEL"        envDefault:"info" validate:"oneof=debug info warn error"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"  validate:"min=1s"`
}

// Load reads envFile if it exists, then parses and validates the environment into T.
// T is the service Config (it embeds Base). Real env vars win over the file.
// A missing file is fine; missing or invalid values are errors.
func Load[T any](envFile string) (T, error) {
	var zero T

	if err := godotenv.Load(envFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return zero, fmt.Errorf("load .env: %w", err)
	}

	cfg, err := env.ParseAs[T]()
	if err != nil {
		return zero, fmt.Errorf("parse env: %w", err)
	}

	if err := validator.New(validator.WithRequiredStructEnabled()).Struct(cfg); err != nil {
		return zero, fmt.Errorf("validate config: %w", err)
	}
	return cfg, nil
}

// GinMode returns "debug" only when LOG_LEVEL=debug, otherwise "release" (no route table or warnings on start).
func (b Base) GinMode() string {
	if b.LogLevel == "debug" {
		return "debug"
	}
	return "release"
}

// SlogLevel converts LogLevel (already validated) to a slog level.
func (b Base) SlogLevel() slog.Level {
	switch b.LogLevel {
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
