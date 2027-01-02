package marketbook

// TradeBook and its parts are stored by the collector exactly as served.
type TradeBook struct {
	Name      string             `json:"name" bson:"_id"`
	Source    string             `json:"source" bson:"source"`
	T         float64            `json:"t" bson:"t"`
	UpdatedAt float64            `json:"updatedAt" bson:"updatedAt"`
	EveryMs   float64            `json:"everyMs" bson:"everyMs"`
	Last      float64            `json:"last" bson:"last"`
	Ranges    []*TradeBookRange  `json:"ranges" bson:"ranges"`
	Minutes   []*TradeBookMinute `json:"minutes" bson:"minutes"`
}

type TradeBookRange struct {
	Days   int               `json:"days" bson:"days"`
	From   float64           `json:"from" bson:"from"`
	Shares float64           `json:"shares" bson:"shares"`
	Groups []*TradeBookGroup `json:"groups" bson:"groups"`
}

type TradeBookGroup struct {
	BucketSize float64         `json:"bucketSize" bson:"bucketSize"`
	MostTraded float64         `json:"mostTraded" bson:"mostTraded"`
	Rows       []*TradeBookRow `json:"rows" bson:"rows"`
}

type TradeBookRow struct {
	Price  float64 `json:"price" bson:"price"`
	Shares float64 `json:"shares" bson:"shares"`
}

type TradeBookMinute struct {
	T      float64 `json:"t" bson:"t"`
	Open   float64 `json:"open" bson:"open"`
	Close  float64 `json:"close" bson:"close"`
	Shares float64 `json:"shares" bson:"shares"`
}

// WithNonNilLists replaces missing lists with empty ones, as the schema promises.
func (b TradeBook) WithNonNilLists() TradeBook {
	b.Ranges, b.Minutes = orEmpty(b.Ranges), orEmpty(b.Minutes)
	for _, r := range b.Ranges {
		r.Groups = orEmpty(r.Groups)
		for _, g := range r.Groups {
			g.Rows = orEmpty(g.Rows)
		}
	}
	return b
}
