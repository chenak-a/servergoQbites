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
		m.Live = holdingLive(v.Live)
		out[i] = m
	}
	return out, nil
}

func holdingLive(v *holdings.HoldingLive) *model.HoldingLive {
	if v == nil {
		return nil
	}
	m := &model.HoldingLive{Symbol: v.Symbol, AddedAt: v.AddedAt, UpdatedAt: v.UpdatedAt,
		StartedAt: v.StartedAt, StartPrice: v.StartPrice, Held: v.Held, Paid: v.Paid,
		Price: v.Price, PriceAt: v.PriceAt, Value: v.Value, Hold: v.Hold, Part: v.Part,
		Joined: v.Joined, KeepUntil: v.KeepUntil, Since: v.Since, Reason: v.Reason,
		RulePart: v.RulePart, RuleSince: v.RuleSince}
	if v.Orders != nil {
		m.Orders = make([]*model.GuardOrder, len(v.Orders))
		for i, v := range v.Orders {
			if v != nil {
				x := model.GuardOrder(*v)
				m.Orders[i] = &x
			}
		}
	}
	if v.Trades != nil {
		m.Trades = make([]*model.GuardTrade, len(v.Trades))
		for i, v := range v.Trades {
			if v != nil {
				x := model.GuardTrade(*v)
				m.Trades[i] = &x
			}
		}
	}
	if v.Curve != nil {
		m.Curve = make([]*model.HoldingPoint, len(v.Curve))
		for i, v := range v.Curve {
			if v != nil {
				x := model.HoldingPoint(*v)
				m.Curve[i] = &x
			}
		}
	}
	if v.Bought != nil {
		x := model.Bought(*v.Bought)
		m.Bought = &x
	}
	if v.Gains != nil {
		m.Gains = &model.HoldingGains{}
		money := func(v *holdings.Money) *model.Money {
			if v == nil {
				return nil
			}
			x := model.Money(*v)
			return &x
		}
		m.Gains.Day, m.Gains.Year, m.Gains.All = money(v.Gains.Day), money(v.Gains.Year), money(v.Gains.All)
	}
	return m
}
