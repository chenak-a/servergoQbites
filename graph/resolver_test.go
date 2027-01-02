package graph

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/graph/model"
)

type resolverStore struct {
	Store
	err     error
	holding model.HoldingInput
}

func (s *resolverStore) ListSymbols(context.Context) ([]string, []string, error) {
	return []string{"BTC"}, []string{"AMD"}, s.err
}

func (s *resolverStore) SetHolding(_ context.Context, holding model.HoldingInput) ([]*model.Holding, error) {
	s.holding = holding
	return nil, s.err
}

func TestResolverUsesStoreCapabilities(t *testing.T) {
	store := &resolverStore{}
	resolver := &Resolver{Store: store}

	symbols, err := resolver.Query().Symbols(context.Background())
	if err != nil || !reflect.DeepEqual(symbols, &model.Symbols{Crypto: []string{"BTC"}, Stocks: []string{"AMD"}}) {
		t.Fatalf("symbols = %#v, error = %v", symbols, err)
	}

	holding := model.HoldingInput{Symbol: "BTC"}
	if _, err := resolver.Mutation().SetHolding(context.Background(), holding); err != nil || store.holding.Symbol != holding.Symbol {
		t.Fatalf("holding = %#v, error = %v", store.holding, err)
	}

	store.err = errors.New("store unavailable")
	if _, err := resolver.Query().Symbols(context.Background()); !errors.Is(err, store.err) {
		t.Fatalf("symbols error = %v, want %v", err, store.err)
	}
	if _, err := resolver.Mutation().SetHolding(context.Background(), holding); !errors.Is(err, store.err) {
		t.Fatalf("set holding error = %v, want %v", err, store.err)
	}
}
