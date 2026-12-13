// Package infra holds the shared infrastructure of the invoice service (logger, database).
//
// It is its own package, not part of internal/app: app imports the modules, so a module
// importing app for the Infra type would be an import cycle (Go refuses to compile it).
package infra

import (
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Infra is built once in main and passed to every module as *Infra.
// It is a pointer so all modules share one value instead of each getting a copy.
type Infra struct {
	Logger *slog.Logger
	DB     *mongo.Database
}
