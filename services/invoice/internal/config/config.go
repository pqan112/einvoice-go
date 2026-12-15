// Package config loads the invoice service settings from env vars (and an optional .env file).
package config

import (
	"net/url"

	sharedconfig "github.com/pqan/einvoice/libs/config"
	"github.com/pqan/einvoice/libs/httpclient"
	"github.com/pqan/einvoice/libs/mongodb"
)

// Config is the typed view of the environment: the shared Base, the port, Mongo, the outbound HTTP client and the product URL.
type Config struct {
	// Embedded without a field name: Base fields and methods (GinMode, SlogLevel) are promoted to Config.
	sharedconfig.Base
	Port       int `env:"PORT" envDefault:"8081" validate:"min=1,max=65535"`
	Mongo      mongodb.Config
	HTTPClient httpclient.Config
	// ProductURL is parsed by caarlos0/env, so a broken URL fails at startup.
	ProductURL *url.URL `env:"PRODUCT_URL" envDefault:"http://localhost:8082" validate:"required"`
}

// Load reads envFile if it exists, then parses and validates the environment.
func Load(envFile string) (Config, error) {
	return sharedconfig.Load[Config](envFile)
}
