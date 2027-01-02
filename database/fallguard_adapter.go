package database

import (
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/graph/model"
)

func mapGuardSlice[A, B any](in []*A, convert func(*A) *B) []*B {
	if in == nil {
		return nil
	}
	out := make([]*B, len(in))
	for i, v := range in {
		out[i] = convert(v)
	}
	return out
}

func guardTrade(v *fallguard.GuardTrade) *model.GuardTrade {
	if v == nil {
		return nil
	}
	m := model.GuardTrade(*v)
	return &m
}

func guardPanel(v *fallguard.GuardPanel) *model.GuardPanel {
	if v == nil {
		return nil
	}
	return &model.GuardPanel{UpdatedAt: v.UpdatedAt, Start: v.Start, Fee: v.Fee,
		T: v.T, Equity: v.Equity, Hold: v.Hold, HoldUnits: v.HoldUnits, Part: v.Part,
		Drop: v.Drop, HoldDrop: v.HoldDrop, Trades: mapGuardSlice(v.Trades, guardTrade),
		Since: v.Since, Reason: v.Reason, KeepUntil: v.KeepUntil, InBadYear: v.InBadYear}
}

func guardAccount(v *fallguard.GuardAccount) *model.GuardAccount {
	if v == nil {
		return nil
	}
	m := &model.GuardAccount{Own: v.Own, StartedAt: v.StartedAt, UpdatedAt: v.UpdatedAt,
		Stale: v.Stale, Fee: v.Fee, Start: v.Start, Equity: v.Equity, Hold: v.Hold,
		Cash: v.Cash, Fees: v.Fees, Drop: v.Drop, HoldDrop: v.HoldDrop,
		InBadYear: v.InBadYear, Usdcad: v.Usdcad}
	m.Positions = mapGuardSlice(v.Positions, func(x *fallguard.GuardPosition) *model.GuardPosition {
		if x == nil {
			return nil
		}
		y := &model.GuardPosition{Symbol: x.Symbol, Units: x.Units, Price: x.Price, PriceAt: x.PriceAt,
			Value: x.Value, Paid: x.Paid, Gain: x.Gain, Share: x.Share, Part: x.Part, Waiting: x.Waiting,
			Since: x.Since, Reason: x.Reason, KeepUntil: x.KeepUntil, Joined: x.Joined}
		if x.Dip != nil {
			d := model.GuardDip(*x.Dip)
			y.Dip = &d
		}
		return y
	})
	m.Orders = mapGuardSlice(v.Orders, func(x *fallguard.GuardOrder) *model.GuardOrder {
		if x == nil {
			return nil
		}
		y := model.GuardOrder(*x)
		return &y
	})
	m.Trades = mapGuardSlice(v.Trades, guardTrade)
	if v.Lines != nil {
		m.Lines = &model.GuardLines{}
		line := func(x *fallguard.GuardLine) *model.GuardLine {
			if x == nil {
				return nil
			}
			y := model.GuardLine(*x)
			return &y
		}
		m.Lines.Bitcoin, m.Lines.Nasdaq = line(v.Lines.Bitcoin), line(v.Lines.Nasdaq)
	}
	if v.Next != nil {
		n := model.GuardNext(*v.Next)
		m.Next = &n
	}
	m.BadYears = mapGuardSlice(v.BadYears, func(x *fallguard.GuardPeriod) *model.GuardPeriod {
		if x == nil {
			return nil
		}
		y := model.GuardPeriod(*x)
		return &y
	})
	return m
}

func guardPast(v *fallguard.GuardPast) *model.GuardPast {
	if v == nil {
		return nil
	}
	m := &model.GuardPast{T: v.T, Equity: v.Equity, Hold: v.Hold, Drop: v.Drop,
		HoldDrop: v.HoldDrop, Trades: mapGuardSlice(v.Trades, guardTrade)}
	if v.Lines != nil {
		line := func(x *fallguard.GuardLinePast) *model.GuardLinePast {
			if x == nil {
				return nil
			}
			y := model.GuardLinePast(*x)
			return &y
		}
		m.Lines = &model.GuardLinesPast{Bitcoin: line(v.Lines.Bitcoin), Nasdaq: line(v.Lines.Nasdaq)}
	}
	return m
}
