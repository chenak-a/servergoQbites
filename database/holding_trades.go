package database

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	dayMs = 86_400_000
	// The dollar's rate is known since 2005.
	firstDay = 1_104_537_600_000
	// Two lists this close cover the days between them too: a list begins and
	// ends with a trade, not with the days that were asked for.
	sameList = 45 * dayMs
)

// ImportTrades records what a broker's list says about the held assets for the days
// from one to another, and returns every holding.
func (s *HoldingsStore) ImportTrades(ctx context.Context, from, until float64, assets []*model.AssetTradesInput) ([]*model.Holding, error) {
	now := float64(time.Now().UnixMilli())
	if !isPastDay(from, now) || !isPastDay(until, now) || from > until {
		return nil, fmt.Errorf("a list must cover UTC days since 2005")
	}
	held, err := s.Holdings(ctx)
	if err != nil {
		return nil, err
	}

	listed := map[string]bool{}
	writes := []mongo.WriteModel{}
	for _, a := range assets {
		h := find(held, a.Symbol)
		if h == nil || listed[a.Symbol] {
			return nil, fmt.Errorf("%q is not held, or listed twice", a.Symbol)
		}
		listed[a.Symbol] = true
		for _, t := range a.Trades {
			if err := checkTrade(t, from, until); err != nil {
				return nil, fmt.Errorf("%s: %w", a.Symbol, err)
			}
		}
		// Without trades it says less than a day typed in, or than the list of another account.
		if len(a.Trades) == 0 && (h.BoughtOn() != nil || slices.ContainsFunc(h.Trades, func(t *model.HoldingTradeInput) bool { return t.Day >= from && t.Day <= until })) {
			continue
		}
		addList(h, from, until, a.Trades)
		writes = append(writes, mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": h.Symbol}).
			SetUpdate(bson.M{"$set": bson.M{"trades": h.Trades, "tradesFrom": h.TradesFrom, "tradesUntil": h.TradesUntil}}))
	}
	if len(writes) > 0 {
		if _, err := s.desk.Collection(holdingsColl).BulkWrite(ctx, writes); err != nil {
			return nil, err
		}
	}
	return s.Holdings(ctx)
}

// addList puts the trades of a list in place of those known for its days. The days
// covered grow with it, or stay the latest ones when the two lists are far apart.
func addList(h *model.Holding, from, until float64, trades []*model.HoldingTradeInput) {
	if h.TradesFrom != nil {
		for _, t := range h.Trades {
			if t.Day < from || t.Day > until {
				trades = append(trades, t)
			}
		}
		first, last := *h.TradesFrom, *h.TradesUntil
		if from-last <= sameList && first-until <= sameList {
			from, until = min(from, first), max(until, last)
		} else if last > until {
			from, until = first, last
		}
	}
	h.Trades, h.TradesFrom, h.TradesUntil = trades, &from, &until
}

func checkTrade(t *model.HoldingTradeInput, from, until float64) error {
	switch {
	case t.Day < from || t.Day > until || !isDay(t.Day):
		return fmt.Errorf("a trade must be on a UTC day of the list")
	case t.Units == 0 || !(math.Abs(t.Units) <= maxAmount):
		return fmt.Errorf("the units of a trade must not be 0 and at most %.0f", maxAmount)
	case !(t.Money >= 0 && t.Money <= maxAmount):
		return fmt.Errorf("the money of a trade must be 0 to %.0f", maxAmount)
	case !isCurrency(t.Currency):
		return fmt.Errorf("the currency of a trade must be USD or CAD")
	}
	return nil
}

func isDay(ms float64) bool { return math.Mod(ms, dayMs) == 0 }

// isPastDay reports whether a time is a day since 2005. It can have begun already
// east of here.
func isPastDay(ms, now float64) bool { return isDay(ms) && ms >= firstDay && ms <= now+dayMs }
