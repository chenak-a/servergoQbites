package market

import (
	"context"
	"errors"
	"fmt"

	"github.com/chenak/hackernews/assetregistry"
	"github.com/chenak/hackernews/bot"
	"github.com/chenak/hackernews/candles"
	"github.com/chenak/hackernews/marketbook"
	"github.com/chenak/hackernews/symbolregistry"
	"github.com/chenak/hackernews/users"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	// DefaultCandleLimit is the page size for non-positive requests.
	DefaultCandleLimit = candles.DefaultCandleLimit
	// MaxCandleLimit caps how many candles one query field loads.
	MaxCandleLimit = candles.MaxCandleLimit
)

// EffectiveCandleLimit returns the number of candles a request loads.
func EffectiveCandleLimit(limit int) int { return candles.EffectiveCandleLimit(limit) }

// ErrNotFound is returned when an asset is not registered in the datastore.
var ErrNotFound = users.ErrNotFound

// Store preserves the historical combined market entry points.
type Store struct {
	market  *mongo.Database
	books   *marketbook.Store
	bots    *bot.Store
	symbols *symbolregistry.Store
	candles *candles.Store
}

// NewStore preserves the original raw-ID callback contract.
func NewStore(marketDB *mongo.Database, heldSymbols func(context.Context) ([]any, error)) *Store {
	return newStore(marketDB, symbolregistry.NewStore(marketDB, heldSymbols))
}

// NewStoreWithHeldSymbols uses typed owner symbols to filter the registry.
// An empty result means no holdings; use NewStoreWithHeldSymbolState when the
// source distinguishes empty holdings from non-string IDs.
func NewStoreWithHeldSymbols(marketDB *mongo.Database, heldSymbols func(context.Context) ([]string, error)) *Store {
	return NewStoreWithHeldSymbolState(marketDB, func(ctx context.Context) ([]string, bool, error) {
		names, err := heldSymbols(ctx)
		return names, len(names) > 0, err
	})
}

// NewStoreWithHeldSymbolState accepts typed names and a separate presence flag,
// so nonempty source IDs that are not strings still enable filtering.
func NewStoreWithHeldSymbolState(marketDB *mongo.Database, heldSymbols func(context.Context) ([]string, bool, error)) *Store {
	return newStore(marketDB, symbolregistry.NewStoreWithHeldSymbolState(marketDB, heldSymbols))
}

func newStore(db *mongo.Database, symbols *symbolregistry.Store) *Store {
	return &Store{
		market: db, books: marketbook.NewStore(db), bots: bot.NewStore(db),
		symbols: symbols, candles: candles.NewStore(db, assetregistry.NewStore(db)),
	}
}

func candleError(name string, err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return fmt.Errorf("asset %q: %w", name, ErrNotFound)
	}
	return err
}

func (s *Store) Data(ctx context.Context, name string) (*Asset, error) {
	result, err := s.candles.Data(ctx, name)
	return result, candleError(name, err)
}

func (s *Store) CryptoMeta(ctx context.Context, name string) (*Metadata, error) {
	result, err := s.candles.CryptoMeta(ctx, name)
	return result, candleError(name, err)
}

func (s *Store) Candles(ctx context.Context, name string, before *float64, limit int) (*CandlePage, error) {
	result, err := s.candles.Candles(ctx, name, before, limit)
	return result, candleError(name, err)
}

// Bot returns the backend-computed trading-bot state for an asset.
func (s *Store) Bot(ctx context.Context, name string) (*Bot, error) {
	result, err := s.bots.Bot(ctx, name)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("asset %q: %w", name, ErrNotFound)
	}
	return result, err
}

// User preserves the legacy market entry point for user balances.
func (s *Store) User(ctx context.Context, name string) (*User, error) {
	user, err := users.NewStore(s.market).User(ctx, name)
	if err != nil && errors.Is(err, users.ErrNotFound) && !errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("user %q: %w", name, ErrNotFound)
	}
	return user, err
}

// ListSymbols returns the owner's registered crypto and stock symbols.
func (s *Store) ListSymbols(ctx context.Context) ([]string, []string, error) {
	return s.symbols.ListSymbols(ctx)
}
