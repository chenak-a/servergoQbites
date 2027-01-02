package adapter_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/graph/adapter"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
	"github.com/chenak/hackernews/internal/httpapi"
)

var _ graph.HoldingStore = (*adapter.Holdings)(nil)

type domainStub struct {
	ctx    context.Context
	input  holdings.HoldingInput
	report []*holdings.HoldingInput
	asOf   *float64
	from   float64
	until  float64
	assets []*holdings.AssetTradesInput
	symbol string
	err    error
}

func (s *domainStub) result(ctx context.Context) ([]*holdings.Holding, error) {
	s.ctx = ctx
	return []*holdings.Holding{{Symbol: "NVDA"}}, s.err
}
func (s *domainStub) Holdings(ctx context.Context) ([]*holdings.Holding, error) {
	return s.result(ctx)
}
func (s *domainStub) SetHolding(ctx context.Context, input holdings.HoldingInput) ([]*holdings.Holding, error) {
	s.input = input
	return s.result(ctx)
}
func (s *domainStub) ImportHoldings(ctx context.Context, report []*holdings.HoldingInput, asOf *float64) ([]*holdings.Holding, error) {
	s.report, s.asOf = report, asOf
	return s.result(ctx)
}
func (s *domainStub) ImportTrades(ctx context.Context, from, until float64, assets []*holdings.AssetTradesInput) ([]*holdings.Holding, error) {
	s.from, s.until, s.assets = from, until, assets
	for _, asset := range assets {
		if asset != nil {
			asset.Trades = append(asset.Trades, &holdings.HoldingTradeInput{Day: 99})
		}
	}
	return s.result(ctx)
}
func (s *domainStub) RemoveHolding(ctx context.Context, symbol string) ([]*holdings.Holding, error) {
	s.symbol = symbol
	return s.result(ctx)
}

func TestHoldingsAdaptsDomainInputs(t *testing.T) {
	domain := &domainStub{}
	store := adapter.NewHoldings(domain)
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	paid, day, asOf := 110.0, 7.0, 8.0
	input := model.HoldingInput{Symbol: "NVDA", Units: 2, Price: 50, Currency: "CAD", PaidCad: &paid, BoughtOn: &day}
	want := holdings.HoldingInput{Symbol: "NVDA", Units: 2, Price: 50, Currency: "CAD", PaidCad: &paid, BoughtOn: &day}
	got, err := store.SetHolding(ctx, input)
	if err != nil || len(got) != 1 || got[0].Symbol != "NVDA" || domain.ctx != ctx || !reflect.DeepEqual(domain.input, want) {
		t.Fatalf("result = %v, input = %+v, error = %v", got, domain.input, err)
	}
	_, err = store.ImportHoldings(ctx, []*model.HoldingInput{nil, &input}, &asOf)
	if err != nil || domain.asOf != &asOf || len(domain.report) != 2 || domain.report[0] != nil || !reflect.DeepEqual(*domain.report[1], want) {
		t.Fatalf("report = %+v, error = %v", domain.report, err)
	}
	_, _ = store.ImportHoldings(ctx, nil, nil)
	if domain.report != nil || domain.asOf != nil {
		t.Fatal("nil report or asOf was not preserved")
	}
	_, _ = store.ImportHoldings(ctx, []*model.HoldingInput{}, nil)
	if domain.report == nil || len(domain.report) != 0 {
		t.Fatal("empty report was not preserved")
	}

	sentinel := &model.HoldingTradeInput{Day: 42}
	backing := []*model.HoldingTradeInput{{Day: 3}, sentinel}
	_, err = store.ImportTrades(ctx, 1, 5, []*model.AssetTradesInput{nil, {Symbol: "NVDA", Trades: backing[:1]}})
	if err != nil || domain.from != 1 || domain.until != 5 || domain.assets[0] != nil ||
		domain.assets[1].Symbol != "NVDA" || len(domain.assets[1].Trades) != 2 || backing[1] != sentinel {
		t.Fatalf("assets = %+v, backing = %+v, error = %v", domain.assets, backing, err)
	}
	_, _ = store.ImportTrades(ctx, 1, 5, nil)
	if domain.assets != nil {
		t.Fatal("nil assets not preserved")
	}
	_, _ = store.RemoveHolding(ctx, "NVDA")
	if domain.symbol != "NVDA" {
		t.Fatalf("symbol = %q", domain.symbol)
	}
}

func TestHoldingsSuppressesPartialResultsOnErrors(t *testing.T) {
	failure := errors.New("owner unavailable")
	domain := &domainStub{err: failure}
	store := adapter.NewHoldings(domain)
	ctx := context.Background()
	for name, call := range map[string]func() ([]*model.Holding, error){
		"holdings": func() ([]*model.Holding, error) { return store.Holdings(ctx) },
		"set":      func() ([]*model.Holding, error) { return store.SetHolding(ctx, model.HoldingInput{}) },
		"report":   func() ([]*model.Holding, error) { return store.ImportHoldings(ctx, nil, nil) },
		"trades":   func() ([]*model.Holding, error) { return store.ImportTrades(ctx, 0, 0, nil) },
		"remove":   func() ([]*model.Holding, error) { return store.RemoveHolding(ctx, "NVDA") },
	} {
		t.Run(name, func(t *testing.T) {
			got, err := call()
			if got != nil || !errors.Is(err, failure) {
				t.Fatalf("result = %v, error = %v", got, err)
			}
		})
	}
}

func TestHoldingsAdapterGraphQLMutation(t *testing.T) {
	domain := &domainStub{}
	handler := httpapi.New(&graph.Resolver{Owner: adapter.NewHoldings(domain)}, nil, nil, false)
	query := `{"query":"mutation { setHolding(holding:{symbol:\"NVDA\",units:2,price:50,currency:\"CAD\",paidCad:110}) { symbol } }"}`
	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(query))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":{"setHolding":[{"symbol":"NVDA"}]}}` {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if domain.input.Symbol != "NVDA" || domain.input.Units != 2 || domain.input.PaidCad == nil || *domain.input.PaidCad != 110 {
		t.Fatalf("domain input = %+v", domain.input)
	}
}
