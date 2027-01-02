// Package candles owns candle and market metadata reads.
package candles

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
