// Package config loads the product service settings from env vars (and an optional .env file).
package config

import (
	sharedconfig "github.com/pqan/einvoice/libs/config"
	"github.com/pqan/einvoice/libs/postgres"
)

// Config is the typed view of the environment: the shared Base, the port and Postgres.
type Config struct {
	// Embedded without a field name: Base fields and methods (GinMode, SlogLevel) are promoted to Config.
	sharedconfig.Base
	Port     int `env:"PORT" envDefault:"8082" validate:"min=1,max=65535"`
	Postgres postgres.Config
}

// Load reads envFile if it exists, then parses and validates the environment.
func Load(envFile string) (Config, error) {
	return sharedconfig.Load[Config](envFile)
}
