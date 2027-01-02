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

func (s *symbolReader) ListSymbols(context.Context) ([]string, []string, error) {
	return []string{"BTC"}, []string{"AMD"}, s.err
}

type holdingWriter struct {
	HoldingStore
	err     error
	holding model.HoldingInput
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
