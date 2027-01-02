package database

import (
	"context"

	"github.com/chenak/hackernews/graph/adapter"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
)

const MaxHoldings = holdings.MaxHoldings

type holdingsDomain = adapter.HoldingsDomain

// HoldingsStore adapts owner holdings to the historical GraphQL-shaped API.
type HoldingsStore struct {
	store holdingsDomain
}

// HoldingsDomain returns the independent owner-database capability.
func (s *Store) HoldingsDomain() *holdings.Store {
	return holdings.NewStore(s.desk)
}

// OwnerHoldings returns the GraphQL-compatible owner capability.
func (s *Store) OwnerHoldings() *HoldingsStore {
	return &HoldingsStore{store: s.HoldingsDomain()}
}

func (s *HoldingsStore) Holdings(ctx context.Context) ([]*model.Holding, error) {
	return adapter.NewHoldings(s.store).Holdings(ctx)
}

func (s *HoldingsStore) SetHolding(ctx context.Context, input model.HoldingInput) ([]*model.Holding, error) {
	return adapter.NewHoldings(s.store).SetHolding(ctx, input)
}

func (s *HoldingsStore) ImportHoldings(ctx context.Context, report []*model.HoldingInput, asOf *float64) ([]*model.Holding, error) {
	return adapter.NewHoldings(s.store).ImportHoldings(ctx, report, asOf)
}

func (s *HoldingsStore) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	return adapter.NewHoldings(s.store).ImportTrades(ctx, from, until, assets)
}

func (s *HoldingsStore) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	return adapter.NewHoldings(s.store).RemoveHolding(ctx, symbol)
}

func (s *Store) Holdings(ctx context.Context) ([]*model.Holding, error) {
	return s.OwnerHoldings().Holdings(ctx)
}
func (s *Store) SetHolding(ctx context.Context, input model.HoldingInput) ([]*model.Holding, error) {
	return s.OwnerHoldings().SetHolding(ctx, input)
}
func (s *Store) ImportHoldings(ctx context.Context, report []*model.HoldingInput, asOf *float64) ([]*model.Holding, error) {
	return s.OwnerHoldings().ImportHoldings(ctx, report, asOf)
}
func (s *Store) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	return s.OwnerHoldings().ImportTrades(ctx, from, until, assets)
}
func (s *Store) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	return s.OwnerHoldings().RemoveHolding(ctx, symbol)
}
