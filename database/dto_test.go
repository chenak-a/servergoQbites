package database

import (
	"testing"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
)

func TestToModelCarriesAction(t *testing.T) {
	d := candleDoc{Action: 2, ActionConf: 0.73, ActionRef: 1790000000000}
	o := d.toModel().Ai.Other
	if o.Action != 2 || o.ACTIONconf != 0.73 || o.ACTIONref != 1790000000000 {
		t.Fatalf("action fields not mapped: %+v", o)
	}
}

func TestToModelDefaultsMissingActionToHold(t *testing.T) {
	if o := (candleDoc{}).toModel().Ai.Other; o.Action != 0 || o.ACTIONref != 0 {
		t.Fatalf("want HOLD for documents without ACTION, got %+v", o)
	}
}

// Each stored column gets a distinct value so that swapped fields show up.
func TestCandleColumnsReachTheirFields(t *testing.T) {
	doc := bson.M{
		"Open time": 1.0, "Open": 2.0, "High": 3.0, "Low": 4.0, "Close": 5.0, "Volume": 6.0,
		"rsi": 7.0, "rsiK": 8.0, "rsiD": 9.0, "aroonu": 10.0, "aroond": 11.0,
		"macd": 12.0, "histogram": 13.0, "z": 14.0, "zMid": 15.0, "zHi": 16.0, "zLo": 17.0, "ema": 18.0,
		"BUYSELL": 19.0, "BUYSELLTYPE": "zbuy", "BUYSELLCONF": 20.0,
	}
	raw, err := bson.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var c candleDoc
	if err := bson.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	d := c.toModel()
	for _, tt := range []struct{ got, want any }{
		{*d.Hcl, model.Hcl{Opentime: 1, Open: 2, High: 3, Low: 4, Close: 5, Volume: 6}},
		{*d.Formula.Rsi, model.Rsi{Value: 7, K: 8, D: 9}},
		{*d.Formula.Aroon, model.Aroon{Up: 10, Down: 11}},
		{*d.Formula.Macd, model.Macd{Line: 12, Histogram: 13}},
		{*d.Formula.Z, model.Zscore{Value: 14, Mid: 15, Hi: 16, Lo: 17}},
		{d.Formula.Ema, 18.0},
		{*d.Ai.Other, model.Other{Buysell: 19, BUYSELLevel: "zbuy", BUYSELLconf: 20}},
	} {
		if tt.got != tt.want {
			t.Errorf("got %+v, want %+v", tt.got, tt.want)
		}
	}
}

func TestBotSeriesAreWidenedAndNeverNullInStrategies(t *testing.T) {
	b := botDoc{Time: []int64{1513382400}, Strategies: []paperStrategyDoc{{Name: "ema200"}}}.toModel()
	if len(b.T) != 1 || b.T[0] != 1513382400 {
		t.Errorf("t = %v", b.T)
	}
	if s := b.Strategies[0]; s.Name != "ema200" || s.Equity == nil || s.Position == nil {
		t.Errorf("want non-nil series, got %+v", s)
	}
}

func TestUserBalancesBecomeAList(t *testing.T) {
	u := userDoc{UserName: "ana", Balance: map[string]float64{"BTCUSDT": 7}}.toModel()
	if u.Nameuser != "ana" || len(u.Balance) != 1 || *u.Balance[0] != (model.Balance{CryptoName: "BTCUSDT", Totale: 7}) {
		t.Errorf("user = %+v", u)
	}
	if empty := (userDoc{}).toModel(); empty.Balance == nil {
		t.Error("want an empty non-nil balance list")
	}
}
