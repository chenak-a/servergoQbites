package symbolregistry

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestAssetLookupIsIndependentOfHoldings(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("registered asset", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch, bson.D{
			{Key: "name", Value: "BTCUSDT"}, {Key: "projection", Value: 12.5},
			{Key: "TimeFrame", Value: bson.D{{Key: "heur", Value: "4h"}, {Key: "dataid", Value: "candles"}, {Key: "botid", Value: "bot"}}},
			{Key: "gainlose", Value: bson.D{{Key: "24h", Value: 1.0}, {Key: "1w", Value: 2.0}, {Key: "1M", Value: 3.0}}},
		}))
		ownerCalls := 0
		store := NewStore(mt.Client.Database("market"), func(context.Context) ([]any, error) {
			ownerCalls++
			return nil, errors.New("owner unavailable")
		})
		got, err := store.Asset(context.Background(), "BTCUSDT")
		want := Asset{Name: "BTCUSDT", Projection: 12.5,
			TimeFrame: TimeFrame{Label: "4h", CandleColl: "candles", BotColl: "bot"},
			GainLose:  GainLose{Day: 1, Week: 2, Month: 3}}
		if err != nil || got != want || ownerCalls != 0 {
			mt.Fatalf("asset = %+v, error = %v, owner calls = %d", got, err, ownerCalls)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
			events[0].Command.Lookup("find").StringValue() != "datastore" ||
			events[0].Command.Lookup("filter", "name").StringValue() != "BTCUSDT" {
			mt.Fatalf("commands = %v", events)
		}
	})
}

func TestAssetLookupErrors(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	for _, tt := range []struct {
		name     string
		response bson.D
		notFound bool
	}{
		{"missing", mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch), true},
		{"database failure", mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"}), false},
		{"invalid registry document", mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch, bson.D{{Key: "projection", Value: "invalid"}}), false},
	} {
		mt.Run(tt.name, func(mt *mtest.T) {
			mt.AddMockResponses(tt.response)
			_, err := NewStore(mt.DB, nil).Asset(context.Background(), "BTCUSDT")
			if err == nil || errors.Is(err, mongo.ErrNoDocuments) != tt.notFound {
				mt.Fatalf("error = %v, want not found = %t", err, tt.notFound)
			}
		})
	}
}
