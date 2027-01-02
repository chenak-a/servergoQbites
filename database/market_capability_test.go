package database

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"github.com/chenak/hackernews/market"
	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.MarketReader = (*MarketStore)(nil)
var _ graph.MarketReader = (*Store)(nil)
var _ graph.CandleReader = (*CandleStore)(nil)
var _ graph.SymbolReader = (*symbolregistry.Store)(nil)

func TestMarketCandlesPropagatesRegistryErrors(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	for _, tt := range []struct {
		name     string
		reply    bson.D
		notFound bool
	}{
		{"missing asset", found(), true},
		{"database failure", failure, false},
	} {
		runMocked(t, tt.name, []bson.D{tt.reply}, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), nil
			_, err := s.MarketCandles().CryptoMeta(context.Background(), "UNKNOWN")
			if err == nil || errors.Is(err, ErrNotFound) != tt.notFound {
				mt.Fatalf("error = %v, want not-found = %v", err, tt.notFound)
			}

			events := mt.GetAllStartedEvents()
			if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" {
				mt.Fatalf("commands = %v", events)
			}
		})
	}
}

func TestCandleCompatibilityUsesCurrentMarketSentinel(t *testing.T) {
	old := market.ErrNotFound
	market.ErrNotFound = errors.New("replacement")
	defer func() { market.ErrNotFound = old }()
	for _, legacy := range []bool{false, true} {
		runMocked(t, fmt.Sprintf("legacy=%t", legacy), []bson.D{found()}, func(mt *mtest.T, s *Store) {
			var err error
			if legacy {
				_, err = s.MarketDomain().CryptoMeta(context.Background(), "UNKNOWN")
			} else {
				_, err = s.MarketCandles().CryptoMeta(context.Background(), "UNKNOWN")
			}
			if !errors.Is(err, market.ErrNotFound) || err.Error() != `asset "UNKNOWN": replacement` {
				mt.Fatalf("error = %v", err)
			}
		})
	}
}

func TestAssetRegistryLookupUsesMarketDatabaseOnly(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		runMocked(t, fmt.Sprintf("legacy=%t", legacy), []bson.D{btc}, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), nil
			reader := s.Assets().Asset
			if legacy {
				reader = s.Symbols().Asset
			}
			asset, err := reader(context.Background(), "BTCUSDT")
			if err != nil || asset.TimeFrame.CandleColl != "btc_candles" || asset.TimeFrame.BotColl != "btc_bot" {
				mt.Fatalf("asset = %+v, error = %v", asset, err)
			}
			events := mt.GetAllStartedEvents()
			if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
				events[0].Command.Lookup("find").StringValue() != "datastore" {
				mt.Fatalf("unexpected commands: %v", events)
			}
		})
	}
}

func TestMarketSymbolsAcrossDatabases(t *testing.T) {
	runMocked(t, "held IDs filter the registry", []bson.D{
		distinct("BTCUSDT", "AAPL", 42),
		distinct("BTCUSDT", "AAPL"),
	}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		crypto, stocks, err := s.MarketData().ListSymbols(context.Background())
		if err != nil || !slices.Equal(crypto, []string{"BTCUSDT"}) || !slices.Equal(stocks, []string{"AAPL"}) {
			mt.Fatalf("crypto = %v, stocks = %v, error = %v", crypto, stocks, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].Command.Lookup("$db").StringValue() != "desk" ||
			events[0].Command.Lookup("distinct").StringValue() != "holdings" ||
			events[1].Command.Lookup("$db").StringValue() != "market" ||
			events[1].Command.Lookup("distinct").StringValue() != "datastore" {
			mt.Fatalf("unexpected commands: %v", events)
		}
		values, err := events[1].Command.Lookup("query", "name", "$in").Array().Values()
		if err != nil || len(values) != 2 || values[0].StringValue() != "BTCUSDT" ||
			values[1].StringValue() != "AAPL" {
			mt.Fatalf("held IDs in registry filter = %v, error = %v", values, err)
		}
	})
}

func TestMarketSymbolsKeepsNonemptyInvalidHoldingsFiltered(t *testing.T) {
	runMocked(t, "non-string held IDs", []bson.D{distinct(42), distinct()}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		crypto, stocks, err := s.MarketData().ListSymbols(context.Background())
		if err != nil || len(crypto) != 0 || len(stocks) != 0 {
			mt.Fatalf("crypto = %v, stocks = %v, error = %v", crypto, stocks, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 {
			mt.Fatalf("commands = %d, want 2", len(events))
		}
		filter, err := events[1].Command.Lookup("query", "name", "$in").Array().Values()
		if err != nil || len(filter) != 0 {
			mt.Fatalf("invalid-ID filter = %v, error = %v; want an empty $in filter", filter, err)
		}
	})
}

func TestMarketSymbolsPropagatesOwnerAndMarketFailures(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	for _, tt := range []struct {
		name    string
		replies []bson.D
		calls   int
	}{
		{"owner denied", []bson.D{failure}, 1},
		{"market denied", []bson.D{distinct("BTCUSDT"), failure}, 2},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			_, _, err := s.MarketData().ListSymbols(context.Background())
			if err == nil || errors.Is(err, ErrNotFound) || len(mt.GetAllStartedEvents()) != tt.calls {
				mt.Fatalf("error = %v, command count = %d", err, len(mt.GetAllStartedEvents()))
			}
		})
	}
}

func TestMarketCapabilityGraphQLSymbols(t *testing.T) {
	runMocked(t, "public query with no holdings", []bson.D{distinct(), distinct("BTCUSDT")}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		h := httpapi.New(&graph.Resolver{Market: s.MarketData()}, nil, nil, false)
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ symbols { crypto stocks } }"}`))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		h.ServeHTTP(response, req)
		if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"data":{"symbols":{"crypto":["BTCUSDT"],"stocks":[]}}}` {
			mt.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
		}
		if events := mt.GetAllStartedEvents(); len(events) != 2 ||
			!events[1].Command.Lookup("query", "name").IsZero() {
			mt.Fatalf("empty holdings should not filter the registry: %v", events)
		}
	})
}

func TestIndependentSymbolsGraphQL(t *testing.T) {
	runMocked(t, "independent symbols with invalid holdings", []bson.D{distinct(42), distinct()}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		root := graph.WithSymbols(&graph.Resolver{}, s.Symbols())
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ symbols { crypto stocks } }"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		httpapi.New(root, nil, nil, false).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":{"symbols":{"crypto":[],"stocks":[]}}}` {
			mt.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].Command.Lookup("$db").StringValue() != "desk" ||
			events[1].Command.Lookup("$db").StringValue() != "market" {
			mt.Fatalf("commands = %v", events)
		}
		filter, err := events[1].Command.Lookup("query", "name", "$in").Array().Values()
		if err != nil || len(filter) != 0 {
			mt.Fatalf("filter = %v, error = %v", filter, err)
		}
	})
}

func TestIndependentSymbolsFiltersAndSorts(t *testing.T) {
	runMocked(t, "held names", []bson.D{
		distinct("TSLA", "BTCUSDT", "AAPL", "ETHUSDT"),
		distinct("TSLA", "", "ETHUSDT", 42, "AAPL", "BTCUSDT"),
	}, func(mt *mtest.T, s *Store) {
		s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
		crypto, stocks, err := s.Symbols().ListSymbols(context.Background())
		if err != nil || !slices.Equal(crypto, []string{"BTCUSDT", "ETHUSDT"}) ||
			!slices.Equal(stocks, []string{"AAPL", "TSLA"}) {
			mt.Fatalf("crypto = %v, stocks = %v, error = %v", crypto, stocks, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].Command.Lookup("$db").StringValue() != "desk" ||
			events[1].Command.Lookup("$db").StringValue() != "market" {
			mt.Fatalf("commands = %v", events)
		}
		filter, err := events[1].Command.Lookup("query", "name", "$in").Array().Values()
		if err != nil || len(filter) != 4 || filter[0].StringValue() != "TSLA" || filter[1].StringValue() != "BTCUSDT" {
			mt.Fatalf("filter = %v, error = %v", filter, err)
		}
	})
}

func TestIndependentSymbolsPropagatesFailures(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	for _, tt := range []struct {
		name    string
		replies []bson.D
		calls   int
	}{
		{"owner denied", []bson.D{failure}, 1},
		{"market denied", []bson.D{distinct("BTCUSDT"), failure}, 2},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			_, _, err := s.Symbols().ListSymbols(context.Background())
			if err == nil || len(mt.GetAllStartedEvents()) != tt.calls {
				mt.Fatalf("error = %v, commands = %d", err, len(mt.GetAllStartedEvents()))
			}
		})
	}
}
