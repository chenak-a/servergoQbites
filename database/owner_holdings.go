package database

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
)

const MaxHoldings = holdings.MaxHoldings

type holdingsDomain interface {
	Holdings(context.Context) ([]*holdings.Holding, error)
	SetHolding(context.Context, holdings.HoldingInput) ([]*holdings.Holding, error)
	ImportHoldings(context.Context, []*holdings.HoldingInput, *float64) ([]*holdings.Holding, error)
	ImportTrades(context.Context, float64, float64, []*holdings.AssetTradesInput) ([]*holdings.Holding, error)
	RemoveHolding(context.Context, string) ([]*holdings.Holding, error)
}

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
	h, err := s.store.Holdings(ctx)
	return adaptHoldings(h, err)
}

func (s *HoldingsStore) SetHolding(ctx context.Context, input model.HoldingInput) ([]*model.Holding, error) {
	h, err := s.store.SetHolding(ctx, holdingInput(input))
	return adaptHoldings(h, err)
}

func (s *HoldingsStore) ImportHoldings(ctx context.Context, report []*model.HoldingInput, asOf *float64) ([]*model.Holding, error) {
	var inputs []*holdings.HoldingInput
	if report != nil {
		inputs = make([]*holdings.HoldingInput, len(report))
		for i, entry := range report {
			if entry != nil {
				v := holdingInput(*entry)
				inputs[i] = &v
			}
		}
	}
	h, err := s.store.ImportHoldings(ctx, inputs, asOf)
	return adaptHoldings(h, err)
}

func (s *HoldingsStore) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	var inputs []*holdings.AssetTradesInput
	if assets != nil {
		inputs = make([]*holdings.AssetTradesInput, len(assets))
		for i, asset := range assets {
			if asset == nil {
				continue
			}
			inputs[i] = &holdings.AssetTradesInput{Symbol: asset.Symbol}
			if asset.Trades != nil {
				inputs[i].Trades = make([]*holdings.HoldingTradeInput, len(asset.Trades))
				for j, trade := range asset.Trades {
					if trade != nil {
						v := holdings.HoldingTradeInput(*trade)
						inputs[i].Trades[j] = &v
					}
				}
			}
		}
	}
	h, err := s.store.ImportTrades(ctx, from, until, inputs)
	return adaptHoldings(h, err)
}

func (s *HoldingsStore) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	h, err := s.store.RemoveHolding(ctx, symbol)
	return adaptHoldings(h, err)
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
