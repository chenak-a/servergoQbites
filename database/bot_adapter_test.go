package database

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestIndependentBotGraphQLReadsRegistryAndBotOnly(t *testing.T) {
	runMocked(t, "independent bot query", []bson.D{
		found(bson.D{{Key: "name", Value: "BTCUSDT"}, {Key: "TimeFrame", Value: bson.D{{Key: "botid", Value: "btc_bot"}}}}),
		found(bson.D{{Key: "_key", Value: "bot"}, {Key: "stance", Value: "RISK_ON"}, {Key: "t", Value: bson.A{int64(123)}}}),
	}, func(mt *mtest.T, s *Store) {
		s.market = mt.Client.Database("market")
		root := graph.WithBots(&graph.Resolver{}, s.BotData())
		req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ bot(name:\"BTCUSDT\") { stance t } }"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		httpapi.New(root, nil, nil, false).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":{"bot":{"stance":"RISK_ON","t":[123]}}}` {
			mt.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].Command.Lookup("find").StringValue() != "datastore" ||
			events[1].Command.Lookup("find").StringValue() != "btc_bot" {
			mt.Fatalf("bot query touched unexpected collections: %v", events)
		}
	})
}

func TestBotCompatibilityAdapterPreservesMissingAssetError(t *testing.T) {
	missingAsset := mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch)
	runMocked(t, "missing asset", []bson.D{missingAsset, missingAsset}, func(mt *mtest.T, s *Store) {
		s.market = mt.Client.Database("market")
		for name, call := range map[string]func() error{
			"legacy market": func() error {
				_, err := s.Bot(context.Background(), "missing")
				return err
			},
			"independent GraphQL": func() error {
				_, err := s.BotData().Bot(context.Background(), "missing")
				return err
			},
		} {
			err := call()
			if !errors.Is(err, ErrNotFound) || err.Error() != `asset "missing": not found` {
				mt.Fatalf("%s error = %v", name, err)
			}
		}
		if len(mt.GetAllStartedEvents()) != 2 {
			mt.Fatalf("registry lookups = %d, want one per compatibility adapter", len(mt.GetAllStartedEvents()))
		}
	})
}

func TestBotDomainKeepsRawRegistryError(t *testing.T) {
	runMocked(t, "raw missing asset", []bson.D{mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch)}, func(mt *mtest.T, s *Store) {
		s.market = mt.Client.Database("market")
		got, err := s.BotDomain().Bot(context.Background(), "missing")
		if got != nil || !errors.Is(err, mongo.ErrNoDocuments) {
			mt.Fatalf("bot = %+v, error = %v", got, err)
		}
	})
}
