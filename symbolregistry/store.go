// Package symbolregistry reads the market asset registry.
package symbolregistry

import (
	"context"
	"sort"

	"github.com/chenak/hackernews/internal/assetclass"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Store reads the market registry and requests held IDs from the owner.
type Store struct {
	market *mongo.Database
	held   func(context.Context) ([]any, bool, error)
}

// NewStore preserves raw held IDs, including non-string IDs, for legacy callers.
// The held callback may be nil when only Asset is used.
func NewStore(market *mongo.Database, held func(context.Context) ([]any, error)) *Store {
	return &Store{market: market, held: func(ctx context.Context) ([]any, bool, error) {
		ids, err := held(ctx)
		return ids, len(ids) > 0, err
	}}
}

// NewStoreWithHeldSymbolState accepts typed names and whether any IDs exist.
func NewStoreWithHeldSymbolState(market *mongo.Database, held func(context.Context) ([]string, bool, error)) *Store {
	return &Store{market: market, held: func(ctx context.Context) ([]any, bool, error) {
		names, present, err := held(ctx)
		if err != nil {
			return nil, false, err
		}
		ids := make([]any, len(names))
		for i, name := range names {
			ids[i] = name
		}
		return ids, present, nil
	}}
}

// ListSymbols returns sorted crypto and stock names, with non-nil lists.
// No held IDs means the entire registry; present IDs filter the registry.
func (s *Store) ListSymbols(ctx context.Context) (crypto []string, stocks []string, err error) {
	held, hasHoldings, err := s.held(ctx)
	if err != nil {
		return nil, nil, err
	}
	shown := bson.M{}
	if hasHoldings {
		shown["name"] = bson.M{"$in": held}
	}
	names, err := s.market.Collection("datastore").Distinct(ctx, "name", shown)
	if err != nil {
		return nil, nil, err
	}
	crypto, stocks = []string{}, []string{}
	for _, n := range names {
		name, ok := n.(string)
		if !ok || name == "" {
			continue
		}
		if assetclass.IsCrypto(name) {
			crypto = append(crypto, name)
		} else {
			stocks = append(stocks, name)
		}
	}
	sort.Strings(crypto)
	sort.Strings(stocks)
	return crypto, stocks, nil
}
