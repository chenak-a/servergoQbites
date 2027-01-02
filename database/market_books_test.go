package database

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"github.com/chenak/hackernews/marketbook"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.BookReader = (*marketbook.Store)(nil)
var _ graph.BookReader = (*MarketStore)(nil)
var _ graph.BookReader = (*Store)(nil)

func TestMarketBooksGraphQLContract(t *testing.T) {
	tests := []struct {
		name, query, want, collection, symbol string
		reply                                 bson.D
	}{
		{
			name:       "order",
			query:      `{ orderBook(name:"BTCUSDT") { name status stale bids { price total } asks { price } } }`,
			want:       `{"data":{"orderBook":{"name":"BTCUSDT","status":"stopped","stale":true,"bids":[{"price":100,"total":2}],"asks":[]}}}`,
			collection: "orderbook_live", symbol: "BTCUSDT", reply: bookDoc("stopped", time.Now()),
		},
		{
			name:       "trade",
			query:      `{ tradeBook(name:"AAPL") { name last ranges { days groups { rows { price shares } } } minutes { t } } }`,
			want:       `{"data":{"tradeBook":{"name":"AAPL","last":342.5,"ranges":[{"days":5,"groups":[{"rows":[{"price":342.5,"shares":1200}]}]}],"minutes":[]}}}`,
			collection: "tradebook_live", symbol: "AAPL",
			reply: found(bson.D{{Key: "_id", Value: "AAPL"}, {Key: "last", Value: 342.5},
				{Key: "ranges", Value: bson.A{bson.D{{Key: "days", Value: 5}, {Key: "groups", Value: bson.A{
					bson.D{{Key: "rows", Value: bson.A{bson.D{{Key: "price", Value: 342.5}, {Key: "shares", Value: 1200}}}}},
				}}}}}}),
		},
	}
	for _, tt := range tests {
		for _, independent := range []bool{false, true} {
			name := tt.name + "/legacy"
			if independent {
				name = tt.name + "/independent"
			}
			runMocked(t, name, []bson.D{tt.reply}, func(mt *mtest.T, s *Store) {
				s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
				root := graph.WithBooks(&graph.Resolver{Market: s.MarketData()}, nil)
				if independent {
					root = graph.WithBooks(&graph.Resolver{}, s.MarketBooks())
				}
				body, err := json.Marshal(map[string]string{"query": tt.query})
				if err != nil {
					mt.Fatal(err)
				}
				req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				httpapi.New(root, nil, nil, false).ServeHTTP(rec, req)
				if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != tt.want {
					mt.Fatalf("status %d: %s", rec.Code, rec.Body.String())
				}
				events := mt.GetAllStartedEvents()
				if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
					events[0].Command.Lookup("find").StringValue() != tt.collection ||
					events[0].Command.Lookup("filter", "_id").StringValue() != tt.symbol {
					mt.Fatalf("unexpected database reads: %v", events)
				}
			})
		}
	}
}

func TestMarketBooksGraphQLMissingAndError(t *testing.T) {
	for _, tt := range []struct {
		name, query, want, message string
		replies                    []bson.D
		reads                      int
	}{
		{"missing order", `{ orderBook(name:"BTCUSDT") { name } }`, `{"data":{"orderBook":null}}`, "", []bson.D{found()}, 1},
		{"missing trade", `{ tradeBook(name:"AAPL") { name } }`, `{"data":{"tradeBook":null}}`, "", []bson.D{found()}, 1},
		{"wrong instruments", `{ orderBook(name:"AAPL") { name } tradeBook(name:"BTCUSDT") { name } }`, `{"data":{"orderBook":null,"tradeBook":null}}`, "", nil, 0},
		{"order error", `{ orderBook(name:"BTCUSDT") { name } }`, "", "denied", []bson.D{mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"})}, 1},
		{"trade error", `{ tradeBook(name:"AAPL") { name } }`, "", "denied", []bson.D{mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"})}, 1},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			body, err := json.Marshal(map[string]string{"query": tt.query})
			if err != nil {
				mt.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			httpapi.New(graph.WithBooks(&graph.Resolver{}, s.MarketBooks()), nil, nil, false).ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || (tt.message == "" && strings.TrimSpace(rec.Body.String()) != tt.want) ||
				(tt.message != "" && (!strings.Contains(rec.Body.String(), tt.message) || !strings.Contains(rec.Body.String(), `"errors"`))) ||
				len(mt.GetAllStartedEvents()) != tt.reads {
				mt.Fatalf("status %d: %s; reads: %d", rec.Code, rec.Body.String(), len(mt.GetAllStartedEvents()))
			}
		})
	}
}
