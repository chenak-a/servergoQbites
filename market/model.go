// Package market owns market data models and persistence.
package market

import (
	"github.com/chenak/hackernews/bot"
	"github.com/chenak/hackernews/users"
)

// Asset is the registry metadata and a page of recent candles.
type Asset struct {
	Metadata Metadata
	Candles  []Candle
}

type Metadata struct {
	Name, Timeframe string
	Projection      float64
	Returns         Returns
}

type Returns struct {
	Day, Week, Month float64
}

// Candle records one bar. OpenTime is in epoch milliseconds; MACDSignal is
// the signal line stored by the pipeline in its historical "histogram" column.
type Candle struct {
	OpenTime, Open, High, Low, Close, Volume float64
	RSI, RSIK, RSID, AroonUp, AroonDown      float64
	MACD, MACDSignal, Z, ZMid, ZHigh, ZLow   float64
	EMA                                      float64
	Signal                                   Signal
}

// Signal distinguishes the retrospectively labeled signal from the action
// known at the time. ActionReference is an epoch-millisecond candle time.
type Signal struct {
	Value, Confidence, Action, ActionConfidence, ActionReference float64
	Label                                                        string
}

type CandlePage struct {
	Candles  []Candle
	HasMore  bool
	Earliest float64
}

// These aliases preserve the legacy market model names.
type Bot = bot.Bot
type PaperStrategy = bot.PaperStrategy
type Validation = bot.Validation
type Scorecard = bot.Scorecard
type StressWindow = bot.StressWindow
type NamedValue = bot.NamedValue
type SignalHitRate = bot.SignalHitRate
type Sensitivity = bot.Sensitivity
type SweepResult = bot.SweepResult
type SweepRow = bot.SweepRow
type SignalIntegrity = bot.SignalIntegrity

// User preserves the legacy market model name.
type User = users.User
