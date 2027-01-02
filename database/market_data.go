package database

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/chenak/hackernews/graph/model"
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

// loadDatastore fetches the asset-registry document for an asset.
func (s *MarketStore) loadDatastore(ctx context.Context, name string) (datastoreDoc, error) {
	var ds datastoreDoc
	err := s.marketCollection(datastoreColl).FindOne(ctx, bson.M{"name": name}).Decode(&ds)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ds, fmt.Errorf("asset %q: %w", name, ErrNotFound)
	}
	return ds, err
}

func decodeCandles(ctx context.Context, cursor *mongo.Cursor) ([]*model.Data, error) {
	defer cursor.Close(ctx)
	var out []*model.Data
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
func (s *MarketStore) Data(ctx context.Context, name string) (*model.Crypto, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	page, err := s.Candles(ctx, name, nil, MaxCandleLimit)
	if err != nil {
		return nil, err
	}
	return &model.Crypto{
		Name:       ds.Name,
		Time:       ds.TimeFrame.Label,
		Projection: ds.Projection,
		Gainlose:   ds.GainLose.toModel(),
		Data:       page.Data,
	}, nil
}

// CryptoMeta returns just the per-asset header metadata (name, timeframe,
// projection, gain/loss) without loading any candles.
func (s *MarketStore) CryptoMeta(ctx context.Context, name string) (*model.CryptoMeta, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	return &model.CryptoMeta{
		Name:       ds.Name,
		Time:       ds.TimeFrame.Label,
		Projection: ds.Projection,
		Gainlose:   ds.GainLose.toModel(),
	}, nil
}

// Candles returns a page of candles for lazy / infinite-scroll loading. With
// `before == nil` it returns the most recent `limit` bars; pass the oldest
// loaded opentime as `before` to backfill the next older page. Sort and limit
// run in Mongo on the "Open time" index the pipeline maintains.
func (s *MarketStore) Candles(ctx context.Context, name string, before *float64, limit int) (*model.CandlePage, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	coll := s.marketCollection(ds.TimeFrame.CandleColl)

	var first candleDoc
	err = coll.FindOne(ctx, bson.M{},
		options.FindOne().SetSort(bson.D{{Key: openTimeField, Value: 1}})).Decode(&first)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &model.CandlePage{Data: []*model.Data{}}, nil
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
	data := make([]*model.Data, len(desc))
	for i := range desc {
		data[len(desc)-1-i] = desc[i]
	}
	hasMore := len(data) > 0 && data[0].Hcl.Opentime > first.OpenTime
	return &model.CandlePage{Data: data, HasMore: hasMore, Earliest: first.OpenTime}, nil
}

// Bot returns the backend-computed trading-bot state for an asset, or an
// UNKNOWN stance when the pipeline has not produced one.
func (s *MarketStore) Bot(ctx context.Context, name string) (*model.Bot, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	if ds.TimeFrame.BotColl == "" {
		return &model.Bot{Stance: stanceUnknown}, nil
	}
	var bot botDoc
	err = s.marketCollection(ds.TimeFrame.BotColl).FindOne(ctx, botDocKey).Decode(&bot)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &model.Bot{Stance: stanceUnknown}, nil
	}
	if err != nil {
		return nil, err
	}
	return bot.toModel(), nil
}

// User returns a user's crypto balances.
func (s *MarketStore) User(ctx context.Context, name string) (*model.User, error) {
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
// non-nil so the GraphQL fields marshal as [] rather than null.
func (s *MarketStore) ListSymbols(ctx context.Context) (crypto []string, stocks []string, err error) {
	held, err := s.heldSymbols.heldSymbols(ctx)
	if err != nil {
		return nil, nil, err
	}
	shown := bson.M{}
	if len(held) > 0 {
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
		if isCrypto(name) {
			crypto = append(crypto, name)
		} else {
			stocks = append(stocks, name)
		}
	}
	sort.Strings(crypto)
	sort.Strings(stocks)
	return crypto, stocks, nil
}

func isCrypto(name string) bool {
	const quote = "USDT"
	return len(name) > len(quote) && name[len(name)-len(quote):] == quote
}
