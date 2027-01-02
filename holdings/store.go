package holdings

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	// Written here and read by the paper bot, which writes its view to holdingsLiveColl.
	holdingsColl     = "holdings"
	holdingsLiveColl = "holdings_live"

	typedIn    = "hand"
	fromReport = "wealthsimple"

	// The paper bot's reason of a holding the rule has not traded yet.
	untraded = "own"

	// MaxHoldings caps the entries of one report.
	MaxHoldings = 50
	maxAmount   = 1e12
	// An owner who follows the rule's trades gets other prices and fees, so the
	// amounts never match exactly.
	followed = 0.03
	// A form shows fewer digits than there are, so what it sends back unchanged
	// is off by this much at most.
	rounding = 1e-6
)

// The symbol becomes part of collection names in the pipeline.
var ticker = regexp.MustCompile(`^[A-Z0-9]{1,12}$`)

// Store accesses only the configured owner database.
type Store struct {
	desk *mongo.Database
}

func NewStore(desk *mongo.Database) *Store { return &Store{desk: desk} }

// HeldSymbols returns raw holding IDs for filtering the market registry.
func (s *Store) HeldSymbols(ctx context.Context) ([]any, error) {
	return s.desk.Collection(holdingsColl).Distinct(ctx, "_id", bson.M{})
}

// HeldSymbolNames returns only string holding IDs. Use HeldSymbolState when a
// consumer must distinguish no IDs from raw IDs that are not strings.
func (s *Store) HeldSymbolNames(ctx context.Context) ([]string, error) {
	names, _, err := s.HeldSymbolState(ctx)
	return names, err
}

// HeldSymbolState reports typed names and whether any raw IDs exist. The
// presence flag keeps malformed non-string IDs distinct from no holdings.
func (s *Store) HeldSymbolState(ctx context.Context) ([]string, bool, error) {
	held, err := s.HeldSymbols(ctx)
	if err != nil {
		return nil, false, err
	}
	names := make([]string, 0, len(held))
	for _, value := range held {
		if name, ok := value.(string); ok {
			names = append(names, name)
		}
	}
	return names, len(held) > 0, nil
}

func all(ctx context.Context, collection *mongo.Collection, filter bson.M, out any, opts ...*options.FindOptions) error {
	cursor, err := collection.Find(ctx, filter, opts...)
	if err != nil {
		return err
	}
	return cursor.All(ctx, out)
}

// Holdings returns what the owner holds, sorted by symbol, with the paper bot's view of each.
func (s *Store) Holdings(ctx context.Context) ([]*Holding, error) {
	holdings, live := []*Holding{}, []*HoldingLive{}
	if err := all(ctx, s.desk.Collection(holdingsColl), bson.M{}, &holdings, options.Find().SetSort(bson.M{"_id": 1})); err != nil {
		return nil, err
	}
	if err := all(ctx, s.desk.Collection(holdingsLiveColl), bson.M{}, &live); err != nil {
		return nil, err
	}
	for _, h := range holdings {
		// A view with another time is of the holding before it was recorded again.
		if i := slices.IndexFunc(live, func(l *HoldingLive) bool { return l.Symbol == h.Symbol && l.AddedAt == h.AddedAt }); i >= 0 {
			h.Live = live[i]
		}
	}
	return holdings, nil
}

// SetHolding records what the owner holds of one asset, 0 when all of it was sold, and returns every holding.
func (s *Store) SetHolding(ctx context.Context, holding HoldingInput) ([]*Holding, error) {
	now := float64(time.Now().UnixMilli())
	if holding.Units == 0 {
		return s.sellAll(ctx, holding.Symbol, now)
	}
	return s.record(ctx, typedIn, []*HoldingInput{&holding}, now)
}

func (s *Store) sellAll(ctx context.Context, symbol string, at float64) ([]*Holding, error) {
	held, err := s.Holdings(ctx)
	if err != nil {
		return nil, err
	}
	old := find(held, symbol)
	if old == nil {
		return nil, fmt.Errorf("%s: units must be above 0, none are held yet", symbol)
	}
	if _, err := s.desk.Collection(holdingsColl).BulkWrite(ctx, []mongo.WriteModel{takeOff(old, at)}); err != nil {
		return nil, err
	}
	return s.Holdings(ctx)
}

// takeOff is for a holding the owner has sold. While the rule is out of it too it
// stays without units, so that the rule can tell when to buy it back.
func takeOff(old *Holding, at float64) mongo.WriteModel {
	filter := bson.M{"_id": old.Symbol}
	if old.Live != nil && old.Live.Part == 0 {
		return mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(bson.M{"$set": bson.M{"units": 0.0, "unitsAt": at}})
	}
	return mongo.NewDeleteOneModel().SetFilter(filter)
}

// ImportHoldings records the holdings of a broker's report and returns every holding.
// asOf is when the report was made, or nil if it does not say.
func (s *Store) ImportHoldings(ctx context.Context, report []*HoldingInput, asOf *float64) ([]*Holding, error) {
	if len(report) == 0 || len(report) > MaxHoldings {
		return nil, fmt.Errorf("a report must have 1 to %d holdings, not %d", MaxHoldings, len(report))
	}
	at := float64(time.Now().UnixMilli())
	if asOf != nil {
		if !(*asOf >= firstDay && *asOf <= at+dayMs) {
			return nil, fmt.Errorf("asOf must be a time since 2005")
		}
		at = min(*asOf, at)
	}
	return s.record(ctx, fromReport, report, at)
}

// RemoveHolding forgets a holding and returns the others.
func (s *Store) RemoveHolding(ctx context.Context, symbol string) ([]*Holding, error) {
	if _, err := s.desk.Collection(holdingsColl).DeleteOne(ctx, bson.M{"_id": symbol}); err != nil {
		return nil, err
	}
	return s.Holdings(ctx)
}

// record writes what the owner had at a time.
func (s *Store) record(ctx context.Context, source string, entries []*HoldingInput, at float64) ([]*Holding, error) {
	held, err := s.Holdings(ctx)
	if err != nil {
		return nil, err
	}

	now := float64(time.Now().UnixMilli())
	listed := map[string]bool{}
	writes := make([]mongo.WriteModel, 0, len(entries))
	for _, e := range entries {
		if err := checkEntry(e, now); err != nil {
			return nil, err
		}
		if listed[e.Symbol] {
			return nil, fmt.Errorf("%s is listed twice", e.Symbol)
		}
		listed[e.Symbol] = true

		h := &Holding{Symbol: e.Symbol, Units: e.Units, Taken: e.Units, Price: e.Price, Currency: e.Currency, PaidCad: e.PaidCad,
			Source: source, AddedAt: now, UnitsAt: at}
		if old := find(held, e.Symbol); old != nil {
			keep(h, old)
		}
		if e.BoughtOn != nil {
			h.Trades = []*HoldingTradeInput{{Day: *e.BoughtOn, Units: h.Units, Money: h.Units * h.Price, Currency: h.Currency}}
			h.TradesFrom, h.TradesUntil, h.UnitsAt = nil, nil, at
		} else if source == typedIn && h.BoughtOn() != nil {
			h.Trades = nil
		}
		writes = append(writes, mongo.NewReplaceOneModel().SetFilter(bson.M{"_id": h.Symbol}).SetReplacement(h).SetUpsert(true))
	}
	if source == fromReport {
		for _, old := range held {
			if old.Source == fromReport && !listed[old.Symbol] {
				writes = append(writes, takeOff(old, at))
			}
		}
	}
	if _, err := s.desk.Collection(holdingsColl).BulkWrite(ctx, writes); err != nil {
		return nil, err
	}
	return s.Holdings(ctx)
}

// find returns the holding of a symbol, or nil.
func find(held []*Holding, symbol string) *Holding {
	if i := slices.IndexFunc(held, func(h *Holding) bool { return h.Symbol == symbol }); i >= 0 {
		return held[i]
	}
	return nil
}

// keep carries over what recording a holding again does not change.
func keep(h, old *Holding) {
	h.Trades, h.TradesFrom, h.TradesUntil = old.Trades, old.TradesFrom, old.TradesUntil
	if old.Source == fromReport {
		h.Source = fromReport // A correction by hand: the next report still decides whether it is there.
	}
	if within(rounding, h.Units, old.Units) {
		h.Units, h.Taken, h.UnitsAt = old.Units, old.Units, min(h.UnitsAt, old.UnitsAt)
		if h.PaidCad == nil && h.Currency == old.Currency && within(rounding, h.Price, old.Price) {
			h.Price, h.PaidCad = old.Price, old.PaidCad
		}
	}
	if carriesOn(old, h.Units) {
		h.AddedAt = old.AddedAt
		if old.Live != nil && old.Live.Reason != untraded {
			h.Taken = old.Taken
		}
	}
}

func checkEntry(e *HoldingInput, now float64) error {
	inRange := func(v float64) bool { return v > 0 && v <= maxAmount }
	switch {
	case !ticker.MatchString(e.Symbol):
		return fmt.Errorf("%q is not a ticker", e.Symbol)
	case !inRange(e.Units):
		return fmt.Errorf("%s: units must be above 0 and at most %.0f", e.Symbol, maxAmount)
	case !inRange(e.Price):
		return fmt.Errorf("%s: price must be above 0 and at most %.0f", e.Symbol, maxAmount)
	case !isCurrency(e.Currency):
		return fmt.Errorf("%s: currency must be USD or CAD", e.Symbol)
	case e.PaidCad != nil && !inRange(*e.PaidCad):
		return fmt.Errorf("%s: paidCad must be above 0 and at most %.0f", e.Symbol, maxAmount)
	case e.BoughtOn != nil && !isPastDay(*e.BoughtOn, now):
		return fmt.Errorf("%s: boughtOn must be a UTC day since 2005", e.Symbol)
	}
	return nil
}

func isCurrency(c string) bool { return c == "USD" || c == "CAD" }

// carriesOn reports whether the owner has what the rule holds, so that recording
// it again does not start the rule again.
func carriesOn(old *Holding, units float64) bool {
	held := old.Units
	if old.Live != nil {
		held = old.Live.Held
	}
	return within(followed, units, held)
}

// within reports whether x is off from y by at most a share of y.
func within(share, x, y float64) bool { return math.Abs(x-y) <= share*y }
