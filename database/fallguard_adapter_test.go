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

	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/internal/httpapi"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var _ graph.GuardReader = (*GuardStore)(nil)
var _ graph.GuardReader = (*Store)(nil)

var _ graph.GuardReader = (*fallguard.Store)(nil)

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

func TestGuardAdapterPropagatesRegistryError(t *testing.T) {
	runMocked(t, "unknown symbol", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		got, err := s.GuardData().FallGuard(context.Background(), "UNKNOWN")
		if got != nil || !errors.Is(err, ErrNotFound) {
			mt.Fatalf("panel = %v, error = %v", got, err)
		}
	})
}
