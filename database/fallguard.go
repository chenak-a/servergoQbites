package database

import (
	"context"

	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/market"
)

const MaxGuardPoints = fallguard.MaxGuardPoints

// GuardStore preserves the historical name for the Fall Guard capability.
type GuardStore = fallguard.Store

type guardSymbols struct{ market *market.Store }

func (s guardSymbols) ValidateSymbol(ctx context.Context, name string) error {
	_, err := s.market.CryptoMeta(ctx, name)
	return err
}

func (s guardSymbols) ListSymbols(ctx context.Context) ([]string, []string, error) {
	return s.market.ListSymbols(ctx)
}

// FallGuardDomain returns the independent Fall Guard read capability.
func (s *Store) FallGuardDomain() *fallguard.Store {
	return fallguard.NewStore(s.market, s.desk, guardSymbols{market: s.MarketDomain()})
}

// GuardData returns the GraphQL-compatible Fall Guard capability.
func (s *Store) GuardData() *GuardStore { return s.FallGuardDomain() }

// Original Store methods remain available to existing callers.
func (s *Store) FallGuard(ctx context.Context, name string) (*model.GuardPanel, error) {
	return s.GuardData().FallGuard(ctx, name)
}
func (s *Store) GuardStances(ctx context.Context) ([]*model.GuardStance, error) {
	return s.GuardData().GuardStances(ctx)
}
func (s *Store) GuardAccount(ctx context.Context) (*model.GuardAccount, error) {
	return s.GuardData().GuardAccount(ctx)
}
func (s *Store) GuardCurve(ctx context.Context, since *float64) ([]*model.GuardPoint, error) {
	return s.GuardData().GuardCurve(ctx, since)
}
func (s *Store) GuardPast(ctx context.Context) (*model.GuardPast, error) {
	return s.GuardData().GuardPast(ctx)
}
func (s *Store) DollarRates(ctx context.Context, since *float64) (*model.DollarRates, error) {
	return s.GuardData().DollarRates(ctx, since)
}
