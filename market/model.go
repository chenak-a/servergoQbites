// Package market owns market data models and persistence.
package market

import (
	"github.com/chenak/hackernews/bot"
	"github.com/chenak/hackernews/candles"
	"github.com/chenak/hackernews/users"
)

// These aliases preserve the original market candle model names.
type Asset = candles.Asset
type Metadata = candles.Metadata
type Returns = candles.Returns
type Candle = candles.Candle
type Signal = candles.Signal
type CandlePage = candles.CandlePage

// These aliases preserve the legacy market model names.
type Bot = bot.Bot
type PaperStrategy = bot.PaperStrategy
type Validation = bot.Validation
type Scorecard = bot.Scorecard
type StressWindow = bot.StressWindow
type NamedValue = bot.NamedValue
type SignalHitRate = bot.SignalHitRate
type Sensitivity = bot.Sensitivity
type SweepResult = bot.SweepResult
type SweepRow = bot.SweepRow
type SignalIntegrity = bot.SignalIntegrity

// User preserves the legacy market model name.
type User = users.User
