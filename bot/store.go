// Package bot owns precomputed strategy and backtest results.
package bot

import (
	"context"
	"errors"

	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const stanceUnknown = "UNKNOWN"

var botDocKey = bson.M{"_key": "bot"}

// Registry supplies the asset's precomputed-bot collection routing.
type Registry interface {
	Asset(context.Context, string) (symbolregistry.Asset, error)
}

type Store struct {
	market  *mongo.Database
	symbols Registry
}

// NewStore uses the Mongo-backed asset registry.
func NewStore(marketDB *mongo.Database) *Store {
	return NewStoreWithRegistry(marketDB, symbolregistry.NewStore(marketDB, nil))
}

// NewStoreWithRegistry supplies asset routing independently of registry storage.
func NewStoreWithRegistry(marketDB *mongo.Database, registry Registry) *Store {
	return &Store{market: marketDB, symbols: registry}
}

// Bot reads one asset's precomputed backtest. Unknown assets return the raw
// registry lookup error; compatibility adapters retain the legacy API error.
func (s *Store) Bot(ctx context.Context, name string) (*Bot, error) {
	asset, err := s.symbols.Asset(ctx, name)
	if err != nil {
		return nil, err
	}
	if asset.TimeFrame.BotColl == "" {
		return &Bot{Stance: stanceUnknown}, nil
	}
	var doc botDoc
	err = s.market.Collection(asset.TimeFrame.BotColl).FindOne(ctx, botDocKey).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &Bot{Stance: stanceUnknown}, nil
	}
	if err != nil {
		return nil, err
	}
	return doc.toModel(), nil
}
