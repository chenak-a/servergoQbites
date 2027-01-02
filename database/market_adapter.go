package database

import (
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/market"
)

func marketMeta(m market.Metadata) *model.CryptoMeta {
	return &model.CryptoMeta{Name: m.Name, Time: m.Timeframe, Projection: m.Projection,
		Gainlose: &model.GainLoss{D: m.Returns.Day, W: m.Returns.Week, M: m.Returns.Month}}
}

func marketCandles(candles []market.Candle) []*model.Data {
	out := make([]*model.Data, len(candles))
	for i, c := range candles {
		out[i] = &model.Data{
			Hcl: &model.Hcl{Opentime: c.OpenTime, Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume},
			Formula: &model.Formula{
				Rsi:   &model.Rsi{Value: c.RSI, K: c.RSIK, D: c.RSID},
				Aroon: &model.Aroon{Up: c.AroonUp, Down: c.AroonDown},
				Macd:  &model.Macd{Line: c.MACD, Histogram: c.MACDSignal},
				Z:     &model.Zscore{Value: c.Z, Mid: c.ZMid, Hi: c.ZHigh, Lo: c.ZLow}, Ema: c.EMA,
			},
			Ai: &model.Ai{Bigmome: &model.Bigmome{}, Sell: &model.Sell{}, Smallmome: &model.Smallmome{},
				Buy: &model.Buy{}, Mome: &model.Mome{},
				Other: &model.Other{Buysell: c.Signal.Value, BUYSELLevel: c.Signal.Label, BUYSELLconf: c.Signal.Confidence,
					Action: c.Signal.Action, ACTIONconf: c.Signal.ActionConfidence, ACTIONref: c.Signal.ActionReference}},
		}
	}
	return out
}

func marketBot(b *market.Bot) *model.Bot {
	var strategies []*model.PaperStrategy
	if b.Strategies != nil {
		strategies = make([]*model.PaperStrategy, len(b.Strategies))
		for i, s := range b.Strategies {
			strategies[i] = &model.PaperStrategy{Name: s.Name, Mult: s.Mult, Reason: s.Reason, Equity: s.Equity, Position: s.Position}
		}
	}
	return &model.Bot{
		Stance: b.Stance, BotMult: b.BotMult, BhMult: b.BhMult, EmaGapPct: b.EmaGapPct,
		StartIdx: b.StartIdx, T: b.T, Close: b.Close, Ema: b.Ema, DeepBreak: b.DeepBreak,
		InMarket: b.InMarket, Equity: b.Equity, Hold: b.Hold, Entries: b.Entries,
		Trims: b.Trims, Exits: b.Exits, SwingBuys: b.SwingBuys, SwingSells: b.SwingSells,
		CyclePhase: b.CyclePhase, CycleDay: b.CycleDay, PaperT: b.PaperT, Strategies: strategies,
		Validation: b.Validation,
	}
}
