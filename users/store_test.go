package users

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestUserReadsMarketDatabase(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("balances", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.usercrypto", mtest.FirstBatch,
			bson.D{{Key: "UserName", Value: "ana"}, {Key: "balance", Value: bson.D{{Key: "BTCUSDT", Value: 7.0}}}}))
		got, err := NewStore(mt.Client.Database("market")).User(context.Background(), "ana")
		want := &User{Name: "ana", Balances: map[string]float64{"BTCUSDT": 7}}
		if err != nil || !reflect.DeepEqual(got, want) {
			mt.Fatalf("user = %+v, error = %v", got, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
			events[0].Command.Lookup("find").StringValue() != "usercrypto" ||
			events[0].Command.Lookup("filter", "UserName").StringValue() != "ana" {
			mt.Fatalf("commands = %v", events)
		}
	})
}

func TestUserAbsenceAndFailures(t *testing.T) {
	for _, tt := range []struct {
		name     string
		docs     []bson.D
		reply    bson.D
		notFound bool
		ok       bool
	}{
		{name: "missing", notFound: true},
		{name: "missing balance", docs: []bson.D{{{Key: "UserName", Value: "ana"}}}, ok: true},
		{name: "invalid balance", docs: []bson.D{{{Key: "balance", Value: "invalid"}}}},
		{name: "database error", reply: mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
			mt.Run("read", func(mt *mtest.T) {
				reply := tt.reply
				if reply == nil {
					reply = mtest.CreateCursorResponse(0, "market.usercrypto", mtest.FirstBatch, tt.docs...)
				}
				mt.AddMockResponses(reply)
				got, err := NewStore(mt.DB).User(context.Background(), "ana")
				if tt.ok {
					if err != nil || got == nil || got.Name != "ana" || got.Balances != nil {
						mt.Fatalf("user = %+v, error = %v", got, err)
					}
				} else if got != nil || err == nil || errors.Is(err, ErrNotFound) != tt.notFound {
					mt.Fatalf("user = %+v, error = %v, want not-found %t", got, err, tt.notFound)
				}
			})
		})
	}
}
