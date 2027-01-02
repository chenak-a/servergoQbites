package graph

import (
	"context"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/marketbook"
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

// CandleReader provides market metadata and candles independently of other queries.
type CandleReader interface {
	Data(context.Context, string) (*model.Crypto, error)
	Candles(context.Context, string, *float64, int) (*model.CandlePage, error)
	CryptoMeta(context.Context, string) (*model.CryptoMeta, error)
}

// WithCandles overrides market-data queries while retaining the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithCandles(root generated.ResolverRoot, candles CandleReader) generated.ResolverRoot {
	if candles == nil {
		return root
	}
	return candleRoot{ResolverRoot: root, candles: candles}
}

type candleRoot struct {
	generated.ResolverRoot
	candles CandleReader
}

func (r candleRoot) Query() generated.QueryResolver {
	return candleQuery{QueryResolver: r.ResolverRoot.Query(), candles: r.candles}
}

type candleQuery struct {
	generated.QueryResolver
	candles CandleReader
}

func (r candleQuery) Crypto(ctx context.Context, name string) (*model.Crypto, error) {
	return r.candles.Data(ctx, name)
}

func (r candleQuery) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	return r.candles.Candles(ctx, name, before, limit)
}

func (r candleQuery) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	return r.candles.CryptoMeta(ctx, name)
}

// BotReader provides precomputed strategy and backtest results.
type BotReader interface {
	Bot(context.Context, string) (*model.Bot, error)
}

// WithBots overrides bot queries while retaining the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithBots(root generated.ResolverRoot, bots BotReader) generated.ResolverRoot {
	if bots == nil {
		return root
	}
	return botRoot{ResolverRoot: root, bots: bots}
}

type botRoot struct {
	generated.ResolverRoot
	bots BotReader
}

func (r botRoot) Query() generated.QueryResolver {
	return botQuery{QueryResolver: r.ResolverRoot.Query(), bots: r.bots}
}

type botQuery struct {
	generated.QueryResolver
	bots BotReader
}

func (r botQuery) Bot(ctx context.Context, name string) (*model.Bot, error) {
	return r.bots.Bot(ctx, name)
}

// SymbolReader lists the owner's registered market symbols.
type SymbolReader interface {
	ListSymbols(context.Context) ([]string, []string, error)
}

// WithSymbols overrides symbol queries while retaining the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithSymbols(root generated.ResolverRoot, symbols SymbolReader) generated.ResolverRoot {
	if symbols == nil {
		return root
	}
	return symbolRoot{ResolverRoot: root, symbols: symbols}
}

type symbolRoot struct {
	generated.ResolverRoot
	symbols SymbolReader
}

func (r symbolRoot) Query() generated.QueryResolver {
	return symbolQuery{QueryResolver: r.ResolverRoot.Query(), symbols: r.symbols}
}

type symbolQuery struct {
	generated.QueryResolver
	symbols SymbolReader
}

func (r symbolQuery) Symbols(ctx context.Context) (*model.Symbols, error) {
	crypto, stocks, err := r.symbols.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}
	return &model.Symbols{Crypto: crypto, Stocks: stocks}, nil
}

// BookReader provides live books independently of other market reads.
type BookReader interface {
	OrderBook(context.Context, string) (*marketbook.OrderBook, error)
	TradeBook(context.Context, string) (*marketbook.TradeBook, error)
}

// WithBooks overrides book queries while retaining the legacy Resolver API.
// A nil reader leaves the original root unchanged.
func WithBooks(root generated.ResolverRoot, books BookReader) generated.ResolverRoot {
	if books == nil {
		return root
	}
	return bookRoot{ResolverRoot: root, books: books}
}

type bookRoot struct {
	generated.ResolverRoot
	books BookReader
}

func (r bookRoot) Query() generated.QueryResolver {
	return bookQuery{QueryResolver: r.ResolverRoot.Query(), books: r.books}
}

type bookQuery struct {
	generated.QueryResolver
	books BookReader
}

func (r bookQuery) OrderBook(ctx context.Context, name string) (*marketbook.OrderBook, error) {
	return r.books.OrderBook(ctx, name)
}

func (r bookQuery) TradeBook(ctx context.Context, name string) (*marketbook.TradeBook, error) {
	return r.books.TradeBook(ctx, name)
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
	GuardRuleReader
	DollarRates(context.Context, *float64) (*fallguard.DollarRates, error)
}

// GuardRuleReader provides Fall Guard queries without currency-rate reads.
type GuardRuleReader interface {
	FallGuard(context.Context, string) (*fallguard.GuardPanel, error)
	GuardStances(context.Context) ([]*fallguard.GuardStance, error)
	GuardAccount(context.Context) (*fallguard.GuardAccount, error)
	GuardCurve(context.Context, *float64) ([]*fallguard.GuardPoint, error)
	GuardPast(context.Context) (*fallguard.GuardPast, error)
}

// WithGuardRules overrides Fall Guard queries independently of currency rates.
// A nil reader leaves the original root unchanged.
func WithGuardRules(root generated.ResolverRoot, rules GuardRuleReader) generated.ResolverRoot {
	if rules == nil {
		return root
	}
	return guardRuleRoot{ResolverRoot: root, rules: rules}
}

type guardRuleRoot struct {
	generated.ResolverRoot
	rules GuardRuleReader
}

func (r guardRuleRoot) Query() generated.QueryResolver {
	return guardRuleQuery{QueryResolver: r.ResolverRoot.Query(), rules: r.rules}
}

type guardRuleQuery struct {
	generated.QueryResolver
	rules GuardRuleReader
}

func (r guardRuleQuery) FallGuard(ctx context.Context, name string) (*fallguard.GuardPanel, error) {
	return r.rules.FallGuard(ctx, name)
}

func (r guardRuleQuery) GuardStances(ctx context.Context) ([]*fallguard.GuardStance, error) {
	return r.rules.GuardStances(ctx)
}

func (r guardRuleQuery) GuardAccount(ctx context.Context) (*fallguard.GuardAccount, error) {
	return r.rules.GuardAccount(ctx)
}

func (r guardRuleQuery) GuardCurve(ctx context.Context, since *float64) ([]*fallguard.GuardPoint, error) {
	return r.rules.GuardCurve(ctx, since)
}

func (r guardRuleQuery) GuardPast(ctx context.Context) (*fallguard.GuardPast, error) {
	return r.rules.GuardPast(ctx)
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
