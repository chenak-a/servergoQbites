package database

import (
	"context"
	"encoding/json"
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
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.HoldingStore = (*HoldingsStore)(nil)
var _ graph.HoldingStore = (*Store)(nil)

type failingHoldings struct {
	holdingsDomain
	err error
}

func (s failingHoldings) Holdings(context.Context) ([]*holdings.Holding, error) {
	return []*holdings.Holding{{Symbol: "NVDA"}}, s.err
}

func TestHoldingsFacadeSuppressesPartialResultsOnError(t *testing.T) {
	failure := errors.New("owner unavailable")
	store := &HoldingsStore{store: failingHoldings{err: failure}}
	got, err := store.Holdings(context.Background())
	if got != nil || !errors.Is(err, failure) {
		t.Fatalf("holdings = %v, error = %v", got, err)
	}
}

func TestLegacyHoldingInputJSON(t *testing.T) {
	paid, day := 42.0, 100.0
	for _, tt := range []struct {
		value any
		want  string
	}{
		{model.HoldingInput{Symbol: "AAPL", Units: 2, Price: 3, Currency: "CAD"}, `{"symbol":"AAPL","units":2,"price":3,"currency":"CAD"}`},
		{model.HoldingInput{Symbol: "AAPL", Units: 2, Price: 3, Currency: "CAD", PaidCad: &paid, BoughtOn: &day}, `{"symbol":"AAPL","units":2,"price":3,"currency":"CAD","paidCad":42,"boughtOn":100}`},
		{model.AssetTradesInput{Symbol: "AAPL"}, `{"symbol":"AAPL","trades":null}`},
		{model.AssetTradesInput{Symbol: "AAPL", Trades: []*model.HoldingTradeInput{{Day: 100, Units: -2, Money: 3, Currency: "CAD", Given: true}}}, `{"symbol":"AAPL","trades":[{"day":100,"units":-2,"money":3,"currency":"CAD","given":true}]}`},
		{holdings.HoldingInput{Symbol: "AAPL", Units: 2, Price: 3, Currency: "CAD"}, `{"Symbol":"AAPL","Units":2,"Price":3,"Currency":"CAD","PaidCad":null,"BoughtOn":null}`},
		{holdings.AssetTradesInput{Symbol: "AAPL"}, `{"Symbol":"AAPL","Trades":null}`},
	} {
		got, err := json.Marshal(tt.value)
		if err != nil || string(got) != tt.want {
			t.Errorf("JSON = %s, error = %v; want %s", got, err, tt.want)
		}
	}
}

func TestHoldingsAdapterGraphQLWire(t *testing.T) {
	record := own("NVDA", 2, "hand", bson.E{Key: "trades", Value: bson.A{trade(day(3), 2, 100)}})
	live := bson.D{{Key: "_id", Value: "NVDA"}, {Key: "addedAt", Value: before},
		{Key: "held", Value: 1.0}, {Key: "reason", Value: "line"},
		{Key: "orders", Value: bson.A{bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "buy"}, {Key: "value", Value: 15.0}, {Key: "reason", Value: "line"}, {Key: "at", Value: 16.0}}}},
		{Key: "trades", Value: bson.A{bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "sell"}, {Key: "t", Value: 17.0}, {Key: "price", Value: 18.0}, {Key: "value", Value: 19.0}, {Key: "fee", Value: 2.0}, {Key: "reason", Value: "dip"}, {Key: "gain", Value: nil}}}},
		{Key: "curve", Value: bson.A{bson.D{{Key: "t", Value: 10.0}, {Key: "value", Value: 11.0}, {Key: "hold", Value: 12.0}}}},
		{Key: "gains", Value: bson.D{{Key: "all", Value: bson.D{{Key: "usd", Value: 13.0}, {Key: "cad", Value: 14.0}}}}}}
	query := `{ holdings { symbol units price currency boughtOn trades { day units money currency given } live { held reason orders { symbol side value reason at } trades { symbol side t price value fee reason gain } curve { t value hold } gains { day { usd cad } all { usd cad } } } } }`
	runMocked(t, "query", []bson.D{found(record), found(live)}, func(mt *mtest.T, s *Store) {
		h := httpapi.New(&graph.Resolver{Owner: s.OwnerHoldings()}, nil, nil, false)
		body, err := json.Marshal(map[string]string{"query": query})
		if err != nil {
			mt.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var got struct {
			Data struct {
				Holdings []struct {
					Symbol   string  `json:"symbol"`
					BoughtOn float64 `json:"boughtOn"`
					Trades   []struct {
						Money float64 `json:"money"`
					} `json:"trades"`
					Live struct {
						Held   float64 `json:"held"`
						Orders []struct {
							Symbol string  `json:"symbol"`
							Value  float64 `json:"value"`
							At     float64 `json:"at"`
						} `json:"orders"`
						Trades []struct {
							Symbol string   `json:"symbol"`
							Fee    float64  `json:"fee"`
							Reason string   `json:"reason"`
							Gain   *float64 `json:"gain"`
						} `json:"trades"`
						Curve []struct {
							Value float64 `json:"value"`
						} `json:"curve"`
						Gains struct {
							Day *struct{} `json:"day"`
							All struct {
								CAD float64 `json:"cad"`
							} `json:"all"`
						} `json:"gains"`
					} `json:"live"`
				} `json:"holdings"`
			} `json:"data"`
			Errors []any `json:"errors"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			mt.Fatal(err)
		}
		if rec.Code != http.StatusOK || len(got.Errors) != 0 || len(got.Data.Holdings) != 1 {
			mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		v := got.Data.Holdings[0]
		if v.Symbol != "NVDA" || v.BoughtOn != day(3) || len(v.Trades) != 1 || v.Trades[0].Money != 100 ||
			v.Live.Held != 1 || len(v.Live.Curve) != 1 || v.Live.Curve[0].Value != 11 ||
			len(v.Live.Orders) != 1 || v.Live.Orders[0].Symbol != "NVDA" || v.Live.Orders[0].Value != 15 || v.Live.Orders[0].At != 16 ||
			len(v.Live.Trades) != 1 || v.Live.Trades[0].Symbol != "NVDA" || v.Live.Trades[0].Fee != 2 || v.Live.Trades[0].Reason != "dip" || v.Live.Trades[0].Gain != nil ||
			v.Live.Gains.Day != nil || v.Live.Gains.All.CAD != 14 {
			mt.Fatalf("unexpected wire data: %s", rec.Body.String())
		}
	})
}

func TestHoldingsDomainUsesOwnerDatabase(t *testing.T) {
	ctx := context.Background()
	ok := mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1})
	for _, tt := range []struct {
		name    string
		replies []bson.D
		call    func(*holdings.Store) error
	}{
		{"list", []bson.D{found(), found()}, func(s *holdings.Store) error { _, err := s.Holdings(ctx); return err }},
		{"set", ledger(found(), found(), 1), func(s *holdings.Store) error {
			_, err := s.SetHolding(ctx, holdings.HoldingInput{Symbol: "NVDA", Units: 1, Price: 2, Currency: "USD"})
			return err
		}},
		{"report", ledger(found(), found(), 1), func(s *holdings.Store) error {
			_, err := s.ImportHoldings(ctx, []*holdings.HoldingInput{{Symbol: "NVDA", Units: 1, Price: 2, Currency: "USD"}}, nil)
			return err
		}},
		{"trades", ledger(found(own("NVDA", 1, "hand")), found(), 1), func(s *holdings.Store) error {
			_, err := s.ImportTrades(ctx, day(1), day(9), []*holdings.AssetTradesInput{{Symbol: "NVDA", Trades: []*holdings.HoldingTradeInput{{Day: day(5), Units: 1, Money: 2, Currency: "USD"}}}})
			return err
		}},
		{"remove", []bson.D{ok, found(), found()}, func(s *holdings.Store) error { _, err := s.RemoveHolding(ctx, "NVDA"); return err }},
		{"symbols", []bson.D{distinct("NVDA")}, func(s *holdings.Store) error { _, err := s.HeldSymbols(ctx); return err }},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
			if err := tt.call(s.HoldingsDomain()); err != nil {
				mt.Fatal(err)
			}
			for _, e := range mt.GetAllStartedEvents() {
				if db := e.Command.Lookup("$db").StringValue(); db != "desk" {
					mt.Fatalf("command %s used database %s", e.CommandName, db)
				}
			}
		})
	}
}

func TestHoldingsAdapterImportTradeFields(t *testing.T) {
	runMocked(t, "trade input", ledger(found(own("NVDA", 1, "hand")), found(), 1), func(mt *mtest.T, s *Store) {
		input := []*model.AssetTradesInput{{Symbol: "NVDA", Trades: []*model.HoldingTradeInput{{
			Day: day(5), Units: -2, Money: 30, Currency: "CAD", Given: true,
		}}}}
		if _, err := s.OwnerHoldings().ImportTrades(context.Background(), day(1), day(9), input); err != nil {
			mt.Fatal(err)
		}
		saved, _ := written(mt)
		var got struct {
			Trades []*model.HoldingTradeInput `bson:"trades"`
		}
		if err := bson.Unmarshal(saved["NVDA"].Lookup("$set").Document(), &got); err != nil {
			mt.Fatal(err)
		}
		if !reflect.DeepEqual(got.Trades, input[0].Trades) {
			mt.Fatalf("trades = %+v, want %+v", got.Trades, input[0].Trades)
		}
	})
}

func TestHoldingsTradeImportDoesNotOverwriteCallerSlice(t *testing.T) {
	record := own("NVDA", 1, "hand",
		bson.E{Key: "trades", Value: bson.A{trade(day(20), 1, 10)}},
		bson.E{Key: "tradesFrom", Value: day(20)},
		bson.E{Key: "tradesUntil", Value: day(20)})
	runMocked(t, "caller slice", ledger(found(record), found(), 1), func(mt *mtest.T, s *Store) {
		sentinel := sent(day(30), 7, 70)
		backing := []*model.HoldingTradeInput{sent(day(5), 1, 10), sentinel}
		input := []*model.AssetTradesInput{{Symbol: "NVDA", Trades: backing[:1]}}
		if _, err := s.OwnerHoldings().ImportTrades(context.Background(), day(1), day(9), input); err != nil {
			mt.Fatal(err)
		}
		if backing[1] != sentinel {
			mt.Fatal("import overwrote the caller's backing slice")
		}
	})
}

func TestHoldingsAdapterGraphQLMutation(t *testing.T) {
	runMocked(t, "set holding", ledger(found(), found(), 1), func(mt *mtest.T, s *Store) {
		h := httpapi.New(&graph.Resolver{Owner: s.OwnerHoldings()}, nil, nil, false)
		query := `mutation { setHolding(holding:{symbol:"NVDA",units:2,price:50,currency:"CAD",paidCad:110,boughtOn:1704240000000}) { symbol } }`
		body, err := json.Marshal(map[string]string{"query": query})
		if err != nil {
			mt.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":{"setHolding":[]}}` {
			mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		saved, _ := written(mt)
		var got model.Holding
		if err := bson.Unmarshal(saved["NVDA"], &got); err != nil {
			mt.Fatal(err)
		}
		if got.Units != 2 || got.Price != 50 || got.Currency != "CAD" || got.PaidCad == nil || *got.PaidCad != 110 ||
			len(got.Trades) != 1 || got.Trades[0].Day != 1704240000000 {
			mt.Fatalf("stored holding = %+v", got)
		}
	})
}

func TestDomainHoldingsGraphQLMutationUsesOwnerDatabase(t *testing.T) {
	runMocked(t, "domain adapter", ledger(found(), found(), 1), func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		h := httpapi.New(&graph.Resolver{Owner: adapter.NewHoldings(s.HoldingsDomain())}, nil, nil, false)
		query := `{"query":"mutation { setHolding(holding:{symbol:\"NVDA\",units:2,price:50,currency:\"CAD\",paidCad:110}) { symbol } }"}`
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(query))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":{"setHolding":[]}}` {
			mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		saved, _ := written(mt)
		var got holdings.Holding
		if err := bson.Unmarshal(saved["NVDA"], &got); err != nil {
			mt.Fatal(err)
		}
		if got.Units != 2 || got.Price != 50 || got.Currency != "CAD" || got.PaidCad == nil || *got.PaidCad != 110 {
			mt.Fatalf("stored holding = %+v", got)
		}
		for _, event := range mt.GetAllStartedEvents() {
			if db := event.Command.Lookup("$db").StringValue(); db != "desk" {
				mt.Fatalf("command %s used database %s", event.CommandName, db)
			}
		}
	})
}

func TestHoldingsGraphQLImportVariables(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		variables map[string]any
		replies   []bson.D
		check     func(*mtest.T, bson.Raw)
	}{
		{
			name:  "report",
			query: `mutation($holdings:[HoldingInput!]!, $asOf:Float) { importHoldings(holdings:$holdings,asOf:$asOf) { symbol } }`,
			variables: map[string]any{
				"holdings": []any{map[string]any{"symbol": "NVDA", "units": 2, "price": 50, "currency": "CAD", "paidCad": 110, "boughtOn": day(3)}},
				"asOf":     nil,
			},
			replies: ledger(found(), found(), 1),
			check: func(mt *mtest.T, raw bson.Raw) {
				var got holdings.Holding
				if err := bson.Unmarshal(raw, &got); err != nil {
					mt.Fatal(err)
				}
				if got.Source != "wealthsimple" || got.PaidCad == nil || *got.PaidCad != 110 || got.BoughtOn() == nil || *got.BoughtOn() != day(3) {
					mt.Fatalf("stored report = %+v", got)
				}
			},
		},
		{
			name:  "trades",
			query: `mutation($from:Float!, $until:Float!, $assets:[AssetTradesInput!]!) { importTrades(from:$from,until:$until,assets:$assets) { symbol } }`,
			variables: map[string]any{
				"from": day(1), "until": day(9),
				"assets": []any{map[string]any{"symbol": "NVDA", "trades": []any{
					map[string]any{"day": day(4), "units": 2, "money": 30, "currency": "USD"},
					map[string]any{"day": day(5), "units": -1, "money": 20, "currency": "CAD", "given": true},
				}}},
			},
			replies: ledger(found(own("NVDA", 1, "hand")), found(), 1),
			check: func(mt *mtest.T, raw bson.Raw) {
				var got struct {
					Trades []*holdings.HoldingTradeInput `bson:"trades"`
				}
				if err := bson.Unmarshal(raw.Lookup("$set").Document(), &got); err != nil {
					mt.Fatal(err)
				}
				want := []*holdings.HoldingTradeInput{
					{Day: day(4), Units: 2, Money: 30, Currency: "USD"},
					{Day: day(5), Units: -1, Money: 20, Currency: "CAD", Given: true},
				}
				if !reflect.DeepEqual(got.Trades, want) {
					mt.Fatalf("stored trades = %+v, want %+v", got.Trades, want)
				}
			},
		},
	}
	for _, tt := range tests {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
			handler := httpapi.New(&graph.Resolver{Owner: s.OwnerHoldings()}, nil, nil, false)
			body, err := json.Marshal(map[string]any{"query": tt.query, "variables": tt.variables})
			if err != nil {
				mt.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var response struct {
				Errors []any `json:"errors"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || rec.Code != http.StatusOK || len(response.Errors) != 0 {
				mt.Fatalf("status %d: %s (decode error %v)", rec.Code, rec.Body.String(), err)
			}
			saved, _ := written(mt)
			raw, ok := saved["NVDA"]
			if !ok {
				mt.Fatalf("holding not written: %s", rec.Body.String())
			}
			tt.check(mt, raw)
			for _, event := range mt.GetAllStartedEvents() {
				if db := event.Command.Lookup("$db").StringValue(); db != "desk" {
					mt.Fatalf("command %s used database %s", event.CommandName, db)
				}
			}
		})
	}
}
