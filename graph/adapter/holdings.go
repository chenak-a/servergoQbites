// Package adapter translates between GraphQL inputs and domain capabilities.
package adapter

import (
	"context"
	"slices"

	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
)

// HoldingsDomain is the owner capability needed by the GraphQL adapter.
type HoldingsDomain interface {
	Holdings(context.Context) ([]*holdings.Holding, error)
	SetHolding(context.Context, holdings.HoldingInput) ([]*holdings.Holding, error)
	ImportHoldings(context.Context, []*holdings.HoldingInput, *float64) ([]*holdings.Holding, error)
	ImportTrades(context.Context, float64, float64, []*holdings.AssetTradesInput) ([]*holdings.Holding, error)
	RemoveHolding(context.Context, string) ([]*holdings.Holding, error)
}

// Holdings adapts a domain capability to the GraphQL holdings contract.
type Holdings struct {
	domain HoldingsDomain
}

func NewHoldings(domain HoldingsDomain) *Holdings {
	return &Holdings{domain: domain}
}

func (s *Holdings) Holdings(ctx context.Context) ([]*model.Holding, error) {
	return ownerResult(s.domain.Holdings(ctx))
}

func (s *Holdings) SetHolding(ctx context.Context, input model.HoldingInput) ([]*model.Holding, error) {
	return ownerResult(s.domain.SetHolding(ctx, holdingInput(input)))
}

func (s *Holdings) ImportHoldings(ctx context.Context, report []*model.HoldingInput, asOf *float64) ([]*model.Holding, error) {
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
	return ownerResult(s.domain.ImportHoldings(ctx, inputs, asOf))
}

func (s *Holdings) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	var inputs []*holdings.AssetTradesInput
	if assets != nil {
		inputs = make([]*holdings.AssetTradesInput, len(assets))
		for i, asset := range assets {
			if asset != nil {
				// The domain may append to the trades slice while merging history.
				inputs[i] = &holdings.AssetTradesInput{Symbol: asset.Symbol, Trades: slices.Clone(asset.Trades)}
			}
		}
	}
	return ownerResult(s.domain.ImportTrades(ctx, from, until, inputs))
}

func (s *Holdings) RemoveHolding(ctx context.Context, symbol string) ([]*model.Holding, error) {
	return ownerResult(s.domain.RemoveHolding(ctx, symbol))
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
