package graph

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
)

type marketReader interface {
	Data(context.Context, string) (*model.Crypto, error)
	Candles(context.Context, string, *float64, int) (*model.CandlePage, error)
	CryptoMeta(context.Context, string) (*model.CryptoMeta, error)
	User(context.Context, string) (*model.User, error)
	ListSymbols(context.Context) ([]string, []string, error)
	Bot(context.Context, string) (*model.Bot, error)
	OrderBook(context.Context, string) (*model.OrderBook, error)
	TradeBook(context.Context, string) (*model.TradeBook, error)
}

type paperReader interface {
	PaperBot(context.Context) (*model.PaperBot, error)
	PaperChallenger(context.Context) (*model.PaperBot, error)
}

type guardReader interface {
	FallGuard(context.Context, string) (*model.GuardPanel, error)
	GuardStances(context.Context) ([]*model.GuardStance, error)
	GuardAccount(context.Context) (*model.GuardAccount, error)
	GuardCurve(context.Context, *float64) ([]*model.GuardPoint, error)
	GuardPast(context.Context) (*model.GuardPast, error)
	DollarRates(context.Context, *float64) (*model.DollarRates, error)
}

type holdingStore interface {
	Holdings(context.Context) ([]*model.Holding, error)
	SetHolding(context.Context, model.HoldingInput) ([]*model.Holding, error)
	ImportHoldings(context.Context, []*model.HoldingInput, *float64) ([]*model.Holding, error)
	ImportTrades(context.Context, float64, float64, []*model.AssetTradesInput) ([]*model.Holding, error)
	RemoveHolding(context.Context, string) ([]*model.Holding, error)
}

// Store describes the storage capabilities used by the GraphQL resolvers.
type Store interface {
	marketReader
	paperReader
	guardReader
	holdingStore
}

// Resolver connects the GraphQL schema to its storage capabilities.
type Resolver struct {
	Store Store
}
