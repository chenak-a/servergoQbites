package database

import (
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/holdings"
)

func holdingInput(h model.HoldingInput) holdings.HoldingInput {
	return holdings.HoldingInput{Symbol: h.Symbol, Units: h.Units, Price: h.Price,
		Currency: h.Currency, PaidCad: h.PaidCad, BoughtOn: h.BoughtOn}
}

func adaptHoldings(h []*holdings.Holding, err error) ([]*model.Holding, error) {
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, nil
	}
	out := make([]*model.Holding, len(h))
	for i, v := range h {
		if v == nil {
			continue
		}
		m := &model.Holding{Symbol: v.Symbol, Units: v.Units, Taken: v.Taken, Price: v.Price,
			Currency: v.Currency, PaidCad: v.PaidCad, Source: v.Source, AddedAt: v.AddedAt,
			UnitsAt: v.UnitsAt, TradesFrom: v.TradesFrom, TradesUntil: v.TradesUntil}
		if v.Trades != nil {
			m.Trades = make([]*model.HoldingTradeInput, len(v.Trades))
			for j, trade := range v.Trades {
				if trade != nil {
					t := model.HoldingTradeInput(*trade)
					m.Trades[j] = &t
				}
			}
		}
		m.Live = v.Live
		out[i] = m
	}
	return out, nil
}
