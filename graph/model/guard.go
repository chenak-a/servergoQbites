package model

import (
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/holdings"
)

// The capability packages own these types; aliases preserve the Go API.
type GuardPanel = fallguard.GuardPanel
type GuardStance = fallguard.GuardStance
type GuardAccount = fallguard.GuardAccount
type GuardPosition = fallguard.GuardPosition
type GuardDip = fallguard.GuardDip
type GuardOrder = fallguard.GuardOrder
type GuardTrade = fallguard.GuardTrade
type GuardLines = fallguard.GuardLines
type GuardLine = fallguard.GuardLine
type GuardNext = fallguard.GuardNext
type GuardPeriod = fallguard.GuardPeriod
type GuardPoint = fallguard.GuardPoint
type GuardPast = fallguard.GuardPast
type GuardLinesPast = fallguard.GuardLinesPast
type GuardLinePast = fallguard.GuardLinePast
type DollarRates = fallguard.DollarRates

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

type HoldingLive = holdings.HoldingLive
type Bought = holdings.Bought
type HoldingGains = holdings.HoldingGains
type Money = holdings.Money
type HoldingPoint = holdings.HoldingPoint
