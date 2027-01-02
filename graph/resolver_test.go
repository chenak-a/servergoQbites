package graph

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/marketbook"
)

type bookReader struct {
	order     *marketbook.OrderBook
	trade     *marketbook.TradeBook
	orderName string
	tradeName string
	err       error
}

func (b *bookReader) OrderBook(_ context.Context, name string) (*marketbook.OrderBook, error) {
	b.orderName = name
	return b.order, b.err
}

func (b *bookReader) TradeBook(_ context.Context, name string) (*marketbook.TradeBook, error) {
	b.tradeName = name
	return b.trade, b.err
}

type botReader struct {
	bot  *model.Bot
	err  error
	name string
}

func (b *botReader) Bot(_ context.Context, name string) (*model.Bot, error) {
	b.name = name
	return b.bot, b.err
}

type legacyBotReader struct {
	MarketReader
	reader *botReader
}

func (l *legacyBotReader) Bot(ctx context.Context, name string) (*model.Bot, error) {
	return l.reader.Bot(ctx, name)
}

func TestBotResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &botReader{bot: &model.Bot{Stance: "modern"}}
	legacy := &botReader{bot: &model.Bot{Stance: "legacy"}}
	resolver := &Resolver{Market: &legacyBotReader{MarketReader: &symbolReader{}, reader: legacy}}
	root := WithBots(resolver, modern)
	got, err := root.Query().Bot(context.Background(), "BTCUSDT")
	if err != nil || got != modern.bot || modern.name != "BTCUSDT" || legacy.name != "" {
		t.Fatalf("modern bot = %+v, error = %v", got, err)
	}
	modern.err = errors.New("bot unavailable")
	if _, err := root.Query().Bot(context.Background(), "BTCUSDT"); !errors.Is(err, modern.err) {
		t.Fatalf("error = %v", err)
	}
	if got, err := WithBots(resolver, nil).Query().Bot(context.Background(), "BTCUSDT"); err != nil || got != legacy.bot || legacy.name != "BTCUSDT" {
		t.Fatalf("legacy bot = %+v, error = %v", got, err)
	}
}

type legacyBookReader struct {
	MarketReader
	reader *bookReader
}

func (l *legacyBookReader) OrderBook(ctx context.Context, name string) (*marketbook.OrderBook, error) {
	return l.reader.OrderBook(ctx, name)
}

func (l *legacyBookReader) TradeBook(ctx context.Context, name string) (*marketbook.TradeBook, error) {
	return l.reader.TradeBook(ctx, name)
}

func TestBookResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &bookReader{order: &marketbook.OrderBook{Name: "new"}, trade: &marketbook.TradeBook{Name: "new"}}
	legacy := &bookReader{order: &marketbook.OrderBook{Name: "old"}, trade: &marketbook.TradeBook{Name: "old"}}
	user := &userReader{user: &model.User{Nameuser: "ana"}}
	rates := &rateReader{rates: &exchangerates.DollarRates{Cad: []float64{1.25}}}
	resolver := &Resolver{Market: &legacyBookReader{MarketReader: &symbolReader{}, reader: legacy}}
	root := WithBooks(WithRates(WithUsers(resolver, user), rates), modern)
	ctx := context.Background()
	if got, err := root.Query().OrderBook(ctx, "BTCUSDT"); err != nil || got != modern.order || modern.orderName != "BTCUSDT" || legacy.orderName != "" {
		t.Fatalf("order = %+v, error = %v", got, err)
	}
	if got, err := root.Query().TradeBook(ctx, "AAPL"); err != nil || got != modern.trade || modern.tradeName != "AAPL" || legacy.tradeName != "" {
		t.Fatalf("trade = %+v, error = %v", got, err)
	}
	if got, err := root.Query().User(ctx, "ana"); err != nil || got != user.user {
		t.Fatalf("user = %+v, error = %v", got, err)
	}
	if got, err := root.Query().DollarRates(ctx, nil); err != nil || got != rates.rates {
		t.Fatalf("rates = %+v, error = %v", got, err)
	}
	if got, err := root.Query().Symbols(ctx); err != nil || len(got.Crypto) != 1 {
		t.Fatalf("symbols = %+v, error = %v", got, err)
	}
	modern.err = errors.New("books unavailable")
	if _, err := root.Query().OrderBook(ctx, "BTCUSDT"); !errors.Is(err, modern.err) {
		t.Fatalf("order error = %v", err)
	}
	if _, err := root.Query().TradeBook(ctx, "AAPL"); !errors.Is(err, modern.err) {
		t.Fatalf("trade error = %v", err)
	}
	legacyRoot := WithBooks(resolver, nil)
	if got, err := legacyRoot.Query().OrderBook(ctx, "BTCUSDT"); err != nil || got != legacy.order || legacy.orderName != "BTCUSDT" {
		t.Fatalf("legacy order = %+v, error = %v", got, err)
	}
	if got, err := legacyRoot.Query().TradeBook(ctx, "AAPL"); err != nil || got != legacy.trade || legacy.tradeName != "AAPL" {
		t.Fatalf("legacy trade = %+v, error = %v", got, err)
	}
}

type rateReader struct {
	rates *exchangerates.DollarRates
	err   error
	since *float64
}

func (r *rateReader) DollarRates(_ context.Context, since *float64) (*exchangerates.DollarRates, error) {
	r.since = since
	return r.rates, r.err
}

type legacyRateReader struct {
	GuardReader
	reader *rateReader
}

func (r *legacyRateReader) DollarRates(ctx context.Context, since *float64) (*exchangerates.DollarRates, error) {
	return r.reader.DollarRates(ctx, since)
}

func TestRateResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &rateReader{rates: &exchangerates.DollarRates{Cad: []float64{1.25}}}
	legacy := &rateReader{rates: &exchangerates.DollarRates{Cad: []float64{1.5}}}
	user := &userReader{user: &model.User{Nameuser: "ana"}}
	resolver := &Resolver{Guard: &legacyRateReader{reader: legacy}, Market: &symbolReader{}}
	root := WithRates(WithUsers(resolver, user), modern)
	since := 42.0
	got, err := root.Query().DollarRates(context.Background(), &since)
	if err != nil || got != modern.rates || modern.since != &since || legacy.since != nil {
		t.Fatalf("modern rates = %+v, error = %v", got, err)
	}
	if got, err := root.Query().User(context.Background(), "ana"); err != nil || got != user.user {
		t.Fatalf("user = %+v, error = %v", got, err)
	}
	if symbols, err := root.Query().Symbols(context.Background()); err != nil ||
		!reflect.DeepEqual(symbols, &model.Symbols{Crypto: []string{"BTC"}, Stocks: []string{"AMD"}}) {
		t.Fatalf("symbols = %+v, error = %v", symbols, err)
	}
	modern.err = errors.New("rates unavailable")
	if _, err := root.Query().DollarRates(context.Background(), nil); !errors.Is(err, modern.err) || modern.since != nil {
		t.Fatalf("error = %v, since = %v", err, modern.since)
	}
	if got, err := WithRates(resolver, nil).Query().DollarRates(context.Background(), &since); err != nil || got != legacy.rates || legacy.since != &since {
		t.Fatalf("legacy rates = %+v, error = %v", got, err)
	}
}

type symbolReader struct {
	MarketReader
	err error
}

type userReader struct {
	user *model.User
	err  error
	name string
}

func (u *userReader) User(_ context.Context, name string) (*model.User, error) {
	u.name = name
	return u.user, u.err
}

type legacyUserReader struct {
	MarketReader
	reader *userReader
}

func (l *legacyUserReader) User(ctx context.Context, name string) (*model.User, error) {
	return l.reader.User(ctx, name)
}

func TestUserResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &userReader{user: &model.User{Nameuser: "modern"}}
	legacy := &userReader{user: &model.User{Nameuser: "legacy"}}
	resolver := &Resolver{Market: &legacyUserReader{MarketReader: &symbolReader{}, reader: legacy}}
	root := WithUsers(resolver, modern)
	got, err := root.Query().User(context.Background(), "ana")
	if err != nil || got != modern.user || modern.name != "ana" || legacy.name != "" {
		t.Fatalf("modern user = %+v, error = %v", got, err)
	}
	if symbols, err := root.Query().Symbols(context.Background()); err != nil ||
		!reflect.DeepEqual(symbols, &model.Symbols{Crypto: []string{"BTC"}, Stocks: []string{"AMD"}}) {
		t.Fatalf("symbols = %+v, error = %v", symbols, err)
	}
	modern.err = errors.New("unavailable")
	if _, err := root.Query().User(context.Background(), "ana"); !errors.Is(err, modern.err) {
		t.Fatalf("error = %v", err)
	}
	if got, err := WithUsers(resolver, nil).Query().User(context.Background(), "old"); err != nil || got != legacy.user || legacy.name != "old" {
		t.Fatalf("legacy user = %+v, error = %v", got, err)
	}
}

func (s *symbolReader) ListSymbols(context.Context) ([]string, []string, error) {
	return []string{"BTC"}, []string{"AMD"}, s.err
}

type independentSymbols struct {
	calls int
	err   error
}

func (s *independentSymbols) ListSymbols(context.Context) ([]string, []string, error) {
	s.calls++
	return []string{"ETHUSDT"}, []string{}, s.err
}

func TestSymbolResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &independentSymbols{}
	legacy := &symbolReader{}
	user := &userReader{user: &model.User{Nameuser: "ana"}}
	resolver := &Resolver{Market: legacy}
	root := WithSymbols(WithUsers(resolver, user), modern)
	got, err := root.Query().Symbols(context.Background())
	if err != nil || !reflect.DeepEqual(got, &model.Symbols{Crypto: []string{"ETHUSDT"}, Stocks: []string{}}) || modern.calls != 1 {
		t.Fatalf("modern symbols = %+v, error = %v, calls = %d", got, err, modern.calls)
	}
	if got, err := root.Query().User(context.Background(), "ana"); err != nil || got != user.user {
		t.Fatalf("user = %+v, error = %v", got, err)
	}
	modern.err = errors.New("symbols unavailable")
	if got, err := root.Query().Symbols(context.Background()); got != nil || !errors.Is(err, modern.err) {
		t.Fatalf("symbols = %+v, error = %v", got, err)
	}
	got, err = WithSymbols(resolver, nil).Query().Symbols(context.Background())
	if err != nil || !reflect.DeepEqual(got, &model.Symbols{Crypto: []string{"BTC"}, Stocks: []string{"AMD"}}) {
		t.Fatalf("legacy symbols = %+v, error = %v", got, err)
	}
}

type holdingWriter struct {
	HoldingStore
	err     error
	holding model.HoldingInput
}

type paperReader struct {
	bot, challenger *model.PaperBot
	err             error
}

func (p *paperReader) PaperBot(context.Context) (*model.PaperBot, error) {
	return p.bot, p.err
}

func (p *paperReader) PaperChallenger(context.Context) (*model.PaperBot, error) {
	return p.challenger, p.err
}

func TestPaperResolverUsesPaperCapability(t *testing.T) {
	reader := &paperReader{bot: &model.PaperBot{Equity: 10}, challenger: &model.PaperBot{Equity: 20}}
	resolver := &Resolver{Paper: reader}
	if got, err := resolver.Query().PaperBot(context.Background()); err != nil || got != reader.bot {
		t.Fatalf("bot = %+v, error = %v", got, err)
	}
	if got, err := resolver.Query().PaperChallenger(context.Background()); err != nil || got != reader.challenger {
		t.Fatalf("challenger = %+v, error = %v", got, err)
	}
	reader.err = errors.New("paper unavailable")
	if _, err := resolver.Query().PaperChallenger(context.Background()); !errors.Is(err, reader.err) {
		t.Fatalf("challenger error = %v, want %v", err, reader.err)
	}
}

func (s *holdingWriter) SetHolding(_ context.Context, holding model.HoldingInput) ([]*model.Holding, error) {
	s.holding = holding
	return nil, s.err
}

func TestResolverUsesIndependentCapabilities(t *testing.T) {
	market := &symbolReader{}
	holdings := &holdingWriter{}
	resolver := &Resolver{Market: market, Owner: holdings}

	symbols, err := resolver.Query().Symbols(context.Background())
	if err != nil || !reflect.DeepEqual(symbols, &model.Symbols{Crypto: []string{"BTC"}, Stocks: []string{"AMD"}}) {
		t.Fatalf("symbols = %#v, error = %v", symbols, err)
	}

	holding := model.HoldingInput{Symbol: "BTC"}
	if _, err := resolver.Mutation().SetHolding(context.Background(), holding); err != nil || holdings.holding.Symbol != holding.Symbol {
		t.Fatalf("holding = %#v, error = %v", holdings.holding, err)
	}

	market.err = errors.New("market unavailable")
	if _, err := resolver.Query().Symbols(context.Background()); !errors.Is(err, market.err) {
		t.Fatalf("symbols error = %v, want %v", err, market.err)
	}
	holdings.err = errors.New("holdings unavailable")
	if _, err := resolver.Mutation().SetHolding(context.Background(), holding); !errors.Is(err, holdings.err) {
		t.Fatalf("set holding error = %v, want %v", err, holdings.err)
	}
}
