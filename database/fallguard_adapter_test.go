package database

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"github.com/chenak/hackernews/market"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.GuardReader = (*GuardStore)(nil)
var _ graph.GuardReader = (*Store)(nil)

var _ graph.GuardReader = (*fallguard.Store)(nil)
var _ graph.GuardRuleReader = (*fallguard.RuleStore)(nil)
var _ graph.RateReader = (*exchangerates.Store)(nil)
var _ graph.RateReader = (*Store)(nil)

func TestGuardAdapterGraphQLWire(t *testing.T) {
	record := bson.D{{Key: "updatedAt", Value: time.Now().UnixMilli()}, {Key: "positions", Value: bson.A{
		bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "gain", Value: nil}, {Key: "dip", Value: bson.D{{Key: "value", Value: 12.0}}}},
	}}, {Key: "orders", Value: bson.A{bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "value", Value: 15.0}}}},
		{Key: "trades", Value: bson.A{
			bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "fee", Value: 2.0}, {Key: "gain", Value: nil}},
			bson.D{{Key: "symbol", Value: "BTCUSDT"}, {Key: "fee", Value: 3.0}, {Key: "gain", Value: 0.25}},
		}},
		{Key: "lines", Value: bson.D{{Key: "bitcoin", Value: bson.D{{Key: "sellAt", Value: 42.0}}}}}, {Key: "usdcad", Value: nil}}
	runMocked(t, "account wire", []bson.D{accounts(1), found(record)}, func(mt *mtest.T, s *Store) {
		h := httpapi.New(&graph.Resolver{Guard: s.GuardData()}, nil, nil, false)
		body, err := json.Marshal(map[string]string{"query": `{ guardAccount { own stale positions { symbol gain dip { value } } orders { symbol value } trades { symbol fee gain } lines { bitcoin { sellAt } } usdcad } }`})
		if err != nil {
			mt.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		want := `{"data":{"guardAccount":{"own":true,"stale":false,"positions":[{"symbol":"NVDA","gain":null,"dip":{"value":12}}],"orders":[{"symbol":"NVDA","value":15}],"trades":[{"symbol":"NVDA","fee":2,"gain":null},{"symbol":"BTCUSDT","fee":3,"gain":0.25}],"lines":{"bitcoin":{"sellAt":42}},"usdcad":null}}}`
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
			mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
	})
}

func TestIndependentGuardAndRatesGraphQL(t *testing.T) {
	account := bson.D{{Key: "orders", Value: bson.A{bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "value", Value: 15.0}}}}}
	rates := bson.D{{Key: "day", Value: bson.A{dayMs}}, {Key: "close", Value: bson.A{1.25}}}
	runMocked(t, "independent guard and rates", []bson.D{accounts(1), found(account), found(rates)}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		root := graph.WithRates(graph.WithGuardRules(&graph.Resolver{}, s.GuardRules()), s.ExchangeRates())
		handler := httpapi.New(root, nil, nil, false)
		for _, tt := range []struct {
			query string
			want  string
		}{
			{`{"query":"{ guardAccount { own orders { symbol value } } }"}`, `{"data":{"guardAccount":{"own":true,"orders":[{"symbol":"NVDA","value":15}]}}}`},
			{`{"query":"{ dollarRates { t cad } }"}`, `{"data":{"dollarRates":{"t":[8.64e+07],"cad":[1.25]}}}`},
		} {
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(tt.query))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != tt.want {
				mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 3 || events[0].Command.Lookup("$db").StringValue() != "desk" ||
			events[1].Command.Lookup("$db").StringValue() != "desk" ||
			events[2].Command.Lookup("$db").StringValue() != "market" ||
			events[2].Command.Lookup("find").StringValue() != "rule_inputs" {
			mt.Fatalf("unexpected commands: %v", events)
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

func TestGuardRegistryPreservesMarketNotFoundSentinel(t *testing.T) {
	original := market.ErrNotFound
	market.ErrNotFound = errors.New("replacement")
	defer func() { market.ErrNotFound = original }()

	runMocked(t, "unknown symbol", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		_, err := s.FallGuardDomain().FallGuard(context.Background(), "UNKNOWN")
		if !errors.Is(err, market.ErrNotFound) || err.Error() != `asset "UNKNOWN": replacement` {
			mt.Fatalf("error = %v", err)
		}
	})
}

func TestGuardRegistryValidationUsesOnlyMarketDatabase(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	for _, tt := range []struct {
		name    string
		replies []bson.D
		calls   int
		wantErr bool
	}{
		{"valid symbol", []bson.D{btc, found()}, 2, false},
		{"registry failure", []bson.D{failure}, 1, true},
		{"invalid registry document", []bson.D{found(bson.D{{Key: "projection", Value: "invalid"}})}, 1, true},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
			_, err := s.FallGuardDomain().FallGuard(context.Background(), "BTCUSDT")
			if (err != nil) != tt.wantErr || errors.Is(err, ErrNotFound) {
				mt.Fatalf("error = %v, want error = %t", err, tt.wantErr)
			}
			events := mt.GetAllStartedEvents()
			if len(events) != tt.calls || events[0].Command.Lookup("$db").StringValue() != "market" ||
				events[0].Command.Lookup("find").StringValue() != "datastore" {
				mt.Fatalf("unexpected commands: %v", events)
			}
			if tt.calls == 2 && (events[1].Command.Lookup("$db").StringValue() != "market" ||
				events[1].Command.Lookup("find").StringValue() != "guard_panels") {
				mt.Fatalf("unexpected panel command: %v", events[1])
			}
		})
	}
}

func TestDollarRatesGraphQLWire(t *testing.T) {
	for _, independent := range []bool{false, true} {
		name := "legacy"
		if independent {
			name = "independent"
		}
		runMocked(t, name, []bson.D{found(bson.D{
			{Key: "day", Value: bson.A{dayMs, 2 * dayMs, 4 * dayMs}},
			{Key: "close", Value: bson.A{1.1, 1.2, 1.4}},
		})}, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
			var root = graph.WithRates(&graph.Resolver{Guard: s.FallGuardDomain()}, nil)
			if independent {
				root = graph.WithRates(&graph.Resolver{}, s.ExchangeRates())
			}
			h := httpapi.New(root, nil, nil, false)
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ dollarRates(since: 259200000) { t cad } }"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			want := `{"data":{"dollarRates":{"t":[1.728e+08,3.456e+08],"cad":[1.2,1.4]}}}`
			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
				mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			events := mt.GetAllStartedEvents()
			if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" {
				mt.Fatalf("unexpected database reads: %v", events)
			}
		})
	}
}

func TestIndependentRatesGraphQLMissingAndError(t *testing.T) {
	for _, tt := range []struct {
		name        string
		reply       bson.D
		wantMessage string
	}{
		{name: "missing", reply: found()},
		{name: "error", reply: mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}), wantMessage: "denied"},
	} {
		runMocked(t, tt.name, []bson.D{tt.reply}, func(mt *mtest.T, s *Store) {
			root := graph.WithRates(&graph.Resolver{}, s.ExchangeRates())
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ dollarRates { t cad } }"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			httpapi.New(root, nil, nil, false).ServeHTTP(rec, req)
			var result struct {
				Data struct {
					DollarRates *json.RawMessage `json:"dollarRates"`
				} `json:"data"`
				Errors []struct {
					Message string `json:"message"`
				} `json:"errors"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				mt.Fatal(err)
			}
			if rec.Code != http.StatusOK || result.Data.DollarRates != nil ||
				(tt.wantMessage == "" && len(result.Errors) != 0) ||
				(tt.wantMessage != "" && (len(result.Errors) != 1 || !strings.Contains(result.Errors[0].Message, tt.wantMessage))) {
				mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}
