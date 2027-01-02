package database

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/market"
)

const (
	DefaultCandleLimit = market.DefaultCandleLimit
	MaxCandleLimit     = market.MaxCandleLimit
)

var ErrNotFound = market.ErrNotFound

func EffectiveCandleLimit(limit int) int { return market.EffectiveCandleLimit(limit) }

// MarketStore adapts the independent market capability to the historical
// GraphQL-shaped Go API.
type MarketStore struct {
	store *market.Store
}

// CandleStore exposes only market metadata and candle reads.
type CandleStore struct {
	market *MarketStore
}

// MarketCandles returns a market-only capability with no owner dependency.
func (s *Store) MarketCandles() *CandleStore {
	return &CandleStore{market: &MarketStore{store: market.NewStore(s.market, nil)}}
}

func (s *CandleStore) Data(ctx context.Context, name string) (*model.Crypto, error) {
	return s.market.Data(ctx, name)
}

func (s *CandleStore) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	return s.market.Candles(ctx, name, before, limit)
}

func (s *CandleStore) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	return s.market.CryptoMeta(ctx, name)
}

// MarketData returns the market-data capability configured for this store.
func (s *Store) MarketData() *MarketStore {
	return &MarketStore{store: s.MarketDomain()}
}

// MarketDomain returns the GraphQL-independent market capability.
func (s *Store) MarketDomain() *market.Store {
	return market.NewStoreWithHeldSymbolState(s.market, s.HoldingsDomain().HeldSymbolState)
}

func (s *MarketStore) Data(ctx context.Context, name string) (*model.Crypto, error) {
	asset, err := s.store.Data(ctx, name)
	if err != nil {
		return nil, err
	}
	meta := marketMeta(asset.Metadata)
	return &model.Crypto{Name: meta.Name, Time: meta.Time, Projection: meta.Projection,
		Gainlose: meta.Gainlose, Data: marketCandles(asset.Candles)}, nil
}

func (s *MarketStore) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	meta, err := s.store.CryptoMeta(ctx, name)
	if err != nil {
		return nil, err
	}
	return marketMeta(*meta), nil
}

func (s *MarketStore) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	page, err := s.store.Candles(ctx, name, before, limit)
	if err != nil {
		return nil, err
	}
	return &model.CandlePage{Data: marketCandles(page.Candles), HasMore: page.HasMore, Earliest: page.Earliest}, nil
}

func (s *MarketStore) Bot(ctx context.Context, name string) (*model.Bot, error) {
	bot, err := s.store.Bot(ctx, name)
	if err != nil {
		return nil, err
	}
	return marketBot(bot), nil
}

func (s *MarketStore) User(ctx context.Context, name string) (*model.User, error) {
	return adaptUser(ctx, s.store, name)
}

func (s *MarketStore) ListSymbols(ctx context.Context) ([]string, []string, error) {
	return s.store.ListSymbols(ctx)
}

func (s *MarketStore) OrderBook(ctx context.Context, name string) (*model.OrderBook, error) {
	return s.store.OrderBook(ctx, name)
}

func (s *MarketStore) TradeBook(ctx context.Context, name string) (*model.TradeBook, error) {
	return s.store.TradeBook(ctx, name)
}

// These methods preserve the original Store API for existing callers.
func (s *Store) Data(ctx context.Context, name string) (*model.Crypto, error) {
	return s.MarketData().Data(ctx, name)
}

func (s *Store) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	return s.MarketData().CryptoMeta(ctx, name)
}

func (s *Store) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	return s.MarketData().Candles(ctx, name, before, limit)
}

func (s *Store) Bot(ctx context.Context, name string) (*model.Bot, error) {
	return s.MarketData().Bot(ctx, name)
}

func (s *Store) User(ctx context.Context, name string) (*model.User, error) {
	return s.MarketData().User(ctx, name)
}

func (s *Store) ListSymbols(ctx context.Context) ([]string, []string, error) {
	return s.MarketData().ListSymbols(ctx)
}

func (s *Store) OrderBook(ctx context.Context, name string) (*model.OrderBook, error) {
	return s.MarketData().OrderBook(ctx, name)
}

func (s *Store) TradeBook(ctx context.Context, name string) (*model.TradeBook, error) {
	return s.MarketData().TradeBook(ctx, name)
}
