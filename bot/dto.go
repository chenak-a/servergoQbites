package bot

// botDoc is the precomputed bot state stored under {_key:"bot"}. Bar-index and
// timestamp arrays are stored as integers, so they are widened to float64 for
// the API model.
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
