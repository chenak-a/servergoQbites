package database

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/mongo"
)

// heldSymbolReader supplies only the owner data needed by the symbol listing.
type heldSymbolReader interface {
	heldSymbols(context.Context) ([]any, error)
}

// MarketStore reads pipeline data. Its only owner-data dependency is the
// narrow held-symbol reader used to filter the public symbol listing.
type MarketStore struct {
	market      *mongo.Database
	heldSymbols heldSymbolReader
}

// MarketData returns the market-data capability configured for this store.
func (s *Store) MarketData() *MarketStore {
	return &MarketStore{market: s.market, heldSymbols: s.OwnerHoldings()}
}

func (s *MarketStore) marketCollection(name string) *mongo.Collection {
	return s.market.Collection(name)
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
