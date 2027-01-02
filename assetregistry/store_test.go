package assetregistry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/chenak/hackernews/assetregistry"
	"github.com/chenak/hackernews/bot"
	"github.com/chenak/hackernews/candles"
	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

var (
	_ bot.Registry     = (*assetregistry.Store)(nil)
	_ candles.Registry = (*assetregistry.Store)(nil)
	_ bot.Registry     = (*symbolregistry.Store)(nil)
	_ candles.Registry = (*symbolregistry.Store)(nil)
)

func TestAssetLookupUsesMarketRegistry(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("routing and metadata", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch, bson.D{
			{Key: "name", Value: "BTCUSDT"}, {Key: "projection", Value: 12.5},
			{Key: "TimeFrame", Value: bson.D{{Key: "heur", Value: "4h"}, {Key: "dataid", Value: "candles"}, {Key: "botid", Value: "bot"}}},
			{Key: "gainlose", Value: bson.D{{Key: "24h", Value: 1.0}, {Key: "1w", Value: 2.0}, {Key: "1M", Value: 3.0}}},
		}))
		got, err := assetregistry.NewStore(mt.Client.Database("market")).Asset(context.Background(), "BTCUSDT")
		// Existing callers can use the original registry names without conversion.
		want := symbolregistry.Asset{Name: "BTCUSDT", Projection: 12.5,
			TimeFrame: symbolregistry.TimeFrame{Label: "4h", CandleColl: "candles", BotColl: "bot"},
			GainLose:  symbolregistry.GainLose{Day: 1, Week: 2, Month: 3}}
		if err != nil || got != want {
			mt.Fatalf("asset = %+v, error = %v", got, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
			events[0].Command.Lookup("find").StringValue() != "datastore" ||
			events[0].Command.Lookup("filter", "name").StringValue() != "BTCUSDT" {
			mt.Fatalf("commands = %v", events)
		}
	})
}

func TestAssetLookupPropagatesErrors(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	for _, tt := range []struct {
		name     string
		response bson.D
		notFound bool
	}{
		{"missing", mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch), true},
		{"database failure", mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}), false},
		{"decode failure", mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch, bson.D{{Key: "projection", Value: "invalid"}}), false},
	} {
		mt.Run(tt.name, func(mt *mtest.T) {
			mt.AddMockResponses(tt.response)
			_, err := assetregistry.NewStore(mt.DB).Asset(context.Background(), "BTCUSDT")
			if err == nil || errors.Is(err, mongo.ErrNoDocuments) != tt.notFound {
				mt.Fatalf("error = %v, want not found = %t", err, tt.notFound)
			}
		})
	}
}
