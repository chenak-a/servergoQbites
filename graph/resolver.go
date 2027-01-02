package graph

import (
	"context"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
)

// MarketReader provides the market-data queries served by GraphQL.
type MarketReader interface {
	Data(context.Context, string) (*model.Crypto, error)
	Candles(context.Context, string, *float64, int) (*model.CandlePage, error)
	CryptoMeta(context.Context, string) (*model.CryptoMeta, error)
	User(context.Context, string) (*model.User, error)
	ListSymbols(context.Context) ([]string, []string, error)
	Bot(context.Context, string) (*model.Bot, error)
	OrderBook(context.Context, string) (*model.OrderBook, error)
	TradeBook(context.Context, string) (*model.TradeBook, error)
}

// UserReader provides legacy user-balance queries independently of market data.
type UserReader interface {
	User(context.Context, string) (*model.User, error)
}

// WithUsers overrides user queries without changing the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithUsers(root generated.ResolverRoot, users UserReader) generated.ResolverRoot {
	if users == nil {
		return root
	}
	return userRoot{ResolverRoot: root, users: users}
}

type userRoot struct {
	generated.ResolverRoot
	users UserReader
}

func (r userRoot) Query() generated.QueryResolver {
	return userQuery{QueryResolver: r.ResolverRoot.Query(), users: r.users}
}

type userQuery struct {
	generated.QueryResolver
	users UserReader
}

func (r userQuery) User(ctx context.Context, name string) (*model.User, error) {
	return r.users.User(ctx, name)
}

// RateReader provides currency rates independently of Fall Guard.
type RateReader interface {
	DollarRates(context.Context, *float64) (*exchangerates.DollarRates, error)
}

// WithRates overrides rate queries without changing the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithRates(root generated.ResolverRoot, rates RateReader) generated.ResolverRoot {
	if rates == nil {
		return root
	}
	return rateRoot{ResolverRoot: root, rates: rates}
}

type rateRoot struct {
	generated.ResolverRoot
	rates RateReader
}

func (r rateRoot) Query() generated.QueryResolver {
	return rateQuery{QueryResolver: r.ResolverRoot.Query(), rates: r.rates}
}

type rateQuery struct {
	generated.QueryResolver
	rates RateReader
}

func (r rateQuery) DollarRates(ctx context.Context, since *float64) (*exchangerates.DollarRates, error) {
	return r.rates.DollarRates(ctx, since)
}

// PaperReader provides the simulated-account queries.
type PaperReader interface {
	PaperBot(context.Context) (*model.PaperBot, error)
	PaperChallenger(context.Context) (*model.PaperBot, error)
}

// GuardReader provides the Fall Guard and currency-rate queries.
type GuardReader interface {
	FallGuard(context.Context, string) (*fallguard.GuardPanel, error)
	GuardStances(context.Context) ([]*fallguard.GuardStance, error)
	GuardAccount(context.Context) (*fallguard.GuardAccount, error)
	GuardCurve(context.Context, *float64) ([]*fallguard.GuardPoint, error)
	GuardPast(context.Context) (*fallguard.GuardPast, error)
	DollarRates(context.Context, *float64) (*fallguard.DollarRates, error)
}

// HoldingStore provides the owner's holding queries and mutations.
type HoldingStore interface {
	Holdings(context.Context) ([]*model.Holding, error)
	SetHolding(context.Context, model.HoldingInput) ([]*model.Holding, error)
	ImportHoldings(context.Context, []*model.HoldingInput, *float64) ([]*model.Holding, error)
	ImportTrades(context.Context, float64, float64, []*model.AssetTradesInput) ([]*model.Holding, error)
	RemoveHolding(context.Context, string) ([]*model.Holding, error)
}

// Resolver connects each GraphQL capability to its storage dependency. Keeping
// these independent lets callers and tests provide only the capabilities they
// need, while separate adapters may share one backing store.
type Resolver struct {
	Market MarketReader
	Paper  PaperReader
	Guard  GuardReader
	Owner  HoldingStore
}
