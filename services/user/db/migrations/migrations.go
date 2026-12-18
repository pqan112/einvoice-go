// Package migrations embeds the goose SQL files into the binary.
package migrations

import "embed"

// FS holds every *.sql file in this folder; main passes it to postgres.Migrate.
//
//go:embed *.sql
var FS embed.FS
