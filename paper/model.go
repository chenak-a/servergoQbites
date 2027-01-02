package paper

// PaperBot and its parts are stored by the paper bot as served, except for
// Trades, Curve and Stale, which the store fills in.
type PaperBot struct {
	StartedAt  float64       `json:"startedAt" bson:"startedAt"`
	UpdatedAt  float64       `json:"updatedAt" bson:"updatedAt"`
	Stale      bool          `json:"stale" bson:"-"`
	Fee        float64       `json:"fee" bson:"fee"`
	Start      float64       `json:"start" bson:"start"`
	Equity     float64       `json:"equity" bson:"equity"`
	Hold       float64       `json:"hold" bson:"hold"`
	RivalStart *float64      `json:"rivalStart" bson:"rivalStart"`
	Slots      []*PaperSlot  `json:"slots" bson:"slots"`
	Trades     []*PaperTrade `json:"trades" bson:"-"`
	Curve      []*PaperPoint `json:"curve" bson:"-"`
}

type PaperSlot struct {
	Symbol  string        `json:"symbol" bson:"symbol"`
	Price   float64       `json:"price" bson:"price"`
	PriceAt float64       `json:"priceAt" bson:"priceAt"`
	Value   float64       `json:"value" bson:"value"`
	Hold    float64       `json:"hold" bson:"hold"`
	Shares  float64       `json:"shares" bson:"shares"`
	Entry   *PaperEntry   `json:"entry" bson:"entry"`
	Order   *PaperOrder   `json:"order" bson:"order"`
	Levels  []*PaperLevel `json:"levels" bson:"levels"`
	Replay  []*PaperFill  `json:"replay" bson:"replay"`
}

type PaperEntry struct {
	T     float64 `json:"t" bson:"t"`
	Price float64 `json:"price" bson:"price"`
	Paid  float64 `json:"paid" bson:"paid"`
}

type PaperOrder struct {
	Side      string  `json:"side" bson:"side"`
	DecidedOn float64 `json:"decidedOn" bson:"decidedOn"`
	Reason    string  `json:"reason" bson:"reason"`
}

type PaperLevel struct {
	Source     string   `json:"source" bson:"source"`
	Delta      float64  `json:"delta" bson:"delta"`
	BuyDelta   float64  `json:"buyDelta" bson:"buyDelta"`
	SellDelta  float64  `json:"sellDelta" bson:"sellDelta"`
	Volatility float64  `json:"volatility" bson:"volatility"`
	BuyAt      *float64 `json:"buyAt" bson:"buyAt"`
	SellAt     *float64 `json:"sellAt" bson:"sellAt"`
}

type PaperFill struct {
	T      float64 `json:"t" bson:"t"`
	Side   string  `json:"side" bson:"side"`
	Price  float64 `json:"price" bson:"price"`
	Reason string  `json:"reason" bson:"reason"`
}

type PaperTrade struct {
	Symbol string   `json:"symbol" bson:"symbol"`
	Side   string   `json:"side" bson:"side"`
	T      float64  `json:"t" bson:"t"`
	Price  float64  `json:"price" bson:"price"`
	Value  float64  `json:"value" bson:"value"`
	Fee    float64  `json:"fee" bson:"fee"`
	Reason string   `json:"reason" bson:"reason"`
	Gain   *float64 `json:"gain" bson:"gain"`
}

type PaperPoint struct {
	Day    float64 `json:"day" bson:"_id"`
	Equity float64 `json:"equity" bson:"equity"`
	Hold   float64 `json:"hold" bson:"hold"`
	Start  float64 `json:"start" bson:"start"`
}

// WithNonNilLists replaces missing lists with empty ones, as the schema promises.
func (b PaperBot) WithNonNilLists() PaperBot {
	b.Slots, b.Trades, b.Curve = orEmpty(b.Slots), orEmpty(b.Trades), orEmpty(b.Curve)
	for _, s := range b.Slots {
		s.Levels, s.Replay = orEmpty(s.Levels), orEmpty(s.Replay)
	}
	return b
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
