package fallguard

import "github.com/chenak/hackernews/exchangerates"

// These types describe pipeline and paper-bot documents. Own and Stale are
// computed on read rather than stored.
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

// DollarRates preserves the original Fall Guard model name.
type DollarRates = exchangerates.DollarRates
