package holdings

type GuardOrder struct {
	Symbol string  `json:"symbol" bson:"symbol"`
	Side   string  `json:"side" bson:"side"`
	Value  float64 `json:"value" bson:"value"`
	Reason string  `json:"reason" bson:"reason"`
	At     float64 `json:"at" bson:"at"`
}

type GuardTrade struct {
	Symbol string   `json:"symbol" bson:"symbol"`
	Side   string   `json:"side" bson:"side"`
	T      float64  `json:"t" bson:"t"`
	Price  float64  `json:"price" bson:"price"`
	Value  float64  `json:"value" bson:"value"`
	Fee    float64  `json:"fee" bson:"fee"`
	Reason string   `json:"reason" bson:"reason"`
	Gain   *float64 `json:"gain" bson:"gain"`
}

// Holding is written by the API. Live is written by the paper bot, in a
// collection of its own.
type Holding struct {
	Symbol string  `json:"symbol" bson:"_id"`
	Units  float64 `json:"units" bson:"units"`
	// Taken is what the rule goes on from. It follows Units until the rule trades.
	Taken    float64  `json:"-" bson:"taken"`
	Price    float64  `json:"price" bson:"price"`
	Currency string   `json:"currency" bson:"currency"`
	PaidCad  *float64 `json:"-" bson:"paidCad,omitempty"`
	Source   string   `json:"source" bson:"source"`
	AddedAt  float64  `json:"addedAt" bson:"addedAt"`
	// UnitsAt is when the amount last changed.
	UnitsAt float64              `json:"-" bson:"unitsAt"`
	Trades  []*HoldingTradeInput `json:"trades" bson:"trades,omitempty"`
	// The days the broker's lists of trades cover, nil when a day was typed in.
	TradesFrom  *float64     `json:"-" bson:"tradesFrom,omitempty"`
	TradesUntil *float64     `json:"-" bson:"tradesUntil,omitempty"`
	Live        *HoldingLive `json:"live" bson:"-"`
}

// BoughtOn is the day typed in by hand.
func (h *Holding) BoughtOn() *float64 {
	if h.TradesFrom != nil || len(h.Trades) == 0 {
		return nil
	}
	return &h.Trades[0].Day
}

// HoldingTradeInput is stored and returned as it is sent: a purchase, or a sale when Units is negative.
type HoldingTradeInput struct {
	Day      float64 `json:"day" bson:"day"`
	Units    float64 `json:"units" bson:"units"`
	Money    float64 `json:"money" bson:"money"`
	Currency string  `json:"currency" bson:"currency"`
	Given    bool    `json:"given" bson:"given"`
}

type HoldingLive struct {
	Symbol     string          `json:"-" bson:"_id"`
	AddedAt    float64         `json:"-" bson:"addedAt"`
	UpdatedAt  float64         `json:"updatedAt" bson:"updatedAt"`
	StartedAt  float64         `json:"startedAt" bson:"startedAt"`
	StartPrice float64         `json:"startPrice" bson:"startPrice"`
	Held       float64         `json:"held" bson:"held"`
	Paid       float64         `json:"paid" bson:"paid"`
	Price      float64         `json:"price" bson:"price"`
	PriceAt    float64         `json:"priceAt" bson:"priceAt"`
	Value      float64         `json:"value" bson:"value"`
	Hold       float64         `json:"hold" bson:"hold"`
	Part       float64         `json:"part" bson:"part"`
	Joined     bool            `json:"joined" bson:"joined"`
	KeepUntil  *float64        `json:"keepUntil" bson:"keepUntil"`
	Since      float64         `json:"since" bson:"since"`
	Reason     string          `json:"reason" bson:"reason"`
	RulePart   float64         `json:"rulePart" bson:"rulePart"`
	RuleSince  *float64        `json:"ruleSince" bson:"ruleSince"`
	Orders     []*GuardOrder   `json:"orders" bson:"orders"`
	Trades     []*GuardTrade   `json:"trades" bson:"trades"`
	Curve      []*HoldingPoint `json:"curve" bson:"curve"`
	Bought     *Bought         `json:"bought" bson:"bought"`
	Gains      *HoldingGains   `json:"gains" bson:"gains"`
}

type Bought struct {
	Days     []float64 `json:"days" bson:"days"`
	Before   *float64  `json:"before" bson:"before"`
	Complete bool      `json:"complete" bson:"complete"`
}

type HoldingGains struct {
	Day  *Money `json:"day" bson:"day"`
	Year *Money `json:"year" bson:"year"`
	All  *Money `json:"all" bson:"all"`
}

type Money struct {
	Usd float64 `json:"usd" bson:"usd"`
	Cad float64 `json:"cad" bson:"cad"`
}

type HoldingPoint struct {
	T     float64 `json:"t" bson:"t"`
	Value float64 `json:"value" bson:"value"`
	Hold  float64 `json:"hold" bson:"hold"`
}

type HoldingInput struct {
	Symbol   string
	Units    float64
	Price    float64
	Currency string
	PaidCad  *float64
	BoughtOn *float64
}

type AssetTradesInput struct {
	Symbol string
	Trades []*HoldingTradeInput
}
