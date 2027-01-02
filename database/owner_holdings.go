package database

import (
	"context"
	"slices"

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
	return ownerResult(s.store.Holdings(ctx))
}

func (s *HoldingsStore) SetHolding(ctx context.Context, input model.HoldingInput) ([]*model.Holding, error) {
	return ownerResult(s.store.SetHolding(ctx, holdingInput(input)))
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
	return ownerResult(s.store.ImportHoldings(ctx, inputs, asOf))
}

func (s *HoldingsStore) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	var inputs []*holdings.AssetTradesInput
	if assets != nil {
		inputs = make([]*holdings.AssetTradesInput, len(assets))
		for i, asset := range assets {
			if asset != nil {
				// Merging older trades may append into the slice's spare capacity.
				inputs[i] = &holdings.AssetTradesInput{Symbol: asset.Symbol, Trades: slices.Clone(asset.Trades)}
			}
		}
	}
	return ownerResult(s.store.ImportTrades(ctx, from, until, inputs))
}

func (s *HoldingsStore) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	return ownerResult(s.store.RemoveHolding(ctx, symbol))
}

func holdingInput(h model.HoldingInput) holdings.HoldingInput {
	return holdings.HoldingInput{Symbol: h.Symbol, Units: h.Units, Price: h.Price,
		Currency: h.Currency, PaidCad: h.PaidCad, BoughtOn: h.BoughtOn}
}

func ownerResult(h []*holdings.Holding, err error) ([]*model.Holding, error) {
	if err != nil {
		return nil, err
	}
	return h, nil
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
