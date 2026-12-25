package graph

import (
	"math"

	"github.com/chenak/hackernews/database"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
)

// Query costs. A field that loads data costs
//
//	lookupCost + rows × (load + selected fields)
//
// where rows is how many records it reads and load is the price of reading one
// whatever is selected. Fields are multiplied by rows because an alias inside a
// list repeats its value on every row. Any other field costs one point.
const (
	// MaxComplexity admits one candles field of database.MaxCandleLimit bars
	// with every field selected, and never two such fields.
	MaxComplexity = 1_000_000

	// lookupCost covers a root field's MongoDB round trips.
	lookupCost = 10_000
	candleLoad = 100
	// A bot is one document of about 3 MB, near 5,000 values per selected field.
	botRows = 5_000
	botLoad = 40
	// An order book is one document of about 15 KB with up to 150 list entries.
	bookRows = 150
	bookLoad = 10
	// A trade book is one document of about 15 KB with up to 230 list entries.
	tradeBookRows = 230
	// The paper account: up to 500 trades, 500 days and a few hundred replayed trades.
	paperRows = 2*database.MaxPaperRows + 500
	// The rule replayed since 2018: about 3,000 days in up to four lists, and its trades.
	guardRows = 5_000
	// The last values of every asset's replay.
	stanceRows = 100
	// The rule's live account: a few lists and the trades made so far.
	accountRows = 500
	// The dollar's rate since 2005: near 6,000 days in two lists, 260 more a year.
	dollarRows = 10_000
	// The holdings, with up to 2,160 hourly values each.
	holdingRows = 10_000
)

// NewConfig wires resolvers to the schema together with the query costs that
// MaxComplexity is measured in.
func NewConfig(resolvers generated.ResolverRoot) generated.Config {
	cfg := generated.Config{Resolvers: resolvers}
	q := &cfg.Complexity.Query
	q.Candles = func(fields int, _ string, _ *float64, limit int) int {
		return loadCost(database.EffectiveCandleLimit(limit), candleLoad, fields)
	}
	q.Crypto = func(fields int, _ string) int {
		return loadCost(database.MaxCandleLimit, candleLoad, fields)
	}
	q.Bot = func(fields int, _ string) int { return loadCost(botRows, botLoad, fields) }
	q.OrderBook = func(fields int, _ string) int { return loadCost(bookRows, bookLoad, fields) }
	q.TradeBook = func(fields int, _ string) int { return loadCost(tradeBookRows, bookLoad, fields) }
	q.PaperBot = func(fields int) int { return loadCost(paperRows, bookLoad, fields) }
	q.PaperChallenger = q.PaperBot
	q.CryptoMeta = func(fields int, _ string) int { return loadCost(1, 0, fields) }
	q.User = func(fields int, _ string) int { return loadCost(1, 0, fields) }
	q.Symbols = func(fields int) int { return loadCost(1, 0, fields) }
	q.FallGuard = func(fields int, _ string) int { return loadCost(guardRows, bookLoad, fields) }
	q.GuardStances = func(fields int) int { return loadCost(stanceRows, bookLoad, fields) }
	q.GuardPast = func(fields int) int { return loadCost(guardRows, bookLoad, fields) }
	q.GuardCurve = func(fields int, _ *float64) int { return loadCost(database.MaxGuardPoints, bookLoad, fields) }
	q.GuardAccount = func(fields int) int { return loadCost(accountRows, bookLoad, fields) }
	q.DollarRates = func(fields int, _ *float64) int { return loadCost(dollarRows, bookLoad, fields) }
	q.Holdings = func(fields int) int { return loadCost(holdingRows, bookLoad, fields) }
	// Every mutation returns the holdings.
	m := &cfg.Complexity.Mutation
	m.SetHolding = func(fields int, _ model.HoldingInput) int { return q.Holdings(fields) }
	m.ImportHoldings = func(fields int, _ []*model.HoldingInput, _ *float64) int { return q.Holdings(fields) }
	m.ImportTrades = func(fields int, _, _ float64, _ []*model.AssetTradesInput) int { return q.Holdings(fields) }
	m.RemoveHolding = func(fields int, _ string) int { return q.Holdings(fields) }
	return cfg
}

// loadCost saturates at math.MaxInt, since fields can already be there and a
// wrapped product would look cheap. rows must be positive.
func loadCost(rows, load, fields int) int {
	if fields > (math.MaxInt-lookupCost)/rows-load {
		return math.MaxInt
	}
	return lookupCost + rows*(load+fields)
}
