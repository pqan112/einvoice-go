// Package mongodb opens the one MongoDB client a service shares.
package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Config is embedded in a service Config as a named field; env and validator walk into it.
type Config struct {
	// URI holds the password: never log it.
	URI      string `env:"MONGO_URI,required,notEmpty"`
	Database string `env:"MONGO_DB_NAME,required,notEmpty"`
	// Timeout limits server selection, connecting, each operation and the startup ping.
	Timeout time.Duration `env:"MONGO_TIMEOUT" envDefault:"5s" validate:"min=100ms"`
}

// Connect returns a client whose server answered a ping.
// mongo.Connect alone never dials, so the ping is what proves the server is reachable.
func Connect(ctx context.Context, cfg Config) (*mongo.Client, error) {
	opts := options.Client()
	opts.ApplyURI(cfg.URI)
	opts.SetServerSelectionTimeout(cfg.Timeout)
	opts.SetConnectTimeout(cfg.Timeout)
	opts.SetTimeout(cfg.Timeout)

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("mongodb connect: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	err = client.Ping(pingCtx, readpref.Primary())
	if err != nil {
		// Release the client's background goroutines before giving up.
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongodb ping: %w", err)
	}
	return client, nil
}
