// Package config loads the authorizer settings from env vars (and an optional .env file).
package config

import (
	"net/url"

	sharedconfig "github.com/pqan/einvoice/libs/config"
	"github.com/pqan/einvoice/libs/httpclient"
)

// Config is the typed view of the environment: the shared Base, the port, the outbound HTTP client and Keycloak.
type Config struct {
	// Embedded without a field name: Base fields and methods (GinMode, SlogLevel) are promoted to Config.
	sharedconfig.Base
	Port       int `env:"PORT" envDefault:"8084" validate:"min=1,max=65535"`
	HTTPClient httpclient.Config
	// KeycloakURL is parsed by caarlos0/env, so a broken URL fails at startup.
	KeycloakURL      *url.URL `env:"KEYCLOAK_URL" envDefault:"http://localhost:8180" validate:"required"`
	KeycloakRealm    string   `env:"KEYCLOAK_REALM" envDefault:"einvoice" validate:"required"`
	KeycloakClientID string   `env:"KEYCLOAK_CLIENT_ID" envDefault:"authorizer" validate:"required"`
	// KeycloakClientSecret has no default and is never logged.
	KeycloakClientSecret string `env:"KEYCLOAK_CLIENT_SECRET,required,notEmpty"`
}

// Load reads envFile if it exists, then parses and validates the environment.
func Load(envFile string) (Config, error) {
	return sharedconfig.Load[Config](envFile)
}
