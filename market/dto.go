package market

// Typed BSON views over the Mongo documents. Decoding into these structs (via
// the driver's bson tags) keeps the rest of the package from reaching into
// bson.M with stringly-typed keys, and the driver already tolerates
// missing/renamed fields by leaving zero values — so a Python-side schema
// migration can't panic the API.

// timeFrame routes an asset to its candle/bot collections and carries its label.
type timeFrame struct {
	Label      string `bson:"heur"`
	CandleColl string `bson:"dataid"`
	BotColl    string `bson:"botid"`
}

// gainLose holds the trailing return figures shown in the header/watchlist.
type gainLose struct {
	Day   float64 `bson:"24h"`
	Week  float64 `bson:"1w"`
	Month float64 `bson:"1M"`
}

func (g gainLose) toModel() Returns {
	return Returns{Month: g.Month, Week: g.Week, Day: g.Day}
}

// datastoreDoc is a document in the `datastore` collection (the asset registry).
type datastoreDoc struct {
	Name       string    `bson:"name"`
	Projection float64   `bson:"projection"`
	TimeFrame  timeFrame `bson:"TimeFrame"`
	GainLose   gainLose  `bson:"gainlose"`
}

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

// botDoc is the precomputed bot state stored under {_key:"bot"}. Bar-index and
// timestamp arrays are stored as integers, so they are typed as such here and
// widened to float64 for consumers of the time series.
type botDoc struct {
	Stance     string             `bson:"stance"`
	BotMult    float64            `bson:"botMult"`
	BhMult     float64            `bson:"bhMult"`
	EmaGapPct  float64            `bson:"emaGapPct"`
	StartIdx   int                `bson:"startIdx"`
	Time       []int64            `bson:"t"`
	Close      []float64          `bson:"close"`
	Ema        []float64          `bson:"ema"`
	DeepBreak  []float64          `bson:"deepBreak"`
	InMarket   []float64          `bson:"inMarket"`
	Equity     []float64          `bson:"equity"`
	Hold       []float64          `bson:"hold"`
	Entries    []int              `bson:"entries"`
	Trims      []int              `bson:"trims"`
	Exits      []int              `bson:"exits"`
	SwingBuys  []int              `bson:"swingBuys"`
	SwingSells []int              `bson:"swingSells"`
	CyclePhase string             `bson:"cyclePhase"`
	CycleDay   int                `bson:"cycleDay"`
	PaperT     []int64            `bson:"paperT"`
	Strategies []paperStrategyDoc `bson:"strategies"`
	Validation *Validation        `bson:"validation"`
}

type paperStrategyDoc struct {
	Name     string    `bson:"name"`
	Mult     float64   `bson:"mult"`
	Reason   string    `bson:"reason"`
	Equity   []float64 `bson:"equity"`
	Position []float64 `bson:"position"`
}

func (b botDoc) toModel() *Bot {
	strategies := make([]*PaperStrategy, len(b.Strategies))
	for i, s := range b.Strategies {
		strategies[i] = &PaperStrategy{
			Name: s.Name, Mult: s.Mult, Reason: s.Reason,
			Equity: nonNil(s.Equity), Position: nonNil(s.Position),
		}
	}
	return &Bot{
		PaperT:     int64sToFloats(b.PaperT),
		Strategies: strategies,
		Stance:     b.Stance,
		BotMult:    b.BotMult,
		BhMult:     b.BhMult,
		EmaGapPct:  b.EmaGapPct,
		StartIdx:   b.StartIdx,
		T:          int64sToFloats(b.Time),
		Close:      b.Close,
		Ema:        b.Ema,
		DeepBreak:  b.DeepBreak,
		InMarket:   b.InMarket,
		Equity:     b.Equity,
		Hold:       b.Hold,
		Entries:    b.Entries,
		Trims:      b.Trims,
		Exits:      b.Exits,
		SwingBuys:  b.SwingBuys,
		SwingSells: b.SwingSells,
		CyclePhase: b.CyclePhase,
		CycleDay:   b.CycleDay,
		Validation: b.Validation.WithNonNilLists(),
	}
}

// userDoc mirrors a document in the `usercrypto` collection.
type userDoc struct {
	UserName string             `bson:"UserName"`
	Balance  map[string]float64 `bson:"balance"`
}

func (u userDoc) toModel() *User {
	return &User{Name: u.UserName, Balances: u.Balance}
}

func nonNil(in []float64) []float64 {
	if in == nil {
		return []float64{}
	}
	return in
}

func int64sToFloats(in []int64) []float64 {
	out := make([]float64, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}
