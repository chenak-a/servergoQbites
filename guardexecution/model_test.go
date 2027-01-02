package guardexecution_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
	"go.mongodb.org/mongo-driver/bson"
)

func TestExecutionRecordsAcrossCapabilities(t *testing.T) {
	record := bson.D{
		{Key: "orders", Value: bson.A{bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "buy"}, {Key: "value", Value: 15.0}, {Key: "reason", Value: "line"}, {Key: "at", Value: 16.0}}}},
		{Key: "trades", Value: bson.A{
			bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "sell"}, {Key: "t", Value: 17.0}, {Key: "price", Value: 18.0}, {Key: "value", Value: 19.0}, {Key: "fee", Value: 2.0}, {Key: "reason", Value: "dip"}, {Key: "gain", Value: nil}},
			bson.D{{Key: "symbol", Value: "BTCUSDT"}, {Key: "gain", Value: 0.25}},
		}},
	}
	data, err := bson.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var live holdings.HoldingLive
	var account fallguard.GuardAccount
	if err := bson.Unmarshal(data, &live); err != nil {
		t.Fatal(err)
	}
	if err := bson.Unmarshal(data, &account); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(live.Orders, account.Orders) || !reflect.DeepEqual(live.Trades, account.Trades) {
		t.Fatalf("live and account executions differ: %+v %+v", live, account)
	}
	// Legacy Go names and slices remain directly interchangeable.
	var orders []*model.GuardOrder = live.Orders
	var trades []*fallguard.GuardTrade = live.Trades
	account.Orders, account.Trades = orders, trades
	if len(orders) != 1 || orders[0].Symbol != "NVDA" || orders[0].At != 16 ||
		len(trades) != 2 || trades[0].Gain != nil || trades[1].Gain == nil || *trades[1].Gain != 0.25 {
		t.Fatalf("unexpected executions: %+v %+v", orders, trades)
	}
	got, err := json.Marshal(struct {
		Orders []*holdings.GuardOrder `json:"orders"`
		Trades []*model.GuardTrade    `json:"trades"`
	}{account.Orders, account.Trades})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"orders":[{"symbol":"NVDA","side":"buy","value":15,"reason":"line","at":16}],"trades":[{"symbol":"NVDA","side":"sell","t":17,"price":18,"value":19,"fee":2,"reason":"dip","gain":null},{"symbol":"BTCUSDT","side":"","t":0,"price":0,"value":0,"fee":0,"reason":"","gain":0.25}]}`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}
