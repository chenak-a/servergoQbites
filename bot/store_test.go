package bot

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestBotReturnsUnknownWhenPipelineHasNoBotDocument(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("missing bot document", func(mt *mtest.T) {
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch,
				bson.D{{Key: "name", Value: "BTCUSDT"}, {Key: "TimeFrame", Value: bson.D{{Key: "botid", Value: "btc_bot"}}}}),
			mtest.CreateCursorResponse(0, "market.btc_bot", mtest.FirstBatch),
		)
		got, err := NewStore(mt.DB).Bot(context.Background(), "BTCUSDT")
		if err != nil || got == nil || got.Stance != stanceUnknown {
			mt.Fatalf("bot = %+v, error = %v", got, err)
		}
	})
}

func TestBotReturnsRegistryLookupErrorForUnknownAsset(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("missing asset", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch))
		got, err := NewStore(mt.DB).Bot(context.Background(), "missing")
		if got != nil || !errors.Is(err, mongo.ErrNoDocuments) {
			mt.Fatalf("bot = %+v, error = %v", got, err)
		}
		if len(mt.GetAllStartedEvents()) != 1 {
			mt.Fatalf("commands = %d, want one registry lookup", len(mt.GetAllStartedEvents()))
		}
	})
}
