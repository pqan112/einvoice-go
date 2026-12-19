// Package config loads the user service settings from env vars (and an optional .env file).
package config

import (
	"net/url"

	sharedconfig "github.com/pqan/einvoice/libs/config"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/postgres"
)

// Config is the typed view of the environment: the shared Base, the port, Postgres, the outbound HTTP client and the authorizer URL.
type Config struct {
	// Embedded without a field name: Base fields and methods (GinMode, SlogLevel) are promoted to Config.
	sharedconfig.Base
	Port       int `env:"PORT" envDefault:"8083" validate:"min=1,max=65535"`
	Postgres   postgres.Config
	HTTPClient httpclient.Config
	// AuthorizerURL is parsed by caarlos0/env, so a broken URL fails at startup.
	AuthorizerURL *url.URL `env:"AUTHORIZER_URL" envDefault:"http://localhost:8084" validate:"required"`
}

// Load reads envFile if it exists, then parses and validates the environment.
func Load(envFile string) (Config, error) {
	return sharedconfig.Load[Config](envFile)
}
