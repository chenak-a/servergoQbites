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
	"time"

	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.GuardReader = (*GuardStore)(nil)
var _ graph.GuardReader = (*Store)(nil)

func TestGuardAdapterPreservesAllFields(t *testing.T) {
	n := 42.0
	trade := &fallguard.GuardTrade{Symbol: "NVDA", Side: "sell", T: 1, Price: 2, Value: 3, Fee: 4, Reason: "rule", Gain: &n}
	panel := &fallguard.GuardPanel{UpdatedAt: 1, Start: 2, Fee: 3, T: []float64{4}, Equity: []float64{5},
		Hold: []float64{6}, HoldUnits: &n, Part: []float64{7}, Drop: 8, HoldDrop: 9,
		Trades: []*fallguard.GuardTrade{trade, nil}, Since: &n, Reason: "r", KeepUntil: &n, InBadYear: true}
	account := &fallguard.GuardAccount{Own: true, StartedAt: 1, UpdatedAt: 2, Stale: true, Fee: 3,
		Start: 4, Equity: 5, Hold: 6, Cash: 7, Fees: 8, Drop: 9, HoldDrop: 10,
		Positions: []*fallguard.GuardPosition{{Symbol: "NVDA", Units: 11, Price: 12, PriceAt: 13,
			Value: 14, Paid: 15, Gain: &n, Share: 16, Part: 17, Waiting: 18, Since: &n,
			Reason: "r", KeepUntil: &n, Dip: &fallguard.GuardDip{Value: 19, Paid: 20, Price: 21, Since: 22, Until: 23}, Joined: true}, nil},
		Orders:   []*fallguard.GuardOrder{{Symbol: "NVDA", Side: "buy", Value: 24, Reason: "r", At: 25}, nil},
		Trades:   []*fallguard.GuardTrade{trade, nil},
		Lines:    &fallguard.GuardLines{Bitcoin: &fallguard.GuardLine{Price: 26, Close: 27, ClosedOn: 28, Level: 29, SellAt: 30, BuyAt: 31, Out: true, Since: 32}},
		Next:     &fallguard.GuardNext{Coins: 33, Stocks: 34, Month: 35, UsOpen: true, UsCloses: 36, CoinsDecided: 37, StocksDecided: 38},
		BadYears: []*fallguard.GuardPeriod{{From: 39, Until: 40}, nil}, InBadYear: true, Usdcad: &n}
	past := &fallguard.GuardPast{T: []float64{1}, Equity: []float64{2}, Hold: []float64{3},
		Drop: 4, HoldDrop: 5, Trades: []*fallguard.GuardTrade{trade, nil},
		Lines: &fallguard.GuardLinesPast{Bitcoin: &fallguard.GuardLinePast{T: []float64{6}, Close: []float64{7}, Level: []float64{8}}}}
	for _, pair := range [][2]any{{panel, guardPanel(panel)}, {account, guardAccount(account)}, {past, guardPast(past)}} {
		a, err := json.Marshal(pair[0])
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(pair[1])
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatalf("JSON differs:\n%s\n%s\n%v", a, b, err)
		}
		a, err = bson.Marshal(pair[0])
		if err != nil {
			t.Fatal(err)
		}
		b, err = bson.Marshal(pair[1])
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatalf("BSON differs:\n%v\n%v\n%v", bson.Raw(a), bson.Raw(b), err)
		}
	}
	if guardPanel(nil) != nil || guardAccount(nil) != nil || guardPast(nil) != nil || guardTrade(nil) != nil {
		t.Fatal("nil object became non-nil")
	}
	if got := guardPanel(&fallguard.GuardPanel{Trades: []*fallguard.GuardTrade{}}); got.Trades == nil {
		t.Fatal("empty trades became nil")
	}
	if got := guardAccount(&fallguard.GuardAccount{}); got.Positions != nil || got.Trades != nil || got.Lines != nil {
		t.Fatal("nil account fields became non-nil")
	}
}

func TestGuardAdapterGraphQLWire(t *testing.T) {
	record := bson.D{{Key: "updatedAt", Value: time.Now().UnixMilli()}, {Key: "positions", Value: bson.A{
		bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "gain", Value: nil}, {Key: "dip", Value: bson.D{{Key: "value", Value: 12.0}}}},
	}}, {Key: "lines", Value: bson.D{{Key: "bitcoin", Value: bson.D{{Key: "sellAt", Value: 42.0}}}}}, {Key: "usdcad", Value: nil}}
	runMocked(t, "account wire", []bson.D{accounts(1), found(record)}, func(mt *mtest.T, s *Store) {
		h := httpapi.New(&graph.Resolver{Guard: s.GuardData()}, nil, nil, false)
		body, err := json.Marshal(map[string]string{"query": `{ guardAccount { own stale positions { symbol gain dip { value } } lines { bitcoin { sellAt } } usdcad } }`})
		if err != nil {
			mt.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		want := `{"data":{"guardAccount":{"own":true,"stale":false,"positions":[{"symbol":"NVDA","gain":null,"dip":{"value":12}}],"lines":{"bitcoin":{"sellAt":42}},"usdcad":null}}}`
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
	})
}

func TestGuardAdapterPropagatesRegistryError(t *testing.T) {
	runMocked(t, "unknown symbol", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		got, err := s.GuardData().FallGuard(context.Background(), "UNKNOWN")
		if got != nil || !errors.Is(err, ErrNotFound) {
			mt.Fatalf("panel = %v, error = %v", got, err)
		}
	})
}
