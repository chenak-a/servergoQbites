// Package market owns market data models and persistence.
package market

import "github.com/chenak/hackernews/users"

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

// Bot contains backtest series. T and PaperT are epoch seconds; event lists
// contain indices into the bar series.
type Bot struct {
	Stance, CyclePhase                 string
	BotMult, BhMult, EmaGapPct         float64
	StartIdx, CycleDay                 int
	T, Close, Ema, DeepBreak, InMarket []float64
	Equity, Hold, PaperT               []float64
	Entries, Trims, Exits              []int
	SwingBuys, SwingSells              []int
	Strategies                         []*PaperStrategy
	Validation                         *Validation
}

type PaperStrategy struct {
	Name, Reason     string
	Mult             float64
	Equity, Position []float64
}

// User preserves the legacy market model name.
type User = users.User
