package market

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/chenak/hackernews/marketbook"
	"github.com/chenak/hackernews/querylimits"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	datastoreColl = "datastore"
	userColl      = "usercrypto"
	openTimeField = "Open time"
	stanceUnknown = "UNKNOWN"
)

const (
	// DefaultCandleLimit is the page size when a caller asks for no bars or fewer.
	DefaultCandleLimit = querylimits.DefaultCandles
	// MaxCandleLimit caps how many candles one query field loads.
	MaxCandleLimit = querylimits.MaxCandles
)

// EffectiveCandleLimit returns how many candles a requested limit really loads.
// The complexity budget prices queries with it, so both must share this rule.
func EffectiveCandleLimit(limit int) int {
	return querylimits.Candles(limit)
}

// ErrNotFound is returned when an asset is not registered in the datastore.
var ErrNotFound = errors.New("not found")

// botDocKey selects the single precomputed bot-state document in a bot collection.
var botDocKey = bson.M{"_key": "bot"}

// Store reads market data and requests holding IDs for symbol filtering.
type Store struct {
	market      *mongo.Database
	books       *marketbook.Store
	heldSymbols func(context.Context) ([]any, bool, error)
}

// NewStore preserves the original raw-ID callback contract.
func NewStore(marketDB *mongo.Database, heldSymbols func(context.Context) ([]any, error)) *Store {
	return &Store{market: marketDB, books: marketbook.NewStore(marketDB), heldSymbols: func(ctx context.Context) ([]any, bool, error) {
		ids, err := heldSymbols(ctx)
		return ids, len(ids) > 0, err
	}}
}

// NewStoreWithHeldSymbols uses a typed owner-capability callback to filter
// market symbols without exposing MongoDB's untyped Distinct values. An empty
// result means no holdings; use NewStoreWithHeldSymbolState when the source
// distinguishes empty holdings from non-string IDs.
func NewStoreWithHeldSymbols(marketDB *mongo.Database, heldSymbols func(context.Context) ([]string, error)) *Store {
	return NewStoreWithHeldSymbolState(marketDB, func(ctx context.Context) ([]string, bool, error) {
		names, err := heldSymbols(ctx)
		return names, len(names) > 0, err
	})
}

// NewStoreWithHeldSymbolState accepts typed names and a separate presence
// flag, so nonempty source IDs that are not strings still enable filtering.
func NewStoreWithHeldSymbolState(marketDB *mongo.Database, heldSymbols func(context.Context) ([]string, bool, error)) *Store {
	return &Store{market: marketDB, books: marketbook.NewStore(marketDB), heldSymbols: func(ctx context.Context) ([]any, bool, error) {
		names, present, err := heldSymbols(ctx)
		if err != nil {
			return nil, false, err
		}
		values := make([]any, len(names))
		for i, name := range names {
			values[i] = name
		}
		return values, present, nil
	}}
}

func (s *Store) marketCollection(name string) *mongo.Collection {
	return s.market.Collection(name)
}

// loadDatastore fetches the asset-registry document for an asset.
func (s *Store) loadDatastore(ctx context.Context, name string) (datastoreDoc, error) {
	var ds datastoreDoc
	err := s.marketCollection(datastoreColl).FindOne(ctx, bson.M{"name": name}).Decode(&ds)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ds, fmt.Errorf("asset %q: %w", name, ErrNotFound)
	}
	return ds, err
}

func decodeCandles(ctx context.Context, cursor *mongo.Cursor) ([]Candle, error) {
	defer cursor.Close(ctx)
	var out []Candle
	for cursor.Next(ctx) {
		var c candleDoc
		if err := cursor.Decode(&c); err != nil {
			return nil, err
		}
		out = append(out, c.toModel())
	}
	return out, cursor.Err()
}

// Data returns an asset's header metadata together with its most recent
// `MaxCandleLimit` candles (ascending).
func (s *Store) Data(ctx context.Context, name string) (*Asset, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	page, err := s.Candles(ctx, name, nil, MaxCandleLimit)
	if err != nil {
		return nil, err
	}
	return &Asset{
		Metadata: Metadata{Name: ds.Name, Timeframe: ds.TimeFrame.Label,
			Projection: ds.Projection, Returns: ds.GainLose.toModel()},
		Candles: page.Candles,
	}, nil
}

// CryptoMeta returns just the per-asset header metadata (name, timeframe,
// projection, gain/loss) without loading any candles.
func (s *Store) CryptoMeta(ctx context.Context, name string) (*Metadata, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	return &Metadata{
		Name:       ds.Name,
		Timeframe:  ds.TimeFrame.Label,
		Projection: ds.Projection,
		Returns:    ds.GainLose.toModel(),
	}, nil
}

// Candles returns a page of candles for lazy / infinite-scroll loading. With
// `before == nil` it returns the most recent `limit` bars; pass the oldest
// loaded opentime as `before` to backfill the next older page. Sort and limit
// run in Mongo on the "Open time" index the pipeline maintains.
func (s *Store) Candles(ctx context.Context, name string, before *float64, limit int) (*CandlePage, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	coll := s.marketCollection(ds.TimeFrame.CandleColl)

	var first candleDoc
	err = coll.FindOne(ctx, bson.M{},
		options.FindOne().SetSort(bson.D{{Key: openTimeField, Value: 1}})).Decode(&first)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &CandlePage{Candles: []Candle{}}, nil
	}
	if err != nil {
		return nil, err
	}

	filter := bson.M{}
	if before != nil {
		filter = bson.M{openTimeField: bson.M{"$lt": *before}}
	}
	cursor, err := coll.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: openTimeField, Value: -1}}).
		SetLimit(int64(EffectiveCandleLimit(limit))))
	if err != nil {
		return nil, err
	}
	desc, err := decodeCandles(ctx, cursor)
	if err != nil {
		return nil, err
	}
	// The query is newest-first; reverse to ascending for the chart.
	data := make([]Candle, len(desc))
	for i := range desc {
		data[len(desc)-1-i] = desc[i]
	}
	hasMore := len(data) > 0 && data[0].OpenTime > first.OpenTime
	return &CandlePage{Candles: data, HasMore: hasMore, Earliest: first.OpenTime}, nil
}

// Bot returns the backend-computed trading-bot state for an asset, or an
// UNKNOWN stance when the pipeline has not produced one.
func (s *Store) Bot(ctx context.Context, name string) (*Bot, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	if ds.TimeFrame.BotColl == "" {
		return &Bot{Stance: stanceUnknown}, nil
	}
	var bot botDoc
	err = s.marketCollection(ds.TimeFrame.BotColl).FindOne(ctx, botDocKey).Decode(&bot)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &Bot{Stance: stanceUnknown}, nil
	}
	if err != nil {
		return nil, err
	}
	return bot.toModel(), nil
}

// User returns a user's crypto balances.
func (s *Store) User(ctx context.Context, name string) (*User, error) {
	var u userDoc
	err := s.marketCollection(userColl).FindOne(ctx, bson.M{"UserName": name}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("user %q: %w", name, ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return u.toModel(), nil
}

// ListSymbols returns the registered assets the owner holds, or all of them
// while no holding is recorded, split by class: crypto
// pairs are quoted in USDT, everything else is an equity/ETF. Both slices are
// non-nil even when no symbols match.
func (s *Store) ListSymbols(ctx context.Context) (crypto []string, stocks []string, err error) {
	held, hasHoldings, err := s.heldSymbols(ctx)
	if err != nil {
		return nil, nil, err
	}
	shown := bson.M{}
	if hasHoldings {
		shown["name"] = bson.M{"$in": held}
	}
	names, err := s.marketCollection(datastoreColl).Distinct(ctx, "name", shown)
	if err != nil {
		return nil, nil, err
	}
	crypto, stocks = []string{}, []string{}
	for _, n := range names {
		name, ok := n.(string)
		if !ok || name == "" {
			continue
		}
		if marketbook.IsCrypto(name) {
			crypto = append(crypto, name)
		} else {
			stocks = append(stocks, name)
		}
	}
	sort.Strings(crypto)
	sort.Strings(stocks)
	return crypto, stocks, nil
}
