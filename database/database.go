package database

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	databaseName   = "cryptoDatabase"
	connectTimeout = 10 * time.Second
)

// Store holds the shared connection and selects the market and owner databases.
// It is safe for concurrent use.
type Store struct {
	market, desk *mongo.Database
}

// Connect opens the shared client and verifies the server is reachable. desk
// names the database of the owner's collections; when empty it uses market.
func Connect(ctx context.Context, uri, desk string) (*Store, func(context.Context) error, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, nil, fmt.Errorf("connect mongo: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, nil, fmt.Errorf("ping mongo: %w", err)
	}
	return &Store{market: client.Database(databaseName), desk: client.Database(cmp.Or(desk, databaseName))}, client.Disconnect, nil
}

func (s *Store) marketCollection(name string) *mongo.Collection {
	return s.market.Collection(name)
}

func (s *Store) deskCollection(name string) *mongo.Collection {
	return s.desk.Collection(name)
}

// Ping reports whether the database is currently reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.market.Client().Ping(ctx, nil)
}
