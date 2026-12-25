package model

// OrderBook and its parts are stored by the collector exactly as served, so
// these structs are bound to the GraphQL types (gqlgen.yml autobind) and
// decoded straight from the live document. AgeMs and Stale are the exception:
// they depend on when the document is read.
type OrderBook struct {
	Name        string       `json:"name" bson:"_id"`
	Source      string       `json:"source" bson:"source"`
	Product     string       `json:"product" bson:"product"`
	Status      string       `json:"status" bson:"status"`
	Stale       bool         `json:"stale" bson:"-"`
	AgeMs       float64      `json:"ageMs" bson:"-"`
	ReceivedAt  float64      `json:"receivedAt" bson:"receivedAt"`
	T           float64      `json:"t" bson:"t"`
	BestBid     float64      `json:"bestBid" bson:"bestBid"`
	BestAsk     float64      `json:"bestAsk" bson:"bestAsk"`
	Mid         float64      `json:"mid" bson:"mid"`
	Spread      float64      `json:"spread" bson:"spread"`
	SpreadBps   float64      `json:"spreadBps" bson:"spreadBps"`
	BucketSize  float64      `json:"bucketSize" bson:"bucketSize"`
	Bids        []*BookLevel `json:"bids" bson:"bids"`
	Asks        []*BookLevel `json:"asks" bson:"asks"`
	Groups      []*BookGroup `json:"groups" bson:"groups"`
	Depth       []*DepthBand `json:"depth" bson:"depth"`
	Walls       []*Wall      `json:"walls" bson:"walls"`
	WallEvents  []*WallEvent `json:"wallEvents" bson:"wallEvents"`
	Trades      []*Print     `json:"trades" bson:"trades"`
	LargeTrades []*Print     `json:"largeTrades" bson:"largeTrades"`
	Flow        TradeFlow    `json:"flow" bson:"flow"`
}

type BookGroup struct {
	BucketSize float64      `json:"bucketSize" bson:"bucketSize"`
	Bids       []*BookLevel `json:"bids" bson:"bids"`
	Asks       []*BookLevel `json:"asks" bson:"asks"`
}

type BookLevel struct {
	Price float64 `json:"price" bson:"price"`
	Size  float64 `json:"size" bson:"size"`
	Total float64 `json:"total" bson:"total"`
}

type DepthBand struct {
	Pct       float64 `json:"pct" bson:"pct"`
	Bid       float64 `json:"bid" bson:"bid"`
	Ask       float64 `json:"ask" bson:"ask"`
	Imbalance float64 `json:"imbalance" bson:"imbalance"`
}

type Wall struct {
	Side        string  `json:"side" bson:"side"`
	Price       float64 `json:"price" bson:"price"`
	Size        float64 `json:"size" bson:"size"`
	Notional    float64 `json:"notional" bson:"notional"`
	DistancePct float64 `json:"distancePct" bson:"distancePct"`
	Since       float64 `json:"since" bson:"since"`
	Absorbed    float64 `json:"absorbed" bson:"absorbed"`
}

type WallEvent struct {
	Side        string  `json:"side" bson:"side"`
	Price       float64 `json:"price" bson:"price"`
	Size        float64 `json:"size" bson:"size"`
	Outcome     string  `json:"outcome" bson:"outcome"`
	FillRatio   float64 `json:"fillRatio" bson:"fillRatio"`
	Absorbed    float64 `json:"absorbed" bson:"absorbed"`
	DistancePct float64 `json:"distancePct" bson:"distancePct"`
	Since       float64 `json:"since" bson:"since"`
	EndedAt     float64 `json:"endedAt" bson:"endedAt"`
}

type Print struct {
	ID       float64 `json:"id" bson:"id"`
	T        float64 `json:"t" bson:"t"`
	Side     string  `json:"side" bson:"side"`
	Price    float64 `json:"price" bson:"price"`
	Size     float64 `json:"size" bson:"size"`
	Notional float64 `json:"notional" bson:"notional"`
	Fills    int     `json:"fills" bson:"fills"`
	Large    bool    `json:"large" bson:"large"`
}

type TradeFlow struct {
	Seconds   float64 `json:"seconds" bson:"seconds"`
	Buy       float64 `json:"buy" bson:"buy"`
	Sell      float64 `json:"sell" bson:"sell"`
	LargeBuy  float64 `json:"largeBuy" bson:"largeBuy"`
	LargeSell float64 `json:"largeSell" bson:"largeSell"`
	Prints    int     `json:"prints" bson:"prints"`
}

// WithNonNilLists replaces missing lists with empty ones: they are non-null in
// the schema, and a list the collector left out decodes to nil.
func (b OrderBook) WithNonNilLists() OrderBook {
	b.Bids = orEmpty(b.Bids)
	b.Asks = orEmpty(b.Asks)
	b.Groups = orEmpty(b.Groups)
	for _, g := range b.Groups {
		g.Bids, g.Asks = orEmpty(g.Bids), orEmpty(g.Asks)
	}
	b.Depth = orEmpty(b.Depth)
	b.Walls = orEmpty(b.Walls)
	b.WallEvents = orEmpty(b.WallEvents)
	b.Trades = orEmpty(b.Trades)
	b.LargeTrades = orEmpty(b.LargeTrades)
	return b
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
