// Package infra holds the shared infrastructure of the invoice service (database and clients of other services).
//
// It is its own package, not part of internal/app or internal/modules: app imports the
// modules and modules need Infra, so putting it in either would be an import cycle (Go
// refuses to compile it).
package infra

import (
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/pqan/einvoice/libs/productapi"
)

// Infra is built once in main and passed to every module as *Infra.
// It is a pointer so all modules share one value instead of each getting a copy.
type Infra struct {
	DB       *mongo.Database
	Products *productapi.Client
}
