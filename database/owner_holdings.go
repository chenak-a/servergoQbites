package database

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// HoldingsStore owns the persistence operations for the owner's portfolio.
// It has access only to the configured owner database, not market data.
type HoldingsStore struct {
	desk *mongo.Database
}

func (s *HoldingsStore) heldSymbols(ctx context.Context) ([]any, error) {
	return s.desk.Collection(holdingsColl).Distinct(ctx, "_id", bson.M{})
}

// OwnerHoldings returns the owner-data capability backed by this store's
// configured owner database.
func (s *Store) OwnerHoldings() *HoldingsStore {
	return &HoldingsStore{desk: s.desk}
}

// Holdings returns what the owner holds, sorted by symbol, with the paper bot's view of each.
func (s *Store) Holdings(ctx context.Context) ([]*model.Holding, error) {
	return s.OwnerHoldings().Holdings(ctx)
}

// SetHolding records what the owner holds of one asset and returns every holding.
func (s *Store) SetHolding(ctx context.Context, holding model.HoldingInput) ([]*model.Holding, error) {
	return s.OwnerHoldings().SetHolding(ctx, holding)
}

// ImportHoldings records a broker report and returns every holding.
func (s *Store) ImportHoldings(ctx context.Context, report []*model.HoldingInput, asOf *float64) ([]*model.Holding, error) {
	return s.OwnerHoldings().ImportHoldings(ctx, report, asOf)
}

// ImportTrades records a broker trade list and returns every holding.
func (s *Store) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	return s.OwnerHoldings().ImportTrades(ctx, from, until, assets)
}

// RemoveHolding forgets a holding and returns the others.
func (s *Store) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	return s.OwnerHoldings().RemoveHolding(ctx, symbol)
}
