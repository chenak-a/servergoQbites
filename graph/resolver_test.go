package graph

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/marketbook"
)

type candleReader struct {
	crypto *model.Crypto
	page   *model.CandlePage
	meta   *model.CryptoMeta
	ctx    context.Context
	name   string
	before *float64
	limit  int
	err    error
}

func (c *candleReader) Data(ctx context.Context, name string) (*model.Crypto, error) {
	c.ctx, c.name = ctx, name
	return c.crypto, c.err
}

func (c *candleReader) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	c.ctx, c.name, c.before, c.limit = ctx, name, before, limit
	return c.page, c.err
}

func (c *candleReader) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	c.ctx, c.name = ctx, name
	return c.meta, c.err
}

type legacyCandleReader struct {
	MarketReader
	reader *candleReader
}

func (l *legacyCandleReader) Data(ctx context.Context, name string) (*model.Crypto, error) {
	return l.reader.Data(ctx, name)
}

func (l *legacyCandleReader) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	return l.reader.Candles(ctx, name, before, limit)
}

func (l *legacyCandleReader) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	return l.reader.CryptoMeta(ctx, name)
}

func TestCandleResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &candleReader{crypto: &model.Crypto{Name: "new"}, page: &model.CandlePage{}, meta: &model.CryptoMeta{Name: "new"}}
	legacy := &candleReader{crypto: &model.Crypto{Name: "old"}, page: &model.CandlePage{}, meta: &model.CryptoMeta{Name: "old"}}
	user := &userReader{user: &model.User{Nameuser: "ana"}}
	resolver := &Resolver{Market: &legacyCandleReader{MarketReader: &symbolReader{}, reader: legacy}}
	root := WithUsers(WithCandles(resolver, modern), user)
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	before := 123.0
	if got, err := root.Query().Crypto(ctx, "BTC"); err != nil || got != modern.crypto || modern.name != "BTC" || modern.ctx != ctx || legacy.name != "" {
		t.Fatalf("crypto = %+v, error = %v", got, err)
	}
	if got, err := root.Query().Candles(ctx, "ETH", &before, 7); err != nil || got != modern.page || modern.name != "ETH" || modern.before != &before || modern.limit != 7 || modern.ctx != ctx {
		t.Fatalf("candles = %+v, error = %v", got, err)
	}
	if got, err := root.Query().CryptoMeta(ctx, "AAPL"); err != nil || got != modern.meta || modern.name != "AAPL" || modern.ctx != ctx {
		t.Fatalf("metadata = %+v, error = %v", got, err)
	}
	if got, err := root.Query().User(ctx, "ana"); err != nil || got != user.user {
		t.Fatalf("user = %+v, error = %v", got, err)
	}
	modern.err = errors.New("market unavailable")
	if _, err := root.Query().Crypto(ctx, "BTC"); !errors.Is(err, modern.err) {
		t.Fatalf("crypto error = %v", err)
	}
	if _, err := root.Query().Candles(ctx, "BTC", nil, 1); !errors.Is(err, modern.err) {
		t.Fatalf("candles error = %v", err)
	}
	if _, err := root.Query().CryptoMeta(ctx, "BTC"); !errors.Is(err, modern.err) {
		t.Fatalf("metadata error = %v", err)
	}
	fallback := WithCandles(resolver, nil).Query()
	if got, err := fallback.Crypto(ctx, "BTC"); err != nil || got != legacy.crypto {
		t.Fatalf("legacy crypto = %+v, error = %v", got, err)
	}
	if got, err := fallback.Candles(ctx, "BTC", &before, 7); err != nil || got != legacy.page || legacy.before != &before || legacy.limit != 7 {
		t.Fatalf("legacy candles = %+v, error = %v", got, err)
	}
	if got, err := fallback.CryptoMeta(ctx, "BTC"); err != nil || got != legacy.meta {
		t.Fatalf("legacy metadata = %+v, error = %v", got, err)
	}
}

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

type guardRulesStub struct {
	ctx   context.Context
	name  string
	since *float64
	calls int
	err   error
}

func (s *guardRulesStub) FallGuard(ctx context.Context, name string) (*fallguard.GuardPanel, error) {
	s.ctx, s.name, s.calls = ctx, name, s.calls+1
	return &fallguard.GuardPanel{Reason: "panel"}, s.err
}
func (s *guardRulesStub) GuardStances(ctx context.Context) ([]*fallguard.GuardStance, error) {
	s.ctx, s.calls = ctx, s.calls+1
	return []*fallguard.GuardStance{{Symbol: "NVDA"}}, s.err
}
func (s *guardRulesStub) GuardAccount(ctx context.Context) (*fallguard.GuardAccount, error) {
	s.ctx, s.calls = ctx, s.calls+1
	return &fallguard.GuardAccount{Own: true}, s.err
}
func (s *guardRulesStub) GuardCurve(ctx context.Context, since *float64) ([]*fallguard.GuardPoint, error) {
	s.ctx, s.since, s.calls = ctx, since, s.calls+1
	return []*fallguard.GuardPoint{{T: 7}}, s.err
}
func (s *guardRulesStub) GuardPast(ctx context.Context) (*fallguard.GuardPast, error) {
	s.ctx, s.calls = ctx, s.calls+1
	return &fallguard.GuardPast{Drop: 3}, s.err
}

type legacyGuardRules struct {
	*guardRulesStub
	rates *rateReader
}

func (s *legacyGuardRules) DollarRates(ctx context.Context, since *float64) (*exchangerates.DollarRates, error) {
	return s.rates.DollarRates(ctx, since)
}

func TestGuardRulesResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern, legacy := &guardRulesStub{}, &guardRulesStub{}
	rates := &rateReader{rates: &exchangerates.DollarRates{Cad: []float64{1.25}}}
	root := &Resolver{Guard: &legacyGuardRules{guardRulesStub: legacy, rates: rates}}
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	since := 42.0
	for _, tt := range []struct {
		name string
		call func(generated.QueryResolver) (any, error)
		want any
	}{
		{"panel", func(q generated.QueryResolver) (any, error) { return q.FallGuard(ctx, "NVDA") }, &fallguard.GuardPanel{Reason: "panel"}},
		{"stances", func(q generated.QueryResolver) (any, error) { return q.GuardStances(ctx) }, []*fallguard.GuardStance{{Symbol: "NVDA"}}},
		{"account", func(q generated.QueryResolver) (any, error) { return q.GuardAccount(ctx) }, &fallguard.GuardAccount{Own: true}},
		{"curve", func(q generated.QueryResolver) (any, error) { return q.GuardCurve(ctx, &since) }, []*fallguard.GuardPoint{{T: 7}}},
		{"past", func(q generated.QueryResolver) (any, error) { return q.GuardPast(ctx) }, &fallguard.GuardPast{Drop: 3}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			modern.calls, legacy.calls = 0, 0
			got, err := tt.call(WithGuardRules(root, modern).Query())
			if err != nil || !reflect.DeepEqual(got, tt.want) || modern.calls != 1 || legacy.calls != 0 || modern.ctx != ctx {
				t.Fatalf("modern = %+v, error = %v, calls = %d/%d", got, err, modern.calls, legacy.calls)
			}
			got, err = tt.call(WithGuardRules(root, nil).Query())
			if err != nil || !reflect.DeepEqual(got, tt.want) || legacy.calls != 1 {
				t.Fatalf("legacy = %+v, error = %v, calls = %d", got, err, legacy.calls)
			}
			failure := errors.New("rule unavailable")
			modern.err = failure
			_, err = tt.call(WithGuardRules(root, modern).Query())
			modern.err = nil
			if !errors.Is(err, failure) {
				t.Fatalf("error = %v", err)
			}
		})
	}
	if modern.name != "NVDA" || modern.since != &since {
		t.Fatalf("name = %q, since = %v", modern.name, modern.since)
	}
	for _, wrapped := range []generated.ResolverRoot{
		WithRates(WithGuardRules(root, modern), rates),
		WithGuardRules(WithRates(root, rates), modern),
	} {
		if got, err := wrapped.Query().DollarRates(ctx, &since); err != nil || got != rates.rates || rates.since != &since {
			t.Fatalf("rates = %+v, error = %v", got, err)
		}
		if got, err := wrapped.Query().GuardAccount(ctx); err != nil || !got.Own {
			t.Fatalf("account = %+v, error = %v", got, err)
		}
	}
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
