package model

// The guard types are stored by the pipeline (GuardPanel) and by the paper bot
// (the rest) as served, except for GuardAccount.Own and Stale, which the store fills in.

type GuardPanel struct {
	UpdatedAt float64       `json:"updatedAt" bson:"updatedAt"`
	Start     float64       `json:"start" bson:"start"`
	Fee       float64       `json:"fee" bson:"fee"`
	T         []float64     `json:"t" bson:"t"`
	Equity    []float64     `json:"equity" bson:"equity"`
	Hold      []float64     `json:"hold" bson:"hold"`
	HoldUnits *float64      `json:"holdUnits" bson:"holdUnits"`
	Part      []float64     `json:"part" bson:"part"`
	Drop      float64       `json:"drop" bson:"drop"`
	HoldDrop  float64       `json:"holdDrop" bson:"holdDrop"`
	Trades    []*GuardTrade `json:"trades" bson:"trades"`
	Since     *float64      `json:"since" bson:"since"`
	Reason    string        `json:"reason" bson:"reason"`
	KeepUntil *float64      `json:"keepUntil" bson:"keepUntil"`
	InBadYear bool          `json:"inBadYear" bson:"inBadYear"`
}

// GuardStance is the end of a GuardPanel; the store reads only that much.
type GuardStance struct {
	Symbol    string   `json:"symbol" bson:"_id"`
	Part      float64  `json:"part" bson:"part"`
	Since     *float64 `json:"since" bson:"since"`
	Reason    string   `json:"reason" bson:"reason"`
	KeepUntil *float64 `json:"keepUntil" bson:"keepUntil"`
	InBadYear bool     `json:"inBadYear" bson:"inBadYear"`
	From      float64  `json:"from" bson:"from"`
	Start     float64  `json:"start" bson:"start"`
	Equity    float64  `json:"equity" bson:"equity"`
	Hold      float64  `json:"hold" bson:"hold"`
	Drop      float64  `json:"drop" bson:"drop"`
	HoldDrop  float64  `json:"holdDrop" bson:"holdDrop"`
}

type GuardAccount struct {
	Own       bool             `json:"own" bson:"-"`
	StartedAt float64          `json:"startedAt" bson:"startedAt"`
	UpdatedAt float64          `json:"updatedAt" bson:"updatedAt"`
	Stale     bool             `json:"stale" bson:"-"`
	Fee       float64          `json:"fee" bson:"fee"`
	Start     float64          `json:"start" bson:"start"`
	Equity    float64          `json:"equity" bson:"equity"`
	Hold      float64          `json:"hold" bson:"hold"`
	Cash      float64          `json:"cash" bson:"cash"`
	Fees      float64          `json:"fees" bson:"fees"`
	Drop      float64          `json:"drop" bson:"drop"`
	HoldDrop  float64          `json:"holdDrop" bson:"holdDrop"`
	Positions []*GuardPosition `json:"positions" bson:"positions"`
	Orders    []*GuardOrder    `json:"orders" bson:"orders"`
	Trades    []*GuardTrade    `json:"trades" bson:"trades"`
	Lines     *GuardLines      `json:"lines" bson:"lines"`
	Next      *GuardNext       `json:"next" bson:"next"`
	BadYears  []*GuardPeriod   `json:"badYears" bson:"badYears"`
	InBadYear bool             `json:"inBadYear" bson:"inBadYear"`
	Usdcad    *float64         `json:"usdcad" bson:"usdcad"`
}

type GuardPosition struct {
	Symbol    string    `json:"symbol" bson:"symbol"`
	Units     float64   `json:"units" bson:"units"`
	Price     float64   `json:"price" bson:"price"`
	PriceAt   float64   `json:"priceAt" bson:"priceAt"`
	Value     float64   `json:"value" bson:"value"`
	Paid      float64   `json:"paid" bson:"paid"`
	Gain      *float64  `json:"gain" bson:"gain"`
	Share     float64   `json:"share" bson:"share"`
	Part      float64   `json:"part" bson:"part"`
	Waiting   float64   `json:"waiting" bson:"waiting"`
	Since     *float64  `json:"since" bson:"since"`
	Reason    string    `json:"reason" bson:"reason"`
	KeepUntil *float64  `json:"keepUntil" bson:"keepUntil"`
	Dip       *GuardDip `json:"dip" bson:"dip"`
	Joined    bool      `json:"joined" bson:"joined"`
}

type GuardDip struct {
	Value float64 `json:"value" bson:"value"`
	Paid  float64 `json:"paid" bson:"paid"`
	Price float64 `json:"price" bson:"price"`
	Since float64 `json:"since" bson:"since"`
	Until float64 `json:"until" bson:"until"`
}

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

type GuardLines struct {
	Bitcoin *GuardLine `json:"bitcoin" bson:"bitcoin"`
	Nasdaq  *GuardLine `json:"nasdaq" bson:"nasdaq"`
}

type GuardLine struct {
	Price    float64 `json:"price" bson:"price"`
	Close    float64 `json:"close" bson:"close"`
	ClosedOn float64 `json:"closedOn" bson:"closedOn"`
	Level    float64 `json:"level" bson:"level"`
	SellAt   float64 `json:"sellAt" bson:"sellAt"`
	BuyAt    float64 `json:"buyAt" bson:"buyAt"`
	Out      bool    `json:"out" bson:"out"`
	Since    float64 `json:"since" bson:"since"`
}

type GuardNext struct {
	Coins         float64 `json:"coins" bson:"coins"`
	Stocks        float64 `json:"stocks" bson:"stocks"`
	Month         float64 `json:"month" bson:"month"`
	UsOpen        bool    `json:"usOpen" bson:"usOpen"`
	UsCloses      float64 `json:"usCloses" bson:"usCloses"`
	CoinsDecided  float64 `json:"coinsDecided" bson:"coinsDecided"`
	StocksDecided float64 `json:"stocksDecided" bson:"stocksDecided"`
}

type GuardPeriod struct {
	From  float64 `json:"from" bson:"from"`
	Until float64 `json:"until" bson:"until"`
}

type GuardPoint struct {
	T      float64 `json:"t" bson:"_id"`
	Equity float64 `json:"equity" bson:"equity"`
	Hold   float64 `json:"hold" bson:"hold"`
}

type GuardPast struct {
	T        []float64       `json:"t" bson:"t"`
	Equity   []float64       `json:"equity" bson:"equity"`
	Hold     []float64       `json:"hold" bson:"hold"`
	Drop     float64         `json:"drop" bson:"drop"`
	HoldDrop float64         `json:"holdDrop" bson:"holdDrop"`
	Trades   []*GuardTrade   `json:"trades" bson:"trades"`
	Lines    *GuardLinesPast `json:"lines" bson:"lines"`
}

type GuardLinesPast struct {
	Bitcoin *GuardLinePast `json:"bitcoin" bson:"bitcoin"`
	Nasdaq  *GuardLinePast `json:"nasdaq" bson:"nasdaq"`
}

type GuardLinePast struct {
	T     []float64 `json:"t" bson:"t"`
	Close []float64 `json:"close" bson:"close"`
	Level []float64 `json:"level" bson:"level"`
}

type DollarRates struct {
	T   []float64 `json:"t" bson:"day"`
	Cad []float64 `json:"cad" bson:"close"`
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
