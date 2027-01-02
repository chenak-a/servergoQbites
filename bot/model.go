// Package bot owns precomputed strategy and backtest results.
package bot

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
