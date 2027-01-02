package candles

// Typed BSON views over the Mongo documents. Decoding into these structs (via
// the driver's bson tags) keeps the rest of the package from reaching into
// bson.M with stringly-typed keys, and the driver already tolerates
// missing/renamed fields by leaving zero values — so a Python-side schema
// migration can't panic the API.

// candleDoc is one OHLCV bar plus the indicators and signal the API exposes.
// Indicator families are grouped into their own typed blocks rather than a flat
// list of floats. Mongo stores the columns flat, so each block is decoded with
// `,inline` (the driver flattens its bson keys into the parent document).
type rsiBlock struct {
	Value float64 `bson:"rsi"`
	K     float64 `bson:"rsiK"`
	D     float64 `bson:"rsiD"`
}

type aroonBlock struct {
	Up   float64 `bson:"aroonu"`
	Down float64 `bson:"aroond"`
}

type macdBlock struct {
	Line      float64 `bson:"macd"`
	Histogram float64 `bson:"histogram"`
}

// zscoreBlock is the 30-day causal z-score plus its Gaussian mean-reversion
// bands in price space (mid=μ, hi=μ+2σ, lo=μ-2σ).
type zscoreBlock struct {
	Value float64 `bson:"z"`
	Mid   float64 `bson:"zMid"`
	Hi    float64 `bson:"zHi"`
	Lo    float64 `bson:"zLo"`
}

type candleDoc struct {
	OpenTime    float64     `bson:"Open time"`
	Open        float64     `bson:"Open"`
	High        float64     `bson:"High"`
	Low         float64     `bson:"Low"`
	Close       float64     `bson:"Close"`
	Volume      float64     `bson:"Volume"`
	Rsi         rsiBlock    `bson:",inline"`
	Aroon       aroonBlock  `bson:",inline"`
	Macd        macdBlock   `bson:",inline"`
	Z           zscoreBlock `bson:",inline"`
	Ema         float64     `bson:"ema"`
	Signal      float64     `bson:"BUYSELL"`
	SignalLabel string      `bson:"BUYSELLTYPE"`
	Confidence  float64     `bson:"BUYSELLCONF"`
	Action      float64     `bson:"ACTION"`
	ActionConf  float64     `bson:"ACTIONCONF"`
	ActionRef   float64     `bson:"ACTIONREF"`
}

func (c candleDoc) toModel() Candle {
	return Candle{
		OpenTime: c.OpenTime, Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume,
		RSI: c.Rsi.Value, RSIK: c.Rsi.K, RSID: c.Rsi.D, AroonUp: c.Aroon.Up, AroonDown: c.Aroon.Down,
		MACD: c.Macd.Line, MACDSignal: c.Macd.Histogram,
		Z: c.Z.Value, ZMid: c.Z.Mid, ZHigh: c.Z.Hi, ZLow: c.Z.Lo, EMA: c.Ema,
		Signal: Signal{Value: c.Signal, Label: c.SignalLabel, Confidence: c.Confidence,
			Action: c.Action, ActionConfidence: c.ActionConf, ActionReference: c.ActionRef},
	}
}
