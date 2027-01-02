package market

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestStoreReadsDomainDataWithoutOwnerAccess(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("metadata", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.datastore", mtest.FirstBatch, bson.D{
			{Key: "name", Value: "BTCUSDT"}, {Key: "projection", Value: 12.5},
			{Key: "TimeFrame", Value: bson.D{{Key: "heur", Value: "4h"}}},
			{Key: "gainlose", Value: bson.D{{Key: "24h", Value: 1.0}, {Key: "1w", Value: 2.0}, {Key: "1M", Value: 3.0}}},
		}))
		ownerCalls := 0
		store := NewStore(mt.DB, func(context.Context) ([]any, error) {
			ownerCalls++
			return nil, nil
		})
		got, err := store.CryptoMeta(context.Background(), "BTCUSDT")
		want := Metadata{Name: "BTCUSDT", Timeframe: "4h", Projection: 12.5, Returns: Returns{Day: 1, Week: 2, Month: 3}}
		if err != nil || got == nil || *got != want || ownerCalls != 0 {
			mt.Fatalf("metadata = %+v, error = %v, owner calls = %d", got, err, ownerCalls)
		}
	})
}

func TestLegacyUserUsesMarketNotFoundSentinel(t *testing.T) {
	old := ErrNotFound
	ErrNotFound = errors.New("replacement")
	defer func() { ErrNotFound = old }()

	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("missing user", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.usercrypto", mtest.FirstBatch))
		store := NewStore(mt.DB, nil)
		got, err := store.User(context.Background(), "ana")
		if got != nil || !errors.Is(err, ErrNotFound) || err.Error() != `user "ana": replacement` {
			mt.Fatalf("user = %+v, error = %v", got, err)
		}
	})
}

func TestStoreDoesNotQueryRegistryWhenOwnerReadFails(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("owner failure", func(mt *mtest.T) {
		failure := errors.New("owner unavailable")
		store := NewStore(mt.DB, func(context.Context) ([]any, error) { return nil, failure })
		_, _, err := store.ListSymbols(context.Background())
		if !errors.Is(err, failure) || len(mt.GetAllStartedEvents()) != 0 {
			mt.Fatalf("error = %v, database calls = %d", err, len(mt.GetAllStartedEvents()))
		}
	})
}

func TestNewStorePreservesRawHeldIDFilter(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("non-string owner ID", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "values", Value: bson.A{}}))
		store := NewStore(mt.DB, func(context.Context) ([]any, error) {
			return []any{42}, nil
		})
		if _, _, err := store.ListSymbols(context.Background()); err != nil {
			mt.Fatal(err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 {
			mt.Fatalf("commands = %d, want 1", len(events))
		}
		values, err := events[0].Command.Lookup("query", "name", "$in").Array().Values()
		if err != nil || len(values) != 1 || values[0].AsInt64() != 42 {
			mt.Fatalf("raw held-ID filter = %v, error = %v", values, err)
		}
	})
}
