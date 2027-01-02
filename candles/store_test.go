package candles

import (
	"context"
	"errors"
	"testing"

	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

type registryFunc func(context.Context, string) (symbolregistry.Asset, error)

func (f registryFunc) Asset(ctx context.Context, name string) (symbolregistry.Asset, error) {
	return f(ctx, name)
}

func TestStoreUsesSuppliedRegistry(t *testing.T) {
	registry := registryFunc(func(_ context.Context, name string) (symbolregistry.Asset, error) {
		if name != "BTCUSDT" {
			t.Fatalf("registry name = %q", name)
		}
		return symbolregistry.Asset{Name: name, Projection: 12, TimeFrame: symbolregistry.TimeFrame{Label: "4h"}}, nil
	})
	got, err := NewStore(nil, registry).CryptoMeta(context.Background(), "BTCUSDT")
	if err != nil || got == nil || got.Name != "BTCUSDT" || got.Timeframe != "4h" || got.Projection != 12 {
		t.Fatalf("metadata = %+v, error = %v", got, err)
	}
}

func TestStorePropagatesRegistryFailures(t *testing.T) {
	for _, failure := range []error{mongo.ErrNoDocuments, errors.New("registry unavailable")} {
		store := NewStore(nil, registryFunc(func(context.Context, string) (symbolregistry.Asset, error) {
			return symbolregistry.Asset{}, failure
		}))
		if _, err := store.Candles(context.Background(), "missing", nil, 1); !errors.Is(err, failure) {
			t.Fatalf("error = %v, want %v", err, failure)
		}
	}
}

func TestStoreReadsRoutedCandles(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("paged data", func(mt *mtest.T) {
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, "market.bars", mtest.FirstBatch, bson.D{{Key: "Open time", Value: 1.0}}),
			mtest.CreateCursorResponse(0, "market.bars", mtest.FirstBatch, bson.D{{Key: "Open time", Value: 3.0}}, bson.D{{Key: "Open time", Value: 2.0}}),
		)
		registry := registryFunc(func(context.Context, string) (symbolregistry.Asset, error) {
			return symbolregistry.Asset{TimeFrame: symbolregistry.TimeFrame{CandleColl: "bars"}}, nil
		})
		before := 4.0
		page, err := NewStore(mt.DB, registry).Candles(context.Background(), "BTCUSDT", &before, 2)
		if err != nil || page == nil || len(page.Candles) != 2 || page.Candles[0].OpenTime != 2 ||
			page.Candles[1].OpenTime != 3 || !page.HasMore || page.Earliest != 1 {
			mt.Fatalf("page = %+v, error = %v", page, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[1].Command.Lookup("find").StringValue() != "bars" ||
			events[1].Command.Lookup("filter", "Open time", "$lt").Double() != before ||
			events[1].Command.Lookup("limit").AsInt64() != 2 {
			mt.Fatalf("unexpected commands: %v", events)
		}
	})
}
