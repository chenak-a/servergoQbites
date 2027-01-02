package exchangerates

import (
	"context"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestDollarRatesUsesMarketDatabase(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("independent read", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.rule_inputs", mtest.FirstBatch,
			bson.D{{Key: "day", Value: bson.A{dayMs, 2 * dayMs, 4 * dayMs}},
				{Key: "close", Value: bson.A{1.1, 1.2, 1.4}}}))
		since := float64(3 * dayMs)
		got, err := NewStore(mt.Client.Database("market")).DollarRates(context.Background(), &since)
		if err != nil || got == nil || !slices.Equal(got.T, []float64{2 * dayMs, 4 * dayMs}) ||
			!slices.Equal(got.Cad, []float64{1.2, 1.4}) {
			mt.Fatalf("rates = %+v, error = %v", got, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 || events[0].Command.Lookup("$db").StringValue() != "market" ||
			events[0].Command.Lookup("find").StringValue() != "rule_inputs" ||
			events[0].Command.Lookup("filter", "_id").StringValue() != "CAD=X" {
			mt.Fatalf("unexpected commands: %v", events)
		}
	})
}

func TestDollarRatesPropagatesFailures(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply bson.D
	}{
		{"command", mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"})},
		{"decode", mtest.CreateCursorResponse(0, "market.rule_inputs", mtest.FirstBatch,
			bson.D{{Key: "day", Value: "invalid"}})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
			mt.Run("read", func(mt *mtest.T) {
				mt.AddMockResponses(tt.reply)
				if got, err := NewStore(mt.DB).DollarRates(context.Background(), nil); got != nil || err == nil {
					mt.Fatalf("rates = %+v, error = %v", got, err)
				}
			})
		})
	}
}
