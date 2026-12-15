// Package config loads the bff settings from env vars (and an optional .env file).
package config

import (
	"net/url"

	sharedconfig "github.com/pqan/einvoice/libs/config"
	"github.com/pqan/einvoice/libs/httpclient"
)

// Config is the typed view of the environment: the shared Base, the outbound HTTP client settings and bff fields.
// InvoiceURL is parsed by caarlos0/env, so a broken URL fails at startup.
type Config struct {
	// Embedded without a field name: Base fields and methods (GinMode, SlogLevel) are promoted to Config.
	sharedconfig.Base
	HTTPClient httpclient.Config
	// DocsEnabled serves /api/docs (Swagger UI) and the specs; invoice has no docs of its own.
	DocsEnabled bool     `env:"DOCS_ENABLED" envDefault:"true"`
	Port        int      `env:"PORT"        envDefault:"8080"                  validate:"min=1,max=65535"`
	InvoiceURL  *url.URL `env:"INVOICE_URL" envDefault:"http://localhost:8081" validate:"required"`
	ProductURL  *url.URL `env:"PRODUCT_URL" envDefault:"http://localhost:8082" validate:"required"`
}

// Load reads envFile if it exists, then parses and validates the environment.
func Load(envFile string) (Config, error) {
	return sharedconfig.Load[Config](envFile)
}
