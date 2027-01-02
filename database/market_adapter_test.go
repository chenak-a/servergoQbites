package database

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/internal/httpapi"
	"github.com/chenak/hackernews/market"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestMarketCandleAdapterPreservesAllFields(t *testing.T) {
	c := market.Candle{OpenTime: 1, Open: 2, High: 3, Low: 4, Close: 5, Volume: 6,
		RSI: 7, RSIK: 8, RSID: 9, AroonUp: 10, AroonDown: 11,
		MACD: 12, MACDSignal: 13, Z: 14, ZMid: 15, ZHigh: 16, ZLow: 17, EMA: 18,
		Signal: market.Signal{Value: 19, Label: "peak", Confidence: 20, Action: 21, ActionConfidence: 22, ActionReference: 23}}
	b, err := json.Marshal(marketCandles([]market.Candle{c}))
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"hcl":{"opentime":1,"Open":2,"High":3,"Low":4,"Close":5,"Volume":6},"formula":{"rsi":{"value":7,"k":8,"d":9},"aroon":{"up":10,"down":11},"macd":{"line":12,"histogram":13},"z":{"value":14,"mid":15,"hi":16,"lo":17},"ema":18},"ai":{"bigmome":{"BUY2":0,"BUY1":0,"ambi":0},"sell":{"amb0":0,"amb1":0,"amb2":0,"amb3":0,"amb99":0},"smallmome":{"amo":0,"ci":0},"buy":{"ambb":0,"ambb5":0,"ww6":0,"ww7":0},"mome":{"amb14":0,"amb15":0,"amb13":0,"amb55":0,"amb14p":0,"amb15p":0,"amb13p":0,"amb55p":0},"other":{"amo":0,"amo1":0,"BUYSELL":19,"BUYSELLevel":"peak","BUYSELLconf":20,"ACTION":21,"ACTIONconf":22,"ACTIONref":23}}}]`
	var got, expected any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %s; want %s", b, want)
	}
	if marketCandles(nil) == nil {
		t.Fatal("empty candle list must not be nil")
	}
}

func TestMarketBotAdapterPreservesSeriesAndValidation(t *testing.T) {
	validation := &market.Validation{NTrials: 17}
	b := &market.Bot{Stance: "CASH", BotMult: 1, BhMult: 2, EmaGapPct: 3, StartIdx: 4,
		T: []float64{5}, Close: []float64{6}, Ema: []float64{7}, DeepBreak: []float64{8},
		InMarket: []float64{9}, Equity: []float64{10}, Hold: []float64{11},
		Entries: []int{12}, Trims: []int{13}, Exits: []int{14}, SwingBuys: []int{15}, SwingSells: []int{16},
		CyclePhase: "BULL", CycleDay: 18, PaperT: []float64{19}, Validation: validation,
		Strategies: []*market.PaperStrategy{{Name: "ema", Mult: 20, Reason: "trend", Equity: []float64{21}, Position: []float64{22}}}}
	want := &model.Bot{Stance: "CASH", BotMult: 1, BhMult: 2, EmaGapPct: 3, StartIdx: 4,
		T: []float64{5}, Close: []float64{6}, Ema: []float64{7}, DeepBreak: []float64{8},
		InMarket: []float64{9}, Equity: []float64{10}, Hold: []float64{11},
		Entries: []int{12}, Trims: []int{13}, Exits: []int{14}, SwingBuys: []int{15}, SwingSells: []int{16},
		CyclePhase: "BULL", CycleDay: 18, PaperT: []float64{19}, Validation: validation,
		Strategies: []*model.PaperStrategy{{Name: "ema", Mult: 20, Reason: "trend", Equity: []float64{21}, Position: []float64{22}}}}
	if got := marketBot(b); !reflect.DeepEqual(got, want) {
		t.Fatalf("bot = %+v, want %+v", got, want)
	}
	if got := marketBot(&market.Bot{Stance: "UNKNOWN"}); got.Stance != "UNKNOWN" || got.Strategies != nil || got.Validation != nil {
		t.Fatalf("unknown bot = %+v", got)
	}
}

func TestMarketAdapterGraphQLWire(t *testing.T) {
	for _, tt := range []struct {
		name, query, want string
		replies           []bson.D
	}{
		{"metadata", `{ cryptoMeta(name:"BTCUSDT") { name time projection gainlose { D W M } } }`,
			`{"data":{"cryptoMeta":{"name":"BTCUSDT","time":"4h","projection":12.5,"gainlose":{"D":1,"W":2,"M":3}}}}`,
			[]bson.D{btc}},
		{"legacy crypto", `{ crypto(name:"BTCUSDT") { name time projection gainlose { D W M } data { hcl { opentime } } } }`,
			`{"data":{"crypto":{"name":"BTCUSDT","time":"4h","projection":12.5,"gainlose":{"D":1,"W":2,"M":3},"data":[{"hcl":{"opentime":100}}]}}}`,
			[]bson.D{btc, btc, found(bar(100)), found(bar(100))}},
		{"candles", `{ candles(name:"BTCUSDT",limit:1) { data { hcl { opentime Open Close } formula { rsi { value k d } macd { line histogram } } ai { other { BUYSELL BUYSELLevel BUYSELLconf ACTION ACTIONconf ACTIONref } buy { ambb } } } hasMore earliest } }`,
			`{"data":{"candles":{"data":[{"hcl":{"opentime":100,"Open":2,"Close":5},"formula":{"rsi":{"value":7,"k":8,"d":9},"macd":{"line":12,"histogram":13}},"ai":{"other":{"BUYSELL":19,"BUYSELLevel":"zbuy","BUYSELLconf":0.5,"ACTION":2,"ACTIONconf":0.7,"ACTIONref":99},"buy":{"ambb":0}}}],"hasMore":false,"earliest":100}}}`,
			[]bson.D{btc, found(bar(100)), found(bson.D{{Key: "Open time", Value: 100.0}, {Key: "Open", Value: 2.0}, {Key: "Close", Value: 5.0}, {Key: "rsi", Value: 7.0}, {Key: "rsiK", Value: 8.0}, {Key: "rsiD", Value: 9.0}, {Key: "macd", Value: 12.0}, {Key: "histogram", Value: 13.0}, {Key: "BUYSELL", Value: 19.0}, {Key: "BUYSELLTYPE", Value: "zbuy"}, {Key: "BUYSELLCONF", Value: 0.5}, {Key: "ACTION", Value: 2.0}, {Key: "ACTIONCONF", Value: 0.7}, {Key: "ACTIONREF", Value: 99.0}})}},
		{"bot", `{ bot(name:"BTCUSDT") { stance t paperT strategies { name equity position } validation { nTrials scorecards { name sharpe } stress { returns { name value } } } } }`,
			`{"data":{"bot":{"stance":"RISK_ON","t":[123],"paperT":[456],"strategies":[{"name":"ema200","equity":[],"position":[]}],"validation":{"nTrials":2,"scorecards":[{"name":"bot","sharpe":1.5}],"stress":[{"returns":[]}]}}}}`,
			[]bson.D{btc, found(bson.D{{Key: "stance", Value: "RISK_ON"}, {Key: "t", Value: bson.A{int64(123)}}, {Key: "paperT", Value: bson.A{int64(456)}}, {Key: "strategies", Value: bson.A{bson.D{{Key: "name", Value: "ema200"}}}}, {Key: "validation", Value: bson.D{{Key: "nTrials", Value: 2}, {Key: "scorecards", Value: bson.A{bson.D{{Key: "name", Value: "bot"}, {Key: "sharpe", Value: 1.5}}}}, {Key: "stress", Value: bson.A{bson.D{}}}}}})}},
		{"user", `{ User(nameuser:"ana") { nameuser balance { cryptoName totale } } }`,
			`{"data":{"User":{"nameuser":"ana","balance":[{"cryptoName":"BTCUSDT","totale":7}]}}}`,
			[]bson.D{found(bson.D{{Key: "UserName", Value: "ana"}, {Key: "balance", Value: bson.D{{Key: "BTCUSDT", Value: 7.0}}}})}},
		{"empty user", `{ User(nameuser:"ana") { nameuser balance { cryptoName totale } } }`,
			`{"data":{"User":{"nameuser":"ana","balance":[]}}}`,
			[]bson.D{found(bson.D{{Key: "UserName", Value: "ana"}})}},
		{"order book", `{ orderBook(name:"BTCUSDT") { name source bids { price size total } groups { bids { price } asks { price } } } }`,
			`{"data":{"orderBook":{"name":"BTCUSDT","source":"coinbase","bids":[{"price":100,"size":2,"total":2}],"groups":[{"bids":[{"price":50}],"asks":[]}]}}}`,
			[]bson.D{found(bson.D{{Key: "_id", Value: "BTCUSDT"}, {Key: "source", Value: "coinbase"},
				{Key: "bids", Value: bson.A{bson.D{{Key: "price", Value: 100.0}, {Key: "size", Value: 2.0}, {Key: "total", Value: 2.0}}}},
				{Key: "groups", Value: bson.A{bson.D{{Key: "bids", Value: bson.A{bson.D{{Key: "price", Value: 50.0}}}}}}}})}},
		{"trade book", `{ tradeBook(name:"AAPL") { name ranges { days groups { rows { price shares } } } minutes { t } } }`,
			`{"data":{"tradeBook":{"name":"AAPL","ranges":[{"days":5,"groups":[{"rows":[{"price":10,"shares":12}]}]}],"minutes":[]}}}`,
			[]bson.D{found(bson.D{{Key: "_id", Value: "AAPL"},
				{Key: "ranges", Value: bson.A{bson.M{"days": 5, "groups": bson.A{bson.M{"rows": bson.A{bson.M{"price": 10.0, "shares": 12.0}}}}}}}})}},
	} {
		modes := []string{"legacy"}
		if tt.name == "metadata" || tt.name == "legacy crypto" || tt.name == "candles" {
			modes = append(modes, "independent")
		}
		for _, mode := range modes {
			runMocked(t, tt.name+"/"+mode, tt.replies, func(mt *mtest.T, s *Store) {
				var resolver generated.ResolverRoot = &graph.Resolver{Market: s.MarketData()}
				if mode == "independent" {
					s.market, s.desk = mt.Client.Database("market"), nil
					resolver = graph.WithCandles(&graph.Resolver{}, s.MarketCandles())
				}
				if tt.name == "user" || tt.name == "empty user" {
					resolver = graph.WithUsers(&graph.Resolver{}, s.UserData())
				}
				h := httpapi.New(resolver, nil, nil, false)
				body, err := json.Marshal(map[string]string{"query": tt.query})
				if err != nil {
					mt.Fatal(err)
				}
				req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				var got, want any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					mt.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tt.want), &want); err != nil {
					mt.Fatal(err)
				}
				if rec.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
					mt.Fatalf("status %d, body %s, want %s", rec.Code, rec.Body.String(), tt.want)
				}
				if s.desk == nil {
					for _, event := range mt.GetAllStartedEvents() {
						if event.Command.Lookup("$db").StringValue() != "market" {
							mt.Fatalf("unexpected database command: %v", event)
						}
					}
				}
			})
		}
	}
}

func TestMarketUserCompatibilityEmptyBalances(t *testing.T) {
	runMocked(t, "empty user", []bson.D{found(bson.D{{Key: "UserName", Value: "ana"}})}, func(mt *mtest.T, s *Store) {
		user, err := s.User(context.Background(), "ana")
		if err != nil || user.Balance == nil || len(user.Balance) != 0 {
			mt.Fatalf("user = %+v, error = %v", user, err)
		}
	})
}
