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
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
	"github.com/chenak/hackernews/internal/httpapi"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.HoldingStore = (*HoldingsStore)(nil)
var _ graph.HoldingStore = (*Store)(nil)

func TestHoldingsAdapterPreservesStoredAndLiveFields(t *testing.T) {
	n := 42.0
	live := &holdings.HoldingLive{
		Symbol: "NVDA", AddedAt: 1, UpdatedAt: 2, StartedAt: 3, StartPrice: 4,
		Held: 5, Paid: 6, Price: 7, PriceAt: 8, Value: 9, Hold: 10, Part: 11,
		Joined: true, KeepUntil: &n, Since: 12, Reason: "rule", RulePart: 13, RuleSince: &n,
		Orders: []*holdings.GuardOrder{{Symbol: "NVDA", Side: "buy", Value: 14, Reason: "r", At: 15}, nil},
		Trades: []*holdings.GuardTrade{{Symbol: "NVDA", Side: "sell", T: 16, Price: 17, Value: 18, Fee: 19, Reason: "r", Gain: &n}, nil},
		Curve:  []*holdings.HoldingPoint{{T: 20, Value: 21, Hold: 22}, nil},
		Bought: &holdings.Bought{Days: []float64{23}, Before: &n, Complete: true},
		Gains:  &holdings.HoldingGains{Day: &holdings.Money{Usd: 24, Cad: 25}, All: &holdings.Money{Usd: 26, Cad: 27}},
	}
	in := &holdings.Holding{Symbol: "NVDA", Units: 28, Taken: 29, Price: 30, Currency: "USD",
		PaidCad: &n, Source: "hand", AddedAt: 1, UnitsAt: 31, TradesFrom: &n, TradesUntil: &n,
		Trades: []*holdings.HoldingTradeInput{{Day: 32, Units: 33, Money: 34, Currency: "CAD", Given: true}, nil}, Live: live}
	out, err := adaptHoldings([]*holdings.Holding{in, nil}, nil)
	if err != nil || len(out) != 2 || out[1] != nil {
		t.Fatalf("adapt = %#v, %v", out, err)
	}
	// BSON compares all stored fields, including those hidden from GraphQL.
	for _, pair := range [][2]any{{in, out[0]}, {live, out[0].Live}} {
		a, err := bson.Marshal(pair[0])
		if err != nil {
			t.Fatal(err)
		}
		b, err := bson.Marshal(pair[1])
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatalf("BSON differs: %v / %v (err %v)", bson.Raw(a), bson.Raw(b), err)
		}
	}
	if out[0].Live.Symbol != live.Symbol || out[0].Live.AddedAt != live.AddedAt {
		t.Fatal("live identity was lost")
	}
	if got, err := adaptHoldings(nil, nil); err != nil || got != nil {
		t.Fatalf("nil list = %v, %v", got, err)
	}
	if got, err := adaptHoldings([]*holdings.Holding{}, nil); err != nil || got == nil {
		t.Fatalf("empty list = %v, %v", got, err)
	}
	failure := errors.New("owner unavailable")
	if got, err := adaptHoldings([]*holdings.Holding{in}, failure); got != nil || !errors.Is(err, failure) {
		t.Fatalf("failure = %v, %v", got, err)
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

func TestHoldingInputConversion(t *testing.T) {
	paid, day := 42.0, 100.0
	in := model.HoldingInput{Symbol: "AAPL", Units: 2, Price: 3, Currency: "CAD", PaidCad: &paid, BoughtOn: &day}
	want := holdings.HoldingInput{Symbol: "AAPL", Units: 2, Price: 3, Currency: "CAD", PaidCad: &paid, BoughtOn: &day}
	if got := holdingInput(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("input = %+v, want %+v", got, want)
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
