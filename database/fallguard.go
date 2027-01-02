package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/chenak/hackernews/assetregistry"
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/market"
	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/mongo"
)

const MaxGuardPoints = fallguard.MaxGuardPoints

// GuardStore preserves the historical name for the Fall Guard capability.
type GuardStore = fallguard.Store

type guardSymbols struct {
	assets  *assetregistry.Store
	symbols *symbolregistry.Store
}

func (s guardSymbols) ValidateSymbol(ctx context.Context, name string) error {
	_, err := s.assets.Asset(ctx, name)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return fmt.Errorf("asset %q: %w", name, market.ErrNotFound)
	}
	return err
}

func (s guardSymbols) ListSymbols(ctx context.Context) ([]string, []string, error) {
	return s.symbols.ListSymbols(ctx)
}

// FallGuardDomain returns the independent Fall Guard read capability.
func (s *Store) FallGuardDomain() *fallguard.Store {
	return fallguard.NewStore(s.market, s.desk, guardSymbols{assets: s.Assets(), symbols: s.Symbols()})
}

// GuardRules returns Fall Guard reads without the legacy currency-rate method.
func (s *Store) GuardRules() *fallguard.RuleStore {
	return fallguard.NewRuleStore(s.market, s.desk, guardSymbols{assets: s.Assets(), symbols: s.Symbols()})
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
