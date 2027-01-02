package graph

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/graph/model"
)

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
