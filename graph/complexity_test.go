package graph

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/complexity"
	"github.com/chenak/hackernews/database"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

func cost(t *testing.T, query string, vars map[string]any) int {
	t.Helper()
	es := generated.NewExecutableSchema(NewConfig(nil))
	doc, errs := gqlparser.LoadQueryWithRules(es.Schema(), query, rules.NewDefaultRules())
	if len(errs) > 0 {
		t.Fatalf("invalid query: %v", errs)
	}
	op := doc.Operations[0]
	coerced, err := validator.VariableValues(es.Schema(), op, vars)
	if err != nil {
		t.Fatal(err)
	}
	return complexity.Calculate(context.Background(), es, op, coerced)
}

// everyField selects all of a type's fields recursively, plus __typename as
// clients such as Apollo add it.
func everyField(schema *ast.Schema, typeName string) string {
	var b strings.Builder
	b.WriteString("{ __typename")
	for _, f := range schema.Types[typeName].Fields {
		b.WriteString(" " + f.Name)
		if t := f.Type.Name(); schema.Types[t].Kind == ast.Object {
			b.WriteString(" " + everyField(schema, t))
		}
	}
	return b.String() + " }"
}

func aliased(n int, field string) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, " a%d: %s", i, field)
	}
	return b.String()
}

// The operations nexora-web/src/services/api sends, with the largest limits it uses.
const (
	uiCandles = `query Candles($name: String!, $before: Float, $limit: Int!) {
      candles(name: $name, before: $before, limit: $limit) {
        hasMore
        data {
          hcl { opentime Open High Low Close Volume }
          formula { rsi { value k d } macd { line histogram } z { value mid hi lo } ema }
          ai { other { BUYSELL BUYSELLevel BUYSELLconf ACTION ACTIONconf ACTIONref } }
        }
      }
    }`
	uiSignals = `query Sig($name: String!, $limit: Int!) {
      candles(name: $name, limit: $limit) {
        data { hcl { opentime Close } ai { other { BUYSELL BUYSELLconf ACTION ACTIONconf } } }
      }
    }`
	uiSymbols = `{ symbols { crypto stocks } }`
	uiMeta    = `query Meta($name: String!) { cryptoMeta(name: $name) { name time projection gainlose { M W D } } }`
	uiBook    = `query OrderBook($name: String!) {
      orderBook(name: $name) {
        source product status stale ageMs t
        bestBid bestAsk mid spread spreadBps bucketSize
        bids { price size total }
        asks { price size total }
        groups { bucketSize bids { price size total } asks { price size total } }
        depth { pct bid ask imbalance }
        walls { side price size notional distancePct since absorbed }
        wallEvents { side price size outcome fillRatio absorbed since endedAt }
        trades { id t side price size notional fills large }
        largeTrades { id t side price size notional fills large }
        flow { seconds buy sell largeBuy largeSell prints }
      }
    }`
	uiTrades = `query TradeBook($name: String!) {
      tradeBook(name: $name) {
        t everyMs last
        ranges { days shares groups { bucketSize mostTraded rows { price shares } } }
        minutes { t open close shares }
      }
    }`
	uiGuardPanel = `query FallGuard($name: String!) {
      fallGuard(name: $name) {
        updatedAt start fee t equity hold part drop holdDrop
        trades { symbol side t price value fee reason gain }
        since reason keepUntil inBadYear
      }
    }`
	uiPriceHistory = `query PriceHistory($name: String!) {
      fallGuard(name: $name) { t hold holdUnits part trades { symbol side t price value fee reason gain } }
    }`
	uiGuardStances = `query GuardStances {
      guardStances { symbol part since reason keepUntil inBadYear from start equity hold drop holdDrop }
    }`
	uiGuardAccount = `query GuardAccount {
      guardAccount {
        own startedAt updatedAt stale fee start equity hold cash fees drop holdDrop
        positions {
          symbol units price priceAt value paid gain share part waiting since reason keepUntil joined
          dip { value paid price since until }
        }
        orders { symbol side value reason at }
        trades { symbol side t price value fee reason gain }
        lines {
          bitcoin { price close closedOn level sellAt buyAt out since }
          nasdaq { price close closedOn level sellAt buyAt out since }
        }
        next { coins stocks month usOpen usCloses coinsDecided stocksDecided }
        badYears { from until } inBadYear usdcad
      }
    }`
	uiGuardCurve = `query GuardCurve($since: Float) { guardCurve(since: $since) { t equity hold } }`
	uiGuardPast  = `query GuardPast {
      guardPast {
        t equity hold drop holdDrop
        trades { symbol side t price value fee reason gain }
        lines { bitcoin { t close level } nasdaq { t close level } }
      }
    }`
	uiDollarRates = `query DollarRates($since: Float) { dollarRates(since: $since) { t cad } }`
	holdingFields = `{
        symbol units price currency source addedAt boughtOn
        trades { day units money currency given }
        live {
          updatedAt startedAt startPrice held paid price priceAt value hold part joined keepUntil since reason
          rulePart ruleSince
          orders { symbol side value reason at }
          trades { symbol side t price value fee reason gain }
          bought { days before complete }
          gains { day { usd cad } year { usd cad } all { usd cad } }
        }
      }`
	uiHoldings       = `query Holdings { holdings ` + holdingFields + ` }`
	uiHoldingCurves  = `query HoldingCurves { holdings { symbol live { curve { t value hold } } } }`
	uiSetHolding     = `mutation SetHolding($holding: HoldingInput!) { setHolding(holding: $holding) ` + holdingFields + ` }`
	uiImportHoldings = `mutation ImportHoldings($holdings: [HoldingInput!]!, $asOf: Float) {
      importHoldings(holdings: $holdings, asOf: $asOf) ` + holdingFields + `
    }`
	uiImportTrades = `mutation ImportTrades($from: Float!, $until: Float!, $assets: [AssetTradesInput!]!) {
      importTrades(from: $from, until: $until, assets: $assets) ` + holdingFields + `
    }`
	uiRemoveHolding = `mutation RemoveHolding($symbol: String!) { removeHolding(symbol: $symbol) ` + holdingFields + ` }`
	uiQuote         = `query Quote($name: String!) {
      cryptoMeta(name: $name) { gainlose { D } }
      candles(name: $name, limit: 1) { data { hcl { Close } } }
    }`
)

func TestComplexityBudget(t *testing.T) {
	schema := loadSchema(t)
	allCandles := "candles(name: \"X\", limit: 5000) " + everyField(schema, "CandlePage")
	vars := func(limit int) map[string]any { return map[string]any{"name": "BTCUSDT", "limit": limit} }
	holding := map[string]any{"symbol": "X", "units": 1, "price": 1, "currency": "USD"}

	tests := []struct {
		name  string
		query string
		vars  map[string]any
		allow bool
	}{
		{"ui symbols", uiSymbols, nil, true},
		{"ui meta", uiMeta, vars(0), true},
		{"ui quote", uiQuote, vars(0), true},
		{"ui initial and older pages", uiCandles, vars(1500), true},
		{"ui live tail", uiCandles, vars(8), true},
		{"ui crypto signal history", uiSignals, vars(2500), true},
		{"ui stock signal history", uiSignals, vars(700), true},
		{"ui order book", uiBook, vars(0), true},
		{"ui trade book", uiTrades, vars(0), true},
		{"ui rule on one asset", uiGuardPanel, vars(0), true},
		{"ui price history", uiPriceHistory, vars(0), true},
		{"ui rule on every asset", uiGuardStances, nil, true},
		{"ui rule account", uiGuardAccount, nil, true},
		{"ui rule curve", uiGuardCurve, nil, true},
		{"ui rule past", uiGuardPast, nil, true},
		{"ui dollar rates", uiDollarRates, nil, true},
		{"ui holdings", uiHoldings, nil, true},
		{"ui holding curves", uiHoldingCurves, nil, true},
		{"ui set holding", uiSetHolding, map[string]any{"holding": holding}, true},
		{"ui import holdings", uiImportHoldings, map[string]any{"holdings": []any{holding}, "asOf": 0}, true},
		{"ui import trades", uiImportTrades, map[string]any{"from": 0, "until": 0, "assets": []any{}}, true},
		{"ui remove holding", uiRemoveHolding, map[string]any{"symbol": "X"}, true},
		{"rule on one asset, every field", `{ fallGuard(name: "X") ` + everyField(schema, "GuardPanel") + "}", nil, true},
		{"rule account, every field", `{ guardAccount ` + everyField(schema, "GuardAccount") + "}", nil, true},
		{"rule past, every field", `{ guardPast ` + everyField(schema, "GuardPast") + "}", nil, true},
		{"holdings, every field", `{ holdings ` + everyField(schema, "Holding") + "}", nil, true},
		{"new holding, every field", `mutation { setHolding(holding: {symbol: "X", units: 1, price: 1, currency: "USD"}) ` + everyField(schema, "Holding") + "}", nil, true},
		{"paper bot, every field", `{ paperBot ` + everyField(schema, "PaperBot") + "}", nil, true},
		{"both paper bots, every field", `{ paperBot ` + everyField(schema, "PaperBot") + " paperChallenger " + everyField(schema, "PaperBot") + "}", nil, true},
		{"trade book, every field", `{ tradeBook(name: "X") ` + everyField(schema, "TradeBook") + "}", nil, true},
		{"order book, every field", `{ orderBook(name: "X") ` + everyField(schema, "OrderBook") + "}", nil, true},
		{"5000 bars, every field", "{" + allCandles + "}", nil, true},
		{"deprecated crypto, every field", `{ crypto(name: "X") ` + everyField(schema, "crypto") + "}", nil, true},
		{"bot, every field", `{ bot(name: "X") ` + everyField(schema, "Bot") + "}", nil, true},
		{"bot stance for a few assets", "{" + aliased(4, `bot(name: "X") { stance }`) + "}", nil, true},

		{"two 5000-bar fields", "{" + aliased(2, `candles(name: "X", limit: 5000) { hasMore }`) + "}", nil, false},
		{"250 aliased candles", "{" + aliased(250, `candles(name: "X", limit: 5000) { data { hcl { Close } } }`) + "}", nil, false},
		{"limit in a variable", "query($limit: Int!) {" + aliased(2, `candles(name: "X", limit: $limit) { hasMore }`) + "}", vars(5000), false},
		{"limit in a variable default", "query($limit: Int! = 5000) {" + aliased(2, `candles(name: "X", limit: $limit) { hasMore }`) + "}", nil, false},
		{"huge limits", "{" + aliased(2, `candles(name: "X", limit: 9223372036854775807) { hasMore }`) + "}", nil, false},
		{"negative limits load the default", "{" + aliased(7, `candles(name: "X", limit: -9223372036854775808) { hasMore }`) + "}", nil, false},
		{"fan-out in a fragment", "query { ...F } fragment F on Query {" + aliased(2, `candles(name: "X", limit: 5000) { hasMore }`) + "}", nil, false},
		{"rows repeated by aliases", `{ candles(name: "X", limit: 5000) {` + aliased(20, "data { hcl { Close Open High } }") + "} }", nil, false},
		{"two crypto", "{" + aliased(2, `crypto(name: "X") { name }`) + "}", nil, false},
		{"aliased bots", "{" + aliased(5, `bot(name: "X") { stance }`) + "}", nil, false},
		{"bot series repeated by aliases", `{ bot(name: "X") {` + aliased(200, "equity") + "} }", nil, false},
		{"aliased order books", "{" + aliased(100, `orderBook(name: "X") { mid }`) + "}", nil, false},
		{"order book lists repeated by aliases", `{ orderBook(name: "X") {` + aliased(900, "trades { price size notional fills large id t side }") + "} }", nil, false},
		{"rule on every asset at once", "{" + aliased(20, `fallGuard(name: "X") { drop }`) + "}", nil, false},
		{"aliased holdings", "{" + aliased(10, `holdings { symbol }`) + "}", nil, false},
		{"aliased dollar rates", "{" + aliased(10, `dollarRates { t }`) + "}", nil, false},
		{"aliased mutations", "mutation {" + aliased(10, `removeHolding(symbol: "X") { symbol }`) + "}", nil, false},
		{"aliased users", "{" + aliased(100, `User(nameuser: "X") { nameuser }`) + "}", nil, false},
		{"aliased one-bar candles", "{" + aliased(100, `candles(name: "X", limit: 1) { hasMore }`) + "}", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cost(t, tt.query, tt.vars)
			t.Logf("cost %d", got)
			if (got <= MaxComplexity) != tt.allow {
				t.Errorf("cost %d against a budget of %d, want allowed = %t", got, MaxComplexity, tt.allow)
			}
		})
	}
}

func TestLoadCostSaturates(t *testing.T) {
	const rows = database.MaxCandleLimit
	for _, fields := range []int{math.MaxInt, math.MaxInt - candleLoad, math.MaxInt / rows} {
		if got := loadCost(rows, candleLoad, fields); got != math.MaxInt {
			t.Errorf("loadCost(%d fields) = %d, want saturation", fields, got)
		}
	}
	edge := (math.MaxInt-lookupCost)/rows - candleLoad
	if got := loadCost(rows, candleLoad, edge); got <= 0 {
		t.Errorf("loadCost at the edge wrapped to %d", got)
	}
}
