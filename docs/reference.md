# GraphQL reference

<!-- Generated from graph/schema.graphqls by `go run ./cmd/gendocs`. Do not edit by hand. -->

Every query, mutation, type and field the Nexora API serves. For concepts, errors, limits and worked examples, see the [API guide](README.md).

## Queries

| Query | Returns | Description |
|---|---|---|
| [`crypto`](#query-crypto) | [`crypto`](#type-crypto)! | **Deprecated.** An asset's metadata plus its most recent candles (up to 5,000, ascending). |
| [`candles`](#query-candles) | [`CandlePage`](#type-candlepage)! | A page of candles, ascending by `opentime`, for lazy or infinite-scroll loading. |
| [`cryptoMeta`](#query-cryptometa) | [`CryptoMeta`](#type-cryptometa)! | An asset's header metadata without any candles: timeframe, projection and trailing price changes. Cheap enough to poll. |
| [`User`](#query-user) | [`User`](#type-user)! | A user's crypto balances as last synced by the pipeline. |
| [`symbols`](#query-symbols) | [`Symbols`](#type-symbols)! | The assets to show, split by class and sorted alphabetically: the registered ones the owner holds, or every registered one while no holding is recorded. |
| [`bot`](#query-bot) | [`Bot`](#type-bot)! | The trading bot's backtest, paper strategies and validation for one asset. |
| [`orderBook`](#query-orderbook) | [`OrderBook`](#type-orderbook) | The live order book and recent public trades of a crypto pair, with the large resting orders ("walls") in it. Rewritten about once a second. |
| [`tradeBook`](#query-tradebook) | [`TradeBook`](#type-tradebook) | How many shares of a stock changed hands at each price, today and over the last 5 trading days. Refreshed every few minutes while the US market is open. |
| [`paperBot`](#query-paperbot) | [`PaperBot`](#type-paperbot) | **Deprecated.** The live paper account of the call-delta strategy: long-term buys, and sells that protect the money. No real orders are placed. Null until the bot has run once. |
| [`paperChallenger`](#query-paperchallenger) | [`PaperBot`](#type-paperbot) | **Deprecated.** The challenger: a new buy and sell model on trial beside `paperBot`, with its own practice money. No real orders are placed. Null when it has never run. |
| [`fallGuard`](#query-fallguard) | [`GuardPanel`](#type-guardpanel) | The trading rule replayed on one asset since June 2018, against buying it once and keeping it. Both start with the same money and pay the same fee. |
| [`guardStances`](#query-guardstances) | [[`GuardStance`](#type-guardstance)!]! | Where the trading rule stands today on every asset of `symbols`, sorted by symbol: the end of each `fallGuard`, without the history. An asset is missing until the pipeline has computed it, a few minutes after it is added. |
| [`guardAccount`](#query-guardaccount) | [`GuardAccount`](#type-guardaccount) | The live practice account of the trading rule: the owner's holdings as they stood when the rule took them over, or USD 10,000 over six assets while nothing is held. No real orders are placed. Null until the bot has run once. |
| [`guardCurve`](#query-guardcurve) | [[`GuardPoint`](#type-guardpoint)!]! | What `guardAccount` was worth over time, oldest first: every minute of the last 2 days, every hour of the last 90 days and every day before that, up to 10,000 points. |
| [`guardPast`](#query-guardpast) | [`GuardPast`](#type-guardpast) | The account of USD 10,000 over six assets, replayed since June 2018 on the same past the rule was chosen on. These are not trades of the bot. Null until the bot has run once. |
| [`dollarRates`](#query-dollarrates) | [`DollarRates`](#type-dollarrates) | Daily rate of the US dollar in Canadian dollars. A day without trading has no entry, and neither has today until it is over: `guardAccount.usdcad` is the rate of now. Null until the pipeline has stored it, which starts with the first holding. |
| [`holdings`](#query-holdings) | [[`Holding`](#type-holding)!]! | What the owner holds at their own broker, sorted by symbol, and what the trading rule does with it. The rule only simulates: the owner has to place the orders. |

<a id="query-crypto"></a>

### `crypto`

> **Deprecated:** Transfers up to 5,000 candles per call. Use `cryptoMeta` for the header and `candles` for paged history.

An asset's metadata plus its most recent candles (up to 5,000, ascending).

Errors with `asset "<name>": not found` when the asset is not registered.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol, for example `BTCUSDT` or `AAPL`. |

**Returns** [`crypto`](#type-crypto)!

<a id="query-candles"></a>

### `candles`

A page of candles, ascending by `opentime`, for lazy or infinite-scroll loading.

Omit `before` for the most recent `limit` bars. To load older history, pass
the `opentime` of the oldest bar you already have as `before`, and repeat
while `hasMore` is true. Errors with `asset "<name>": not found` when the
asset is not registered; an asset with no stored bars returns an empty page.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol, for example `BTCUSDT` or `AAPL`. |
| `before` | `Float` | Return only bars that opened strictly before this time (epoch milliseconds, UTC). Omit for the latest bars. |
| `limit` | `Int`! | Maximum bars to return. Values above 5,000 are capped at 5,000; zero or negative uses the default of 1,500. |

**Returns** [`CandlePage`](#type-candlepage)!

<a id="query-cryptometa"></a>

### `cryptoMeta`

An asset's header metadata without any candles: timeframe, projection and
trailing price changes. Cheap enough to poll.

Errors with `asset "<name>": not found` when the asset is not registered.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol, for example `BTCUSDT` or `AAPL`. |

**Returns** [`CryptoMeta`](#type-cryptometa)!

<a id="query-user"></a>

### `User`

A user's crypto balances as last synced by the pipeline.

Errors with `user "<nameuser>": not found` for an unknown user.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `nameuser` | `String`! | The user's name as registered with the pipeline. |

**Returns** [`User`](#type-user)!

<a id="query-symbols"></a>

### `symbols`

The assets to show, split by class and sorted alphabetically: the registered ones the
owner holds, or every registered one while no holding is recorded.

**Returns** [`Symbols`](#type-symbols)!

<a id="query-bot"></a>

### `bot`

The trading bot's backtest, paper strategies and validation for one asset.

Returns a `Bot` with `stance: "UNKNOWN"` and empty series when the
pipeline has not computed one yet (the asset is too new, or the first run
has not finished). Errors with `asset "<name>": not found` when the asset is
not registered.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol, for example `BTCUSDT` or `AAPL`. |

**Returns** [`Bot`](#type-bot)!

<a id="query-orderbook"></a>

### `orderBook`

The live order book and recent public trades of a crypto pair, with the
large resting orders ("walls") in it. Rewritten about once a second.

Null when there is no book: equities have none, and a crypto pair has none
until the order book collector has run for it. When the collector stops or
loses the exchange, the last book is returned with `stale: true`; never treat
that one as the current market. Public market data is anonymous: nothing here
identifies who placed an order or traded.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol of a crypto pair, for example `BTCUSDT`. |

**Returns** [`OrderBook`](#type-orderbook)

<a id="query-tradebook"></a>

### `tradeBook`

How many shares of a stock changed hands at each price, today and over the
last 5 trading days. Refreshed every few minutes while the US market is open.

This is not an order book: it shows finished trades, not waiting orders, and
the source does not say who bought or sold. Null for crypto pairs, which have
`orderBook`, and for a stock the trade book collector has not run for.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Ticker of a stock or ETF, for example `AAPL`. |

**Returns** [`TradeBook`](#type-tradebook)

<a id="query-paperbot"></a>

### `paperBot`

> **Deprecated:** Stopped on 25 December 2026 and no longer updated. Use `guardAccount`.

The live paper account of the call-delta strategy: long-term buys, and sells that
protect the money. No real orders are placed. Null until the bot has run once.

**Returns** [`PaperBot`](#type-paperbot)

<a id="query-paperchallenger"></a>

### `paperChallenger`

> **Deprecated:** Stopped on 25 December 2026 and no longer updated. Use `guardAccount`.

The challenger: a new buy and sell model on trial beside `paperBot`, with its own
practice money. No real orders are placed. Null when it has never run.

**Returns** [`PaperBot`](#type-paperbot)

<a id="query-fallguard"></a>

### `fallGuard`

The trading rule replayed on one asset since June 2018, against buying it once and
keeping it. Both start with the same money and pay the same fee.

Null until the pipeline has computed it. Errors with `asset "<name>": not found`
when the asset is not registered.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol, for example `BTCUSDT` or `AAPL`. |

**Returns** [`GuardPanel`](#type-guardpanel)

<a id="query-guardstances"></a>

### `guardStances`

Where the trading rule stands today on every asset of `symbols`, sorted by symbol: the
end of each `fallGuard`, without the history. An asset is missing until the pipeline
has computed it, a few minutes after it is added.

**Returns** [[`GuardStance`](#type-guardstance)!]!

<a id="query-guardaccount"></a>

### `guardAccount`

The live practice account of the trading rule: the owner's holdings as they stood when
the rule took them over, or USD 10,000 over six assets while nothing is held. No real
orders are placed. Null until the bot has run once.

**Returns** [`GuardAccount`](#type-guardaccount)

<a id="query-guardcurve"></a>

### `guardCurve`

What `guardAccount` was worth over time, oldest first: every minute of the last
2 days, every hour of the last 90 days and every day before that, up to 10,000 points.

A holding that is added or removed moves every earlier point by its worth at that time,
so the curve only shows what the prices and the rule did.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `since` | `Float` | Return only points from this time on (epoch milliseconds, UTC). Omit for all of them. |

**Returns** [[`GuardPoint`](#type-guardpoint)!]!

<a id="query-guardpast"></a>

### `guardPast`

The account of USD 10,000 over six assets, replayed since June 2018 on the same past the
rule was chosen on. These are not trades of the bot. Null until the bot has run once.

**Returns** [`GuardPast`](#type-guardpast)

<a id="query-dollarrates"></a>

### `dollarRates`

Daily rate of the US dollar in Canadian dollars. A day without trading has no entry, and
neither has today until it is over: `guardAccount.usdcad` is the rate of now. Null until
the pipeline has stored it, which starts with the first holding.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `since` | `Float` | Return only the days from this time on (epoch milliseconds, UTC) and the last one before it, so the rate at the start is always known. Omit for all of them. |

**Returns** [`DollarRates`](#type-dollarrates)

<a id="query-holdings"></a>

### `holdings`

What the owner holds at their own broker, sorted by symbol, and what the trading rule
does with it. The rule only simulates: the owner has to place the orders.

**Returns** [[`Holding`](#type-holding)!]!

## Mutations

| Mutation | Returns | Description |
|---|---|---|
| [`setHolding`](#mutation-setholding) | [[`Holding`](#type-holding)!]! | Records what the owner holds of one asset, in place of what was recorded before. |
| [`importHoldings`](#mutation-importholdings) | [[`Holding`](#type-holding)!]! | Records the holdings of a broker's report, 1 to 50 assets, each as `setHolding` does. The days they were bought are kept. |
| [`importTrades`](#mutation-importtrades) | [[`Holding`](#type-holding)!]! | Records when the held assets were bought, from a broker's list of trades. |
| [`removeHolding`](#mutation-removeholding) | [[`Holding`](#type-holding)!]! | Forgets a holding, if there is one. |

<a id="mutation-setholding"></a>

### `setHolding`

Records what the owner holds of one asset, in place of what was recorded before.

The rule takes the holding over from now on. When `units` is within 3% of what the rule
holds already, it carries on and only the amount and the price paid are corrected. The
pipeline starts to follow an asset it does not know yet, which takes a few minutes.
Without `boughtOn` a day typed in before is forgotten, a broker's list of trades is not.

With 0 `units` all of it was sold. The holding is removed, unless the rule is out of it
too: then it stays with 0 units until the rule buys it back.
Errors when the symbol cannot be a ticker or a value is out of range.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `holding` | [`HoldingInput`](#type-holdinginput)! | What the owner holds now. |

**Returns** [[`Holding`](#type-holding)!]!

<a id="mutation-importholdings"></a>

### `importHoldings`

Records the holdings of a broker's report, 1 to 50 assets, each as `setHolding` does.
The days they were bought are kept.

Holdings of an earlier report that this one no longer has are removed, unless the rule
is out of them itself: those stay, with no units. Nothing changes when one of the
entries is not valid.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `holdings` | [[`HoldingInput`](#type-holdinginput)!]! | One entry per asset. |
| `asOf` | `Float` | When the report was made, epoch milliseconds. Now if it does not say. |

**Returns** [[`Holding`](#type-holding)!]!

<a id="mutation-importtrades"></a>

### `importTrades`

Records when the held assets were bought, from a broker's list of trades.

The trades of an asset replace those recorded for the same days before, so a list can be
sent twice, and the days of several lists add up. They also replace a day typed in by
hand. An asset without trades keeps what is recorded for these days. Nothing changes when
an asset is not held or a trade is not valid.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `from` | `Float`! | The first day the list covers, epoch milliseconds, UTC. |
| `until` | `Float`! | The last day it covers. |
| `assets` | [[`AssetTradesInput`](#type-assettradesinput)!]! | Every held asset the list speaks for, also those it has no trade of. |

**Returns** [[`Holding`](#type-holding)!]!

<a id="mutation-removeholding"></a>

### `removeHolding`

Forgets a holding, if there is one.

**Arguments**

| Name | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |

**Returns** [[`Holding`](#type-holding)!]!

## Types

[`Ai`](#type-ai) · [`Aroon`](#type-aroon) · [`AssetTradesInput`](#type-assettradesinput) · [`balance`](#type-balance) · [`Bigmome`](#type-bigmome) · [`BookGroup`](#type-bookgroup) · [`BookLevel`](#type-booklevel) · [`Bot`](#type-bot) · [`Bought`](#type-bought) · [`BUY`](#type-buy) · [`CandlePage`](#type-candlepage) · [`crypto`](#type-crypto) · [`CryptoMeta`](#type-cryptometa) · [`Data`](#type-data) · [`DepthBand`](#type-depthband) · [`DollarRates`](#type-dollarrates) · [`Formula`](#type-formula) · [`GainLoss`](#type-gainloss) · [`GuardAccount`](#type-guardaccount) · [`GuardDip`](#type-guarddip) · [`GuardLine`](#type-guardline) · [`GuardLinePast`](#type-guardlinepast) · [`GuardLines`](#type-guardlines) · [`GuardLinesPast`](#type-guardlinespast) · [`GuardNext`](#type-guardnext) · [`GuardOrder`](#type-guardorder) · [`GuardPanel`](#type-guardpanel) · [`GuardPast`](#type-guardpast) · [`GuardPeriod`](#type-guardperiod) · [`GuardPoint`](#type-guardpoint) · [`GuardPosition`](#type-guardposition) · [`GuardStance`](#type-guardstance) · [`GuardTrade`](#type-guardtrade) · [`HCL`](#type-hcl) · [`Holding`](#type-holding) · [`HoldingGains`](#type-holdinggains) · [`HoldingInput`](#type-holdinginput) · [`HoldingLive`](#type-holdinglive) · [`HoldingPoint`](#type-holdingpoint) · [`HoldingTrade`](#type-holdingtrade) · [`HoldingTradeInput`](#type-holdingtradeinput) · [`Macd`](#type-macd) · [`mome`](#type-mome) · [`Money`](#type-money) · [`NamedValue`](#type-namedvalue) · [`OrderBook`](#type-orderbook) · [`Other`](#type-other) · [`PaperBot`](#type-paperbot) · [`PaperEntry`](#type-paperentry) · [`PaperFill`](#type-paperfill) · [`PaperLevel`](#type-paperlevel) · [`PaperOrder`](#type-paperorder) · [`PaperPoint`](#type-paperpoint) · [`PaperSlot`](#type-paperslot) · [`PaperStrategy`](#type-paperstrategy) · [`PaperTrade`](#type-papertrade) · [`Print`](#type-print) · [`Rsi`](#type-rsi) · [`Scorecard`](#type-scorecard) · [`Sell`](#type-sell) · [`Sensitivity`](#type-sensitivity) · [`SignalHitRate`](#type-signalhitrate) · [`SignalIntegrity`](#type-signalintegrity) · [`Smallmome`](#type-smallmome) · [`StressWindow`](#type-stresswindow) · [`SweepResult`](#type-sweepresult) · [`SweepRow`](#type-sweeprow) · [`Symbols`](#type-symbols) · [`TradeBook`](#type-tradebook) · [`TradeBookGroup`](#type-tradebookgroup) · [`TradeBookMinute`](#type-tradebookminute) · [`TradeBookRange`](#type-tradebookrange) · [`TradeBookRow`](#type-tradebookrow) · [`TradeFlow`](#type-tradeflow) · [`User`](#type-user) · [`Validation`](#type-validation) · [`Wall`](#type-wall) · [`WallEvent`](#type-wallevent) · [`Zscore`](#type-zscore)

<a id="type-ai"></a>

### `Ai`

The model's output on one bar. Only `other` is populated; the remaining blocks belong to a retired neural-network ensemble and are always 0.

| Field | Type | Description |
|---|---|---|
| `bigmome` | [`Bigmome`](#type-bigmome)! | **Deprecated:** Retired DNN ensemble output; always 0. |
| `sell` | [`Sell`](#type-sell)! | **Deprecated:** Retired DNN ensemble output; always 0. |
| `smallmome` | [`Smallmome`](#type-smallmome)! | **Deprecated:** Retired DNN ensemble output; always 0. |
| `buy` | [`BUY`](#type-buy)! | **Deprecated:** Retired DNN ensemble output; always 0. |
| `mome` | [`mome`](#type-mome)! | **Deprecated:** Retired DNN ensemble output; always 0. |
| `other` | [`Other`](#type-other)! | The live trading signal. |

<a id="type-aroon"></a>

### `Aroon`

Aroon indicator over 14 bars: how recently the highest and lowest closes occurred.

| Field | Type | Description |
|---|---|---|
| `up` | `Float`! | 100 when the 14-bar high was this bar, falling to 0 as it ages. |
| `down` | `Float`! | 100 when the 14-bar low was this bar, falling to 0 as it ages. |

<a id="type-assettradesinput"></a>

### `AssetTradesInput`

What a broker's list of trades says about one asset.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Symbol of a holding. |
| `trades` | [[`HoldingTradeInput`](#type-holdingtradeinput)!]! | Its trades in the days the list covers, in any order. |

<a id="type-balance"></a>

### `balance`

Holding of one asset.

| Field | Type | Description |
|---|---|---|
| `cryptoName` | `String`! | Exchange symbol, for example `BTCUSDT`. |
| `totale` | `Float`! | Value of the holding as last synced by the pipeline. |

<a id="type-bigmome"></a>

### `Bigmome`

Retired DNN momentum outputs. Every field is always 0.

| Field | Type | Description |
|---|---|---|
| `BUY2` | `Float`! | Always 0. |
| `BUY1` | `Float`! | Always 0. |
| `ambi` | `Float`! | Always 0. |

<a id="type-bookgroup"></a>

### `BookGroup`

The order book at one row width. Rows follow the rules of `OrderBook.bids` and
`OrderBook.asks`: up to 20 per side, within 10% of `mid`.

| Field | Type | Description |
|---|---|---|
| `bucketSize` | `Float`! | Width of one row, in price. |
| `bids` | [[`BookLevel`](#type-booklevel)!]! | Buy orders, highest price first. |
| `asks` | [[`BookLevel`](#type-booklevel)!]! | Sell orders, lowest price first. |

<a id="type-booklevel"></a>

### `BookLevel`

One row of the order book: every order in one price bucket.

| Field | Type | Description |
|---|---|---|
| `price` | `Float`! | The bucket's outer edge: its lowest price for bids, its highest for asks. |
| `size` | `Float`! | Total size of the orders in the bucket, in the base asset. |
| `total` | `Float`! | Size from the best price through this bucket, in the base asset. |

<a id="type-bot"></a>

### `Bot`

The trading bot's full backtest over the asset's history, computed by the
pipeline after each bar closes.

Bar-indexed series (`t` through `hold`) all have the same length and share
an index; `entries` through `swingSells` are indices into them. History before
the bot's paper start replays the current model's signals, so it is
in-sample.

| Field | Type | Description |
|---|---|---|
| `stance` | `String`! | `RISK_ON` when more than 1% is invested on the latest bar, `CASH` otherwise, `UNKNOWN` when no backtest exists yet. |
| `botMult` | `Float`! | Bot equity on the latest bar as a multiple of its value at `startIdx` (`136.9` = ×136.9), net of a 1% fee per side. |
| `bhMult` | `Float`! | Buy & hold over the same span, as a multiple, without costs. |
| `emaGapPct` | `Float`! | Latest close versus the 200-day trend EMA, in percent (`-2.5` = 2.5% below). |
| `startIdx` | `Int`! | Index of the first traded bar. Earlier bars only warm up the 200-day EMA (1,200 bars on 4-hour data). |
| `t` | [`Float`!]! | Bar open times, epoch **seconds**, UTC. |
| `close` | [`Float`!]! | Close of each bar. |
| `ema` | [`Float`!]! | 200-day trend EMA of each bar. |
| `deepBreak` | [`Float`!]! | The deep-break line, 8% below `ema`. Closing below it while armed exits to cash. |
| `inMarket` | [`Float`!]! | Share of bot equity invested on each bar, 0–1. |
| `equity` | [`Float`!]! | Bot equity on each bar, 1.0 at `startIdx`. |
| `hold` | [`Float`!]! | Buy & hold equity on each bar, 1.0 at `startIdx`. |
| `entries` | [`Int`!]! | Bars where the bot entered a trend position. |
| `trims` | [`Int`!]! | Bars where the bot sold a slice at a confirmed peak. |
| `exits` | [`Int`!]! | Bars where the bot exited to cash on a deep break or the catastrophe stop. |
| `swingBuys` | [`Int`!]! | Bars where the bot bought a deep dip below the EMA (a bear-market swing). |
| `swingSells` | [`Int`!]! | Bars where a bear-market swing was sold, at a bounce peak or the 20% knife stop. |
| `cyclePhase` | `String`! | Bitcoin halving-cycle phase on the latest bar: `ACCUMULATION`, `BULL`, `DISTRIBUTION` or `BEAR`. Empty for equities. |
| `cycleDay` | `Int`! | Days since the last Bitcoin halving on the latest bar. 0 for equities. |
| `paperT` | [`Float`!]! | Closed UTC days the paper strategies are sampled on, epoch **seconds**. |
| `strategies` | [[`PaperStrategy`](#type-paperstrategy)!]! | Daily paper strategies replayed over the same span, with paper-ledger costs (0.15% per side crypto, 0.12% equities). |
| `validation` | [`Validation`](#type-validation) | Risk-adjusted, luck-corrected scoring of the bot and the paper strategies. Null until the pipeline has computed it. |

<a id="type-bought"></a>

### `Bought`

When the units the owner holds were bought.

| Field | Type | Description |
|---|---|---|
| `days` | [`Float`!]! | Every day some of them were bought, ascending, epoch milliseconds, UTC. Empty when none is known. |
| `before` | `Float` | A part of them was there before this day, the first of the broker's list of trades. Null when there is no such part. |
| `complete` | `Boolean`! | Whether every unit has a day or was there before `before`. |

<a id="type-buy"></a>

### `BUY`

Retired DNN buy-model outputs. Every field is always 0.

| Field | Type | Description |
|---|---|---|
| `ambb` | `Float`! | Always 0. |
| `ambb5` | `Float`! | Always 0. |
| `ww6` | `Float`! | Always 0. |
| `ww7` | `Float`! | Always 0. |

<a id="type-candlepage"></a>

### `CandlePage`

One page of candles from `candles`.

| Field | Type | Description |
|---|---|---|
| `data` | [[`Data`](#type-data)!]! | Candles ascending by `opentime`. Empty when the asset has no stored bars. |
| `hasMore` | `Boolean`! | True when bars older than the first one in `data` exist. Pass `data[0].hcl.opentime` as `before` to fetch them. |
| `earliest` | `Float`! | `opentime` of the oldest stored bar (epoch milliseconds, UTC), the backfill floor. 0 when the asset has no bars. |

<a id="type-crypto"></a>

### `crypto`

An asset's metadata with its most recent candles. Returned by the deprecated `crypto` query.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol. |
| `time` | `String`! | Timeframe of the candles: `4h` for crypto, `1d` for equities. |
| `projection` | `Float`! | Summed percent return of the stored signal history's BUY→SELL legs. In-sample; not a forecast. See `CryptoMeta.projection`. |
| `gainlose` | [`GainLoss`](#type-gainloss)! | Trailing price changes, in percent. |
| `data` | [[`Data`](#type-data)!]! | The most recent candles (up to 5,000), ascending by `opentime`. |

<a id="type-cryptometa"></a>

### `CryptoMeta`

An asset's header metadata, without candles.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol. |
| `time` | `String`! | Timeframe of the asset's candles: `4h` for crypto, `1d` for equities. |
| `projection` | `Float`! | Summed percent return of every BUY→SELL leg in the stored signal history, each traded on the bar the signal became known (`Other.ACTION`). Not compounded, no costs, and in-sample: the signals are the current model's. Treat it as a description of the history, not a forecast. |
| `gainlose` | [`GainLoss`](#type-gainloss)! | Trailing price changes, in percent. |

<a id="type-data"></a>

### `Data`

One candle: its prices, indicators and signal.

| Field | Type | Description |
|---|---|---|
| `hcl` | [`HCL`](#type-hcl)! | Open, high, low, close and volume. |
| `formula` | [`Formula`](#type-formula)! | Technical indicators computed on this bar and the ones before it. |
| `ai` | [`Ai`](#type-ai)! | The model's trading signal on this bar. |

<a id="type-depthband"></a>

### `DepthBand`

Resting orders within a distance of the mid price.

| Field | Type | Description |
|---|---|---|
| `pct` | `Float`! | Distance from `mid`, in percent (`0.5` = 0.5%). |
| `bid` | `Float`! | Value of the buy orders within that distance below `mid`, in the quote currency. |
| `ask` | `Float`! | Value of the sell orders within that distance above `mid`, in the quote currency. |
| `imbalance` | `Float`! | (`bid` − `ask`) / (`bid` + `ask`): 1 is all buy orders, −1 all sell orders, 0 balanced. |

<a id="type-dollarrates"></a>

### `DollarRates`

Canadian dollars for one US dollar at the end of each day. The lists share one index.

| Field | Type | Description |
|---|---|---|
| `t` | [`Float`!]! | The days, epoch milliseconds, UTC midnight, oldest first. |
| `cad` | [`Float`!]! | The rate at the end of that day: `1.4` is CAD 1.40 for USD 1. |

<a id="type-formula"></a>

### `Formula`

Technical indicators of one bar. Lengths are in bars of the asset's timeframe (4 hours for crypto, 1 day for equities).

| Field | Type | Description |
|---|---|---|
| `rsi` | [`Rsi`](#type-rsi)! | Relative strength index and its stochastic oscillator. |
| `aroon` | [`Aroon`](#type-aroon)! | Aroon trend indicator. |
| `macd` | [`Macd`](#type-macd)! | Moving-average convergence/divergence. |
| `z` | [`Zscore`](#type-zscore)! | Rolling z-score of the close and its ±2σ price bands. |
| `ema` | `Float`! | The 200-day trend EMA of the close: a 1,200-bar EMA on 4-hour crypto, 200 bars on daily equities. The bot's regime line. |

<a id="type-gainloss"></a>

### `GainLoss`

Price change from the previous bar's close of each timeframe to the latest price, in percent (`-3.7` means −3.7%). 0 when the provider had no data.

| Field | Type | Description |
|---|---|---|
| `M` | `Float`! | Change versus the previous monthly close. |
| `W` | `Float`! | Change versus the previous weekly close. |
| `D` | `Float`! | Change versus the previous daily close. |

<a id="type-guardaccount"></a>

### `GuardAccount`

The practice account of the trading rule. Money is in USD.

| Field | Type | Description |
|---|---|---|
| `own` | `Boolean`! | True for the owner's holdings, false for the USD 10,000 account. |
| `startedAt` | `Float`! | When the bot started, epoch milliseconds, UTC. |
| `updatedAt` | `Float`! | When the bot last updated the account, epoch milliseconds, UTC. |
| `stale` | `Boolean`! | True when the bot has not updated for 2 minutes. |
| `fee` | `Float`! | Share of the traded value paid on every buy and every sell: `0.02` is 2%. |
| `start` | `Float`! | Money the account started with. For holdings, what they were worth when they were taken over. |
| `equity` | `Float`! | What the account is worth now. |
| `hold` | `Float`! | What it would be worth had the holdings simply been kept, or for the USD 10,000 account the same assets been bought in equal parts at the start with the same fee. |
| `cash` | `Float`! | Money that is not invested. It earns interest. |
| `fees` | `Float`! | Fees paid so far. |
| `drop` | `Float`! | The account's biggest fall from a high: `-0.3` is 30% down. |
| `holdDrop` | `Float`! | The biggest fall from a high of buying and keeping. |
| `positions` | [[`GuardPosition`](#type-guardposition)!]! | One entry per asset. |
| `orders` | [[`GuardOrder`](#type-guardorder)!]! | What the rule will trade at the next market open. |
| `trades` | [[`GuardTrade`](#type-guardtrade)!]! | What the bot bought and sold, oldest first. |
| `lines` | [`GuardLines`](#type-guardlines)! | The averages that decide. |
| `next` | [`GuardNext`](#type-guardnext)! | When the rule decides next. |
| `badYears` | [[`GuardPeriod`](#type-guardperiod)!]! | The bad years of Bitcoin's four-year cycle, oldest first. The last one is an estimate. |
| `inBadYear` | `Boolean`! | True while a bad year keeps the coins out. |
| `usdcad` | `Float` | Canadian dollars for one US dollar. Null while the rate is unknown. |

<a id="type-guarddip"></a>

### `GuardDip`

A purchase of the account's cash part, after a strong zbuy.

| Field | Type | Description |
|---|---|---|
| `value` | `Float`! | What it is worth now. |
| `paid` | `Float`! | Money put in, the fee included. |
| `price` | `Float`! | Price paid per unit. |
| `since` | `Float`! | When it was bought, epoch milliseconds, UTC. |
| `until` | `Float`! | When it is sold at the latest, epoch milliseconds, UTC. Another strong zbuy moves it. |

<a id="type-guardline"></a>

### `GuardLine`

An average with a band around it. A close under the band means out, a close over it back in.

| Field | Type | Description |
|---|---|---|
| `price` | `Float`! | Latest price. |
| `close` | `Float`! | The last daily close, which is what counts. |
| `closedOn` | `Float`! | Day of `close`, epoch milliseconds, UTC. |
| `level` | `Float`! | The average. |
| `sellAt` | `Float`! | A close under this means out. |
| `buyAt` | `Float`! | A close over this means back in. |
| `out` | `Boolean`! | True while out. |
| `since` | `Float`! | Day of the close that decided it, epoch milliseconds, UTC. |

<a id="type-guardlinepast"></a>

### `GuardLinePast`

A price and its average, day by day. The lists share one index.

| Field | Type | Description |
|---|---|---|
| `t` | [`Float`!]! | The days, epoch milliseconds, UTC. |
| `close` | [`Float`!]! | The daily close. |
| `level` | [`Float`!]! | The average. |

<a id="type-guardlines"></a>

### `GuardLines`

The two averages that decide.

| Field | Type | Description |
|---|---|---|
| `bitcoin` | [`GuardLine`](#type-guardline)! | Bitcoin's 20-week average, for the coins. |
| `nasdaq` | [`GuardLine`](#type-guardline)! | The Nasdaq 100's 200-day average, for the stocks. |

<a id="type-guardlinespast"></a>

### `GuardLinesPast`

The two averages that decide, day by day.

| Field | Type | Description |
|---|---|---|
| `bitcoin` | [`GuardLinePast`](#type-guardlinepast)! | Bitcoin and its 20-week average. |
| `nasdaq` | [`GuardLinePast`](#type-guardlinepast)! | The Nasdaq 100 and its 200-day average. |

<a id="type-guardnext"></a>

### `GuardNext`

When the rule decides next. Times are epoch milliseconds, UTC.

| Field | Type | Description |
|---|---|---|
| `coins` | `Float`! | The next decision on the coins, once Bitcoin's day has closed. |
| `stocks` | `Float`! | The next open of the US market, when stocks are traded. |
| `month` | `Float`! | The first open of the next month, when the parts and the calendar are checked. |
| `usOpen` | `Boolean`! | True while the US market is open. |
| `usCloses` | `Float`! | When the latest session closes or closed. |
| `coinsDecided` | `Float`! | The last day the coins were decided for. |
| `stocksDecided` | `Float`! | The last US session the stocks were decided for. |

<a id="type-guardorder"></a>

### `GuardOrder`

A trade that waits for the market to open.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `side` | `String`! | `buy` or `sell`. |
| `value` | `Float`! | Money to trade at today's price, in USD. |
| `reason` | `String`! | Why, as in `GuardTrade.reason`. |
| `at` | `Float`! | When it is traded, epoch milliseconds, UTC. |

<a id="type-guardpanel"></a>

### `GuardPanel`

The trading rule ("Fall Guard") on one asset: stay invested and step aside from the big
falls. `t`, `equity`, `hold` and `part` share one index, one entry per day.

| Field | Type | Description |
|---|---|---|
| `updatedAt` | `Float`! | When the pipeline computed it, epoch milliseconds, UTC. |
| `start` | `Float`! | Money both start with, in USD. |
| `fee` | `Float`! | Share of the traded value paid on every buy and every sell: `0.02` is 2%. |
| `t` | [`Float`!]! | The days, epoch milliseconds, UTC. The last one is still running. |
| `equity` | [`Float`!]! | What the rule is worth at the end of each day, in USD. |
| `hold` | [`Float`!]! | What buying once and keeping is worth, in USD. |
| `holdUnits` | `Float` | Units that buying once bought: `hold` divided by it is the asset's closing price. Null until the pipeline has computed it again. |
| `part` | [`Float`!]! | Share of the money that is invested: `1`, `0.5` or `0`. |
| `drop` | `Float`! | The rule's biggest fall from a high: `-0.3` is 30% down. |
| `holdDrop` | `Float`! | The biggest fall from a high of buying once and keeping. |
| `trades` | [[`GuardTrade`](#type-guardtrade)!]! | What the rule bought and sold, oldest first. |
| `since` | `Float` | Time of the last trade, epoch milliseconds, UTC. Null when there was none. |
| `reason` | `String`! | Why the last trade was made, as in `GuardTrade.reason`. |
| `keepUntil` | `Float` | The rule does not sell before this time (epoch milliseconds, UTC), after a strong zbuy. Null when it may. |
| `inBadYear` | `Boolean`! | True for a coin in the bad year of Bitcoin's four-year cycle. |

<a id="type-guardpast"></a>

### `GuardPast`

The practice account replayed over history, in USD. `t`, `equity` and `hold` share one index.

| Field | Type | Description |
|---|---|---|
| `t` | [`Float`!]! | The days, epoch milliseconds, UTC. |
| `equity` | [`Float`!]! | What the account would have been worth. |
| `hold` | [`Float`!]! | What buying and keeping would have been worth. |
| `drop` | `Float`! | The account's biggest fall from a high: `-0.3` is 30% down. |
| `holdDrop` | `Float`! | The biggest fall from a high of buying and keeping. |
| `trades` | [[`GuardTrade`](#type-guardtrade)!]! | What would have been bought and sold, oldest first. |
| `lines` | [`GuardLinesPast`](#type-guardlinespast)! | The averages that decide, day by day over the last year. |

<a id="type-guardperiod"></a>

### `GuardPeriod`

A stretch of time, epoch milliseconds, UTC.

| Field | Type | Description |
|---|---|---|
| `from` | `Float`! | The first moment. |
| `until` | `Float`! | The first moment after it. |

<a id="type-guardpoint"></a>

### `GuardPoint`

The practice account at one moment, in USD.

| Field | Type | Description |
|---|---|---|
| `t` | `Float`! | The minute, epoch milliseconds, UTC. |
| `equity` | `Float`! | What the account was worth. |
| `hold` | `Float`! | What buying and keeping was worth. |

<a id="type-guardposition"></a>

### `GuardPosition`

What the practice account holds of one asset.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `units` | `Float`! | Units held, `dip` included. 0 while out. |
| `price` | `Float`! | Latest price. |
| `priceAt` | `Float`! | Time of `price`, epoch milliseconds, UTC. |
| `value` | `Float`! | What the units are worth now. |
| `paid` | `Float`! | Money put into the units held, fees included. |
| `gain` | `Float` | Gain on the units held: `0.1` is 10%. Null while out. |
| `share` | `Float`! | Share of the whole account. |
| `part` | `Float`! | Share of the asset's own money that is invested, without `dip`: `1`, `0.5` or `0`. |
| `waiting` | `Float`! | The asset's own money that waits to be invested. |
| `since` | `Float` | Time of the last trade, epoch milliseconds, UTC. Null before the first one. |
| `reason` | `String`! | Why the last trade was made, as in `GuardTrade.reason`. |
| `keepUntil` | `Float` | The rule does not sell before this time (epoch milliseconds, UTC), after a strong zbuy. Null when it may. |
| `dip` | [`GuardDip`](#type-guarddip) | What the account's cash part bought of this coin. Null when nothing. |
| `joined` | `Boolean`! | False for a holding that is only kept, because the rule itself was out of the asset when it was taken over. The rule does not trade it before it holds the asset in full again. |

<a id="type-guardstance"></a>

### `GuardStance`

Where the trading rule stands on one asset, and how it did against buying once and keeping.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `part` | `Float`! | Share of the money that is invested today: `1`, `0.5` or `0`. |
| `since` | `Float` | Time of the last trade, epoch milliseconds, UTC. Null when there was none. |
| `reason` | `String`! | Why the last trade was made, as in `GuardTrade.reason`. |
| `keepUntil` | `Float` | The rule does not sell before this time (epoch milliseconds, UTC), after a strong zbuy. Null when it may. |
| `inBadYear` | `Boolean`! | True for a coin in the bad year of Bitcoin's four-year cycle. |
| `from` | `Float`! | First day of the history, epoch milliseconds, UTC. |
| `start` | `Float`! | Money both started with on that day, in USD. |
| `equity` | `Float`! | What the rule made of it, in USD. |
| `hold` | `Float`! | What buying once and keeping made of it, in USD. |
| `drop` | `Float`! | The rule's biggest fall from a high: `-0.3` is 30% down. |
| `holdDrop` | `Float`! | The biggest fall from a high of buying once and keeping. |

<a id="type-guardtrade"></a>

### `GuardTrade`

A trade of the rule.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `side` | `String`! | `buy` or `sell`. |
| `t` | `Float`! | When it was made, epoch milliseconds, UTC. |
| `price` | `Float`! | Price per unit, in USD. |
| `value` | `Float`! | Money traded, the fee included, in USD. |
| `fee` | `Float`! | Fee paid, in USD. |
| `reason` | `String`! | Why: `start` (the first purchase), `line` (the average was crossed), `zbuy` (a zbuy of 80% or more), `calendar` (the bad year began or ended), `level` (the parts were made equal again), `dip` and `dip end` (the cash part bought after a zbuy, and sold again). |
| `gain` | `Float` | Gain on what was sold: `0.1` is 10%. Null for a purchase. |

<a id="type-hcl"></a>

### `HCL`

Open, high, low, close and volume of one bar. The latest bar may still be forming; its prices update until it closes.

| Field | Type | Description |
|---|---|---|
| `opentime` | `Float`! | When the bar opened, epoch milliseconds, UTC. |
| `Open` | `Float`! | First traded price. |
| `High` | `Float`! | Highest traded price. |
| `Low` | `Float`! | Lowest traded price. |
| `Close` | `Float`! | Last traded price, or the latest price while the bar is forming. |
| `Volume` | `Float`! | Traded volume in the base asset (BTC for `BTCUSDT`, shares for equities). |

<a id="type-holding"></a>

### `Holding`

What the owner holds of one asset at their own broker.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `units` | `Float`! | Units the owner holds, as last recorded. `0` once they sold with the rule. `live.held` is what the rule holds. |
| `price` | `Float`! | Average price paid per unit, in `currency`. |
| `currency` | `String`! | `USD` or `CAD`. |
| `boughtOn` | `Float` | The day typed in by hand, epoch milliseconds, UTC. `live.bought` has what a broker's list says too. |
| `trades` | [[`HoldingTrade`](#type-holdingtrade)!]! | What was bought and sold, in any order: from a broker's list, or all of it on the day typed in. Empty when nothing is known. |
| `source` | `String`! | `hand` when it was typed in, `wealthsimple` when it came from a report. |
| `addedAt` | `Float`! | When the rule took it over, epoch milliseconds, UTC. |
| `live` | [`HoldingLive`](#type-holdinglive) | What the rule does with it. Null until the bot has seen it: seconds, or minutes for an asset the pipeline has to load first. |

<a id="type-holdinggains"></a>

### `HoldingGains`

What the gains of the units the owner holds are counted from. The gain is what they are worth
now, `units` times `live.price`, less this. Units sold and dividends are not in it.

| Field | Type | Description |
|---|---|---|
| `day` | [`Money`](#type-money) | Today: what they were worth when the day began in New York, or for those bought today the money paid. A stock's day begins at the last close, and without a session it gains nothing. In CAD at today's rate. Null while that price is missing. |
| `year` | [`Money`](#type-money) | This year: what they were worth when it began, or for those bought since the money paid. Null when it is not known which were there. |
| `all` | [`Money`](#type-money)! | All time: the money paid. |

<a id="type-holdinginput"></a>

### `HoldingInput`

What the owner holds of one asset.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or US ticker, for example `BTCUSDT` or `AAPL`: up to 12 capital letters and digits. |
| `units` | `Float`! | Coins or shares held now. Above 0, or 0 for a holding that was sold, which a report simply leaves out. |
| `price` | `Float`! | Average price paid per unit, in `currency`. Above 0. |
| `currency` | `String`! | `USD` or `CAD`. |
| `paidCad` | `Float` | What all of it cost in Canadian dollars at the time, if the broker says so. Else the dollar's rate on the days it was bought counts. |
| `boughtOn` | `Float` | The day all of it was bought, epoch milliseconds, UTC. In place of every trade recorded before. |

<a id="type-holdinglive"></a>

### `HoldingLive`

A holding in the hands of the rule, simulated beside the owner's real account. Money is
in USD and starts as the holding itself: `value` and `hold` are equal until the first trade.

| Field | Type | Description |
|---|---|---|
| `updatedAt` | `Float`! | When the bot last updated it, epoch milliseconds, UTC. |
| `startedAt` | `Float`! | When the bot took it over, epoch milliseconds, UTC. |
| `startPrice` | `Float`! | Price at that moment. |
| `held` | `Float`! | Units the rule holds now. |
| `paid` | `Float`! | Average price the owner paid per unit, in USD at today's rate. |
| `price` | `Float`! | Latest price. |
| `priceAt` | `Float`! | Time of `price`, epoch milliseconds, UTC. |
| `value` | `Float`! | What the holding is worth in the rule's hands: units held and the money of those sold. |
| `hold` | `Float`! | What the units the rule took over are worth when simply kept. |
| `part` | `Float`! | Share of the holding's money that is invested: `1`, `0.5` or `0`. |
| `joined` | `Boolean`! | False while the holding is only kept, because the rule itself was out of the asset when it was taken over. Once the rule holds the asset in full, every one of its trades counts. |
| `keepUntil` | `Float` | The rule does not sell before this time (epoch milliseconds, UTC), after a strong zbuy. Null when it may. |
| `since` | `Float`! | Time of the last trade, or when it was taken over, epoch milliseconds, UTC. |
| `reason` | `String`! | Why the last trade was made, as in `GuardTrade.reason`. `own` before the first one. |
| `rulePart` | `Float`! | What the rule itself holds of this asset today, whatever the owner has: `1`, `0.5` or `0`. |
| `ruleSince` | `Float` | Since when, epoch milliseconds, UTC. Null when it never traded the asset. |
| `orders` | [[`GuardOrder`](#type-guardorder)!]! | What the rule will trade at the next market open. |
| `trades` | [[`GuardTrade`](#type-guardtrade)!]! | What the rule traded since it took the holding over, oldest first. |
| `curve` | [[`HoldingPoint`](#type-holdingpoint)!]! | The value every hour, oldest first, up to 90 days. |
| `bought` | [`Bought`](#type-bought) | When the units the owner holds were bought. Null while there are none. |
| `gains` | [`HoldingGains`](#type-holdinggains) | What their gains are counted from. Null while there are none. |

<a id="type-holdingpoint"></a>

### `HoldingPoint`

A holding at one moment, in USD.

| Field | Type | Description |
|---|---|---|
| `t` | `Float`! | Epoch milliseconds, UTC. |
| `value` | `Float`! | What it was worth in the rule's hands. |
| `hold` | `Float`! | What it was worth when simply kept. |

<a id="type-holdingtrade"></a>

### `HoldingTrade`

A purchase or a sale at the owner's broker, as it was recorded: in the shares of that day, so before any later split.

| Field | Type | Description |
|---|---|---|
| `day` | `Float`! | The day, epoch milliseconds, UTC. |
| `units` | `Float`! | Units bought, or below 0 for units sold. |
| `money` | `Float`! | The money it cost or brought in, with the fee, in `currency`. |
| `currency` | `String`! | `USD` or `CAD`. |
| `given` | `Boolean`! | Whether the units were a staking reward and `money` only their worth. |

<a id="type-holdingtradeinput"></a>

### `HoldingTradeInput`

A purchase or a sale at the owner's broker.

| Field | Type | Description |
|---|---|---|
| `day` | `Float`! | The day, epoch milliseconds, UTC. |
| `units` | `Float`! | Units bought, or below 0 for units sold. |
| `money` | `Float`! | The money it cost or brought in, with the fee, in `currency`. Never below 0. |
| `currency` | `String`! | `USD` or `CAD`. |
| `given` | `Boolean`! | Whether the units were a staking reward and `money` only their worth. |

<a id="type-macd"></a>

### `Macd`

MACD with the standard 12/26/9 lengths.

| Field | Type | Description |
|---|---|---|
| `line` | `Float`! | MACD line: 12-bar EMA minus 26-bar EMA of the close, in price units. |
| `histogram` | `Float`! | The 9-bar EMA of `line`, which is the MACD **signal line**, not the histogram. The histogram is `line - histogram`. The name is kept for compatibility. |

<a id="type-mome"></a>

### `mome`

Retired DNN momentum outputs. Every field is always 0.

| Field | Type | Description |
|---|---|---|
| `amb14` | `Float`! | Always 0. |
| `amb15` | `Float`! | Always 0. |
| `amb13` | `Float`! | Always 0. |
| `amb55` | `Float`! | Always 0. |
| `amb14p` | `Float`! | Always 0. |
| `amb15p` | `Float`! | Always 0. |
| `amb13p` | `Float`! | Always 0. |
| `amb55p` | `Float`! | Always 0. |

<a id="type-money"></a>

### `Money`

An amount in both currencies.

| Field | Type | Description |
|---|---|---|
| `usd` | `Float`! | US dollars. |
| `cad` | `Float`! | Canadian dollars. |

<a id="type-namedvalue"></a>

### `NamedValue`

A named number.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | `Scorecard.name` of the strategy. |
| `value` | `Float`! | Return over the window, as a fraction. |

<a id="type-orderbook"></a>

### `OrderBook`

The order book of one crypto pair at one moment, and the trades leading up to
it. Prices are in the quote currency, sizes in the base asset (BTC for
`BTCUSDT`), notionals in the quote currency.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | Exchange symbol. |
| `source` | `String`! | Exchange the book comes from, for example `coinbase`. It is that venue's book only, not the whole market's. |
| `product` | `String`! | The exchange's own name of the pair, for example `BTC-USD`. |
| `status` | `String`! | `live`, `reconnecting` (the exchange feed was lost) or `stopped` (the collector was shut down). |
| `stale` | `Boolean`! | True when this is not the current market: `status` is not `live`, or `ageMs` is over 5,000. |
| `ageMs` | `Float`! | Milliseconds since the collector last heard from the exchange, measured when this was read. |
| `receivedAt` | `Float`! | When the collector last heard from the exchange, by the collector's clock, epoch milliseconds, UTC. |
| `t` | `Float`! | Time of the book by the exchange's clock, epoch milliseconds, UTC. Compare it with the other times in this type. |
| `bestBid` | `Float`! | Highest price someone is bidding. |
| `bestAsk` | `Float`! | Lowest price someone is asking. |
| `mid` | `Float`! | Halfway between `bestBid` and `bestAsk`. |
| `spread` | `Float`! | `bestAsk` minus `bestBid`, in price. |
| `spreadBps` | `Float`! | The spread in basis points of `mid` (1 = 0.01%). |
| `bucketSize` | `Float`! | Width of one row of `bids` and `asks`, in price: about 0.02% of the price, rounded up to 1, 2 or 5 × a power of ten. |
| `bids` | [[`BookLevel`](#type-booklevel)!]! | Up to 20 price buckets with buy orders, highest first. A bucket holds the orders from its `price` up to one `bucketSize` above. |
| `asks` | [[`BookLevel`](#type-booklevel)!]! | Up to 20 price buckets with sell orders, lowest first. A bucket holds the orders from its `price` down to one `bucketSize` below. |
| `groups` | [[`BookGroup`](#type-bookgroup)!]! | The same book in wider and narrower rows, finest first: about 0.002%, 0.02%, 0.1% and 0.4% of the price per row (1, 10, 50 and 200 for BTC near 47,000). |
| `depth` | [[`DepthBand`](#type-depthband)!]! | Depth and imbalance within 0.1%, 0.5%, 1% and 2% of `mid`, in that order. |
| `walls` | [[`Wall`](#type-wall)!]! | Walls standing now, bids first, nearest to `mid` first: up to the 8 largest per side. |
| `wallEvents` | [[`WallEvent`](#type-wallevent)!]! | The last 20 walls that were consumed or pulled, newest first. Walls that were moved to another price, or cancelled away from the market, are left out: market makers do both all day. |
| `trades` | [[`Print`](#type-print)!]! | The last 50 prints, newest first. |
| `largeTrades` | [[`Print`](#type-print)!]! | The last 20 prints flagged `large`, newest first. They can be much older than `trades`. |
| `flow` | [`TradeFlow`](#type-tradeflow)! | Aggressive buying against selling over the last minute. |

<a id="type-other"></a>

### `Other`

The trading signal on one bar, in two views:

* `BUYSELL*` marks **where** a bottom or top was. A top is dated back to its
  peak, which is only known bars later, so these fields look ahead. Use them
  to draw markers, never to trade or score.
* `ACTION*` marks the bar the signal became **known** and tradeable. This is
  what the bot, the paper strategies and the signal log use.

| Field | Type | Description |
|---|---|---|
| `amo` | `Float`! | **Deprecated:** Retired DNN output; always 0. |
| `amo1` | `Float`! | **Deprecated:** Retired DNN output; always 0. |
| `BUYSELL` | `Float`! | Signal at the bar where it happened: `0` HOLD, `1` BUY (confirmed deep-value bottom, "zbuy"), `2` SELL (cycle top, "peak", dated back to the peak), `3` ACCUMULATE (actionable dip below BUY conviction), `4` WATCH (low-conviction dip, chart only, never traded). |
| `BUYSELLevel` | `String`! | Label of `BUYSELL`: `""`, `zbuy`, `peak`, `accumulate` or `watch`. |
| `BUYSELLconf` | `Float`! | Model confidence of `BUYSELL`, 0–1: the zbuy model's recovery probability for buys, the peak model's topping probability for sells. A probability, not a measured hit rate (see `SignalHitRate`). |
| `ACTION` | `Float`! | Signal on the bar it became known: `0` HOLD, `1` BUY, `2` SELL, `3` ACCUMULATE (`4` WATCH never appears here). A BUY acts on its own bar; a SELL acts on the bar whose drawdown confirmed the top, after the peak itself. |
| `ACTIONconf` | `Float`! | Model confidence of `ACTION`, 0–1. |
| `ACTIONref` | `Float`! | `opentime` (epoch milliseconds) of the bar the action refers to: the bar itself for a BUY or ACCUMULATE, the peak bar for a SELL. 0 for HOLD. |

<a id="type-paperbot"></a>

### `PaperBot`

A paper account of equal slots, one per asset. Each asset is decided once a day at
its close and filled at the next open. Money is in USD.

| Field | Type | Description |
|---|---|---|
| `startedAt` | `Float`! | When the bot started, epoch milliseconds, UTC. |
| `updatedAt` | `Float`! | When the bot last updated the account, epoch milliseconds, UTC. |
| `stale` | `Boolean`! | True when the bot has not updated for 5 minutes. |
| `fee` | `Float`! | Share of the traded value paid on every buy and every sell: `0.02` is 2%. |
| `start` | `Float`! | Money the account started with. |
| `equity` | `Float`! | What the account is worth now. |
| `hold` | `Float`! | What it would be worth had every asset been bought at the start, with the same fee, and kept. |
| `rivalStart` | `Float` | What `paperBot` was worth when the challenger started, at the prices the challenger started from. `paperBot.equity / rivalStart - 1` compares with `equity / start - 1` here. Null for `paperBot` itself. |
| `slots` | [[`PaperSlot`](#type-paperslot)!]! | One entry per asset. |
| `trades` | [[`PaperTrade`](#type-papertrade)!]! | The bot's own trades, newest first (up to 500). They are never changed afterwards. |
| `curve` | [[`PaperPoint`](#type-paperpoint)!]! | The account at the end of each UTC day, oldest first (up to 500). |

<a id="type-paperentry"></a>

### `PaperEntry`

An open position.

| Field | Type | Description |
|---|---|---|
| `t` | `Float`! | When it was bought, epoch milliseconds, UTC. |
| `price` | `Float`! | Price paid per unit. |
| `paid` | `Float`! | Money put in, the fee included. |

<a id="type-paperfill"></a>

### `PaperFill`

A trade in a replay of history.

| Field | Type | Description |
|---|---|---|
| `t` | `Float`! | When it would have been filled, epoch milliseconds, UTC. |
| `side` | `String`! | `buy` or `sell`. |
| `price` | `Float`! | Opening price it would have been filled at. |
| `reason` | `String`! | Why, as in `PaperTrade.reason`. |

<a id="type-paperlevel"></a>

### `PaperLevel`

The strength of one trend, as the delta of a call option on the price struck at its
moving average, and the levels at which the rule acts.

| Field | Type | Description |
|---|---|---|
| `source` | `String`! | `own` for the asset's price, `market` for BTC (coins) or SPY (stocks). |
| `delta` | `Float`! | Now: near 0 is a strong downtrend, near 1 a strong uptrend. |
| `buyDelta` | `Float`! | The rule buys once `delta` is this high. Above 1 it never is: a trend that calm does not pay for the fees. |
| `sellDelta` | `Float`! | The rule sells once `delta` is this low. Below what is usual for a dip bought by zbuy, until its trend has recovered. Below 0 it never is. |
| `volatility` | `Float`! | Yearly volatility, `0.4` = 40%. |
| `buyAt` | `Float` | Price that would give a buy at today's average and volatility. Null when no price would. |
| `sellAt` | `Float` | Price that would give a sell. Null when no price would. |

<a id="type-paperorder"></a>

### `PaperOrder`

A decision that is filled at the next open.

| Field | Type | Description |
|---|---|---|
| `side` | `String`! | `buy` or `sell`. |
| `decidedOn` | `Float`! | Open time of the day whose close decided it, epoch milliseconds, UTC. |
| `reason` | `String`! | Why, as in `PaperTrade.reason`. |

<a id="type-paperpoint"></a>

### `PaperPoint`

The account at the end of one UTC day.

| Field | Type | Description |
|---|---|---|
| `day` | `Float`! | Start of the day, epoch milliseconds, UTC. |
| `equity` | `Float`! | Value of the account. |
| `hold` | `Float`! | Value had everything been bought at the start and kept. |
| `start` | `Float`! | Money put in by then. |

<a id="type-paperslot"></a>

### `PaperSlot`

One asset's share of the paper account.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `price` | `Float`! | Latest price. |
| `priceAt` | `Float`! | Open time of the bar `price` comes from, epoch milliseconds, UTC. |
| `value` | `Float`! | What the slot is worth now, cash or shares. |
| `hold` | `Float`! | What the slot would be worth had the asset been bought at the start and kept. |
| `shares` | `Float`! | Units held. 0 while in cash. |
| `entry` | [`PaperEntry`](#type-paperentry) | The open position. Null while in cash. |
| `order` | [`PaperOrder`](#type-paperorder) | A decision waiting for the next open. Null when there is none. |
| `levels` | [[`PaperLevel`](#type-paperlevel)!]! | What decides this asset: its own trend, the market's, or both. |
| `replay` | [[`PaperFill`](#type-paperfill)!]! | What the rule would have traded over all of history, oldest first. A replay, not trades of the bot. |

<a id="type-paperstrategy"></a>

### `PaperStrategy`

One daily paper strategy. `equity` and `position` align with `Bot.paperT`.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | Rule name: `buy_hold`, `ema200`, `candidate`, `trend_blend`, `regime` or `blend_trim`. |
| `mult` | `Float`! | Final equity as a multiple of the start. |
| `reason` | `String`! | Why the rule holds its latest position, for example `above_ema`, `stop_armed` or `bear`. |
| `equity` | [`Float`!]! | Equity on each day, 1.0 minus the entry cost on the first day. |
| `position` | [`Float`!]! | Share invested on each day, 0–1. Decided at the daily close and held the next day. |

<a id="type-papertrade"></a>

### `PaperTrade`

A trade the paper bot made.

| Field | Type | Description |
|---|---|---|
| `symbol` | `String`! | Exchange symbol or ticker. |
| `side` | `String`! | `buy` or `sell`. |
| `t` | `Float`! | Open time of the bar it was filled at, epoch milliseconds, UTC. |
| `price` | `Float`! | Fill price. |
| `value` | `Float`! | Value traded, before the fee. |
| `fee` | `Float`! | Fee paid. |
| `reason` | `String`! | `trend` (the trend became strong enough), `zbuy` (the AI found a dip), `own protect` or `market protect` (that trend broke), `stop` (a dip kept falling), `zsell` (the challenger's model gave a sell signal), `start` (the rule was already invested when the bot started) or `catch up` (revised prices changed the decision). |
| `gain` | `Float` | Result of the whole position after both fees, `0.25` = +25%. Null for a buy. |

<a id="type-print"></a>

### `Print`

One public trade print. The fills one incoming order made at the same instant
are added up, because the exchange publishes each of them as a separate trade.

| Field | Type | Description |
|---|---|---|
| `id` | `Float`! | The exchange's id of its first fill. Increases with time; unique within a pair. |
| `t` | `Float`! | When it traded, epoch milliseconds, UTC, by the exchange's clock. |
| `side` | `String`! | Side of the incoming order: `buy` took sell orders, `sell` took buy orders. |
| `price` | `Float`! | Average price of its fills. |
| `size` | `Float`! | Size traded, in the base asset. |
| `notional` | `Float`! | Value traded, in the quote currency. |
| `fills` | `Int`! | How many resting orders it filled against. |
| `large` | `Boolean`! | True for a large trade: at least $10,000 by default, and in the top 1% of the prints before it. |

<a id="type-rsi"></a>

### `Rsi`

Relative strength index (RSI) and stochastic RSI.

| Field | Type | Description |
|---|---|---|
| `value` | `Float`! | 14-bar RSI from exponentially weighted gains and losses, 0–100. |
| `k` | `Float`! | Stochastic RSI %K: where the RSI sits in its 14-bar range, smoothed over 3 bars, 0–100. |
| `d` | `Float`! | Stochastic RSI %D: %K smoothed over a further 3 bars, 0–100. |

<a id="type-scorecard"></a>

### `Scorecard`

Risk-adjusted performance of one strategy. Ratios are fractions (`0.55` = 55%).

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | `buy_hold`, `bot`, or a `PaperStrategy.name`. |
| `mult` | `Float`! | Final equity as a multiple of the start. |
| `cagr` | `Float`! | Compound annual growth rate. |
| `sharpe` | `Float`! | Annualised mean daily return divided by its standard deviation (risk-free rate 0). |
| `sortino` | `Float`! | Like `sharpe`, but only returns below zero count as risk. |
| `maxDd` | `Float`! | Worst peak-to-trough loss, ≤ 0 (`-0.78` = −78%). |
| `calmar` | `Float`! | `cagr` divided by the magnitude of `maxDd`. |
| `underwaterPct` | `Float`! | Share of days spent below a previous equity high. |
| `longestUnderwaterDays` | `Int`! | Longest run of return periods below a previous equity high (calendar days for crypto, trading days for equities). |
| `upCapture` | `Float`! | Mean return on buy & hold's up days as a share of buy & hold's. 1 for buy & hold itself. |
| `downCapture` | `Float`! | Mean return on buy & hold's down days as a share of buy & hold's. Below `upCapture` is what timing should achieve. |
| `deflatedSharpe` | `Float`! | Deflated Sharpe ratio (Bailey & López de Prado): probability the true Sharpe is above zero, given `nTrials` tries and the returns' skew and kurtosis. |
| `beatsHoldP` | `Float`! | One-sided p-value that this Sharpe beats buy & hold's (Jobson–Korkie test with Memmel's correction; assumes normal, independent returns). 1 for buy & hold itself. |
| `beatsHoldPAdj` | `Float`! | `beatsHoldP` corrected for `nTrials` tries (Šidák). Below 0.05 means the edge survives the search that produced it. |
| `exposure` | `Float`! | Average share of capital invested. |
| `costPerSide` | `Float`! | Cost charged per buy or sell, as a fraction of the amount traded (`0.01` = 1%). 0 for buy & hold. |

<a id="type-sell"></a>

### `Sell`

Retired DNN topping-model outputs. Every field is always 0.

| Field | Type | Description |
|---|---|---|
| `amb0` | `Float`! | Always 0. |
| `amb1` | `Float`! | Always 0. |
| `amb2` | `Float`! | Always 0. |
| `amb3` | `Float`! | Always 0. |
| `amb99` | `Float`! | Always 0. |

<a id="type-sensitivity"></a>

### `Sensitivity`

The bot re-run with each hand-tuned threshold moved −25% and +25%, one at a
time, plus once with the halving-cycle overlay switched off. Signals are
unchanged; only the trading rules move.

| Field | Type | Description |
|---|---|---|
| `base` | [`SweepResult`](#type-sweepresult)! | Result with the live settings. |
| `rows` | [[`SweepRow`](#type-sweeprow)!]! | One row per nudge. |
| `sharpeMin` | `Float`! | Lowest Sharpe across the ±25% rows. |
| `sharpeMax` | `Float`! | Highest Sharpe across the ±25% rows. |
| `worstMultChange` | `Float`! | Worst relative change in the multiple across the ±25% rows (`-0.33` = 33% lower). |

<a id="type-signalhitrate"></a>

### `SignalHitRate`

How often one signal type was right, against the base rate of acting on any
bar. A BUY is right when price rises 10% before it falls 8%, within 15 days of
the bar it became known; a SELL is right on the mirror image (−10% before
+8%). Events that resolve neither way count as misses.

| Field | Type | Description |
|---|---|---|
| `kind` | `String`! | `zbuy` (BUY signals) or `peak` (SELL signals). |
| `events` | `Int`! | Events with a full 15 days of later data. |
| `hits` | `Int`! | Events that were right. |
| `rate` | `Float`! | `hits / events`. |
| `ciLow` | `Float`! | Lower bound of the 95% Wilson interval of `rate`. |
| `ciHigh` | `Float`! | Upper bound of the 95% Wilson interval of `rate`. |
| `baseRate` | `Float`! | Hit rate of acting on every bar since the bot's start. The signal has an edge only when `ciLow` is above it. |
| `pending` | `Int`! | Recent events still inside their 15-day window, excluded from `events`. |

<a id="type-signalintegrity"></a>

### `SignalIntegrity`

Audit of the append-only signal log against the signals published now. Every
logged signal is counted once in `live`, `backfilled` or `late`; `vanished`
overlaps them.

| Field | Type | Description |
|---|---|---|
| `logged` | `Int`! | Signals in the log. |
| `live` | `Int`! | Logged within two bars of their bar closing: proven to have been known at the time. |
| `backfilled` | `Int`! | Seeded in the log's first batch. Not proof of when they were known. |
| `late` | `Int`! | Added long after their bar closed: the model added a signal to the past. Should be 0. |
| `vanished` | `Int`! | Logged once but no longer published: the model removed a signal from the past. Should be 0. |
| `firstLoggedMs` | `Float`! | When the log's first batch was written, epoch **milliseconds**, UTC. |
| `liveSinceMs` | `Float`! | Close of the earliest bar whose signal was logged live, epoch **milliseconds**, UTC. 0 when none was. |

<a id="type-smallmome"></a>

### `Smallmome`

Retired DNN short-momentum outputs. Every field is always 0.

| Field | Type | Description |
|---|---|---|
| `amo` | `Float`! | Always 0. |
| `ci` | `Float`! | Always 0. |

<a id="type-stresswindow"></a>

### `StressWindow`

A buy & hold drawdown deeper than 35%, from peak to trough.

| Field | Type | Description |
|---|---|---|
| `start` | `Float`! | Day of the peak, epoch **seconds**, UTC. |
| `end` | `Float`! | Day of the trough, epoch **seconds**, UTC. |
| `depth` | `Float`! | Buy & hold return over the window, < −0.35. |
| `returns` | [[`NamedValue`](#type-namedvalue)!]! | Each strategy's return over the same window, keyed by `Scorecard.name`. |

<a id="type-sweepresult"></a>

### `SweepResult`

The bot's result under one setting.

| Field | Type | Description |
|---|---|---|
| `mult` | `Float`! | Final equity multiple. |
| `sharpe` | `Float`! | Annualised Sharpe of daily returns. |
| `maxDd` | `Float`! | Worst peak-to-trough loss, ≤ 0. |

<a id="type-sweeprow"></a>

### `SweepRow`

The bot's result with one threshold changed.

| Field | Type | Description |
|---|---|---|
| `param` | `String`! | `regime_buf` (deep-break buffer), `regime_cat` (catastrophe stop), `regime_redep` (redeploy band), `peak_trim` (trim size), `swing_stop` (bear-swing knife stop), or `cycle_overlay` (overlay switched off). |
| `factor` | `Float`! | Multiplier applied to the live value: 0.75 or 1.25. 0 for `cycle_overlay`. |
| `value` | `Float`! | The threshold's value in this run, as a fraction. 0 for `cycle_overlay`. |
| `mult` | `Float`! | Final equity multiple. |
| `sharpe` | `Float`! | Annualised Sharpe of daily returns. |
| `maxDd` | `Float`! | Worst peak-to-trough loss, ≤ 0. |

<a id="type-symbols"></a>

### `Symbols`

Assets split by asset class.

| Field | Type | Description |
|---|---|---|
| `crypto` | [`String`!]! | Crypto pairs quoted in USDT, for example `BTCUSDT`. Trade on 4-hour bars. |
| `stocks` | [`String`!]! | Equities and ETFs quoted in USD, for example `AAPL`. Trade on daily bars. |

<a id="type-tradebook"></a>

### `TradeBook`

Shares of one stock traded at each price, from one-minute bars of regular trading hours. Prices are in USD.

| Field | Type | Description |
|---|---|---|
| `name` | `String`! | Ticker. |
| `source` | `String`! | Provider of the bars, for example `twelvedata`. |
| `t` | `Float`! | End of the latest minute included, epoch milliseconds, UTC. |
| `updatedAt` | `Float`! | When the collector last refreshed this, epoch milliseconds, UTC. |
| `everyMs` | `Float`! | Milliseconds between refreshes while the market is open. |
| `last` | `Float`! | Closing price of the latest minute. |
| `ranges` | [[`TradeBookRange`](#type-tradebookrange)!]! | The trade book over the latest trading day and over the latest 5, in that order. |
| `minutes` | [[`TradeBookMinute`](#type-tradebookminute)!]! | The latest 30 minutes of the latest trading day, newest first. |

<a id="type-tradebookgroup"></a>

### `TradeBookGroup`

The trade book at one row width.

| Field | Type | Description |
|---|---|---|
| `bucketSize` | `Float`! | Width of one row, in price. |
| `mostTraded` | `Float`! | Lower edge of the row with the most shares. It may lie outside `rows`. |
| `rows` | [[`TradeBookRow`](#type-tradebookrow)!]! | Highest price first, without gaps: up to 12 rows above and below the one holding `last`, within the prices traded. |

<a id="type-tradebookminute"></a>

### `TradeBookMinute`

One minute of trading.

| Field | Type | Description |
|---|---|---|
| `t` | `Float`! | Start of the minute, epoch milliseconds, UTC. |
| `open` | `Float`! | First price of the minute. |
| `close` | `Float`! | Last price of the minute. |
| `shares` | `Float`! | Shares traded in the minute. |

<a id="type-tradebookrange"></a>

### `TradeBookRange`

The trade book over a number of trading days.

| Field | Type | Description |
|---|---|---|
| `days` | `Int`! | Trading days covered, the current one included. |
| `from` | `Float`! | Start of the first minute covered, epoch milliseconds, UTC. |
| `shares` | `Float`! | All shares traded in this time, those outside the listed rows included. |
| `groups` | [[`TradeBookGroup`](#type-tradebookgroup)!]! | The same trades in narrower and wider rows, finest first: about 0.02%, 0.1%, 0.25% and 0.5% of the price per row. |

<a id="type-tradebookrow"></a>

### `TradeBookRow`

Shares traded in one price row. A minute's shares are spread evenly between its
lowest and highest price, because the source does not list single trades.

| Field | Type | Description |
|---|---|---|
| `price` | `Float`! | Lower edge of the row. It reaches up to, but not including, this plus `bucketSize`. |
| `shares` | `Float`! | Shares traded in the row. |

<a id="type-tradeflow"></a>

### `TradeFlow`

Volume of incoming orders by side: who was in a hurry.

| Field | Type | Description |
|---|---|---|
| `seconds` | `Float`! | Seconds covered: 60, or less while the collector has not seen a full minute of trades. |
| `buy` | `Float`! | Size bought by incoming orders, in the base asset. |
| `sell` | `Float`! | Size sold by incoming orders, in the base asset. |
| `largeBuy` | `Float`! | The part of `buy` from large trades. |
| `largeSell` | `Float`! | The part of `sell` from large trades. |
| `prints` | `Int`! | Number of prints. |

<a id="type-user"></a>

### `User`

A user's account.

| Field | Type | Description |
|---|---|---|
| `nameuser` | `String`! | The user's name. |
| `balance` | [[`balance`](#type-balance)!]! | One entry per asset held. |

<a id="type-validation"></a>

### `Validation`

Validation of the bot and paper strategies: what a reviewer needs before
trusting a growth multiple. Scores use daily returns, each net of its own
costs, over the bot's span.

| Field | Type | Description |
|---|---|---|
| `nTrials` | `Int`! | Strategy configurations tried before the live ones were chosen: logged trials plus an estimated 100 unlogged ones. Used to deflate Sharpe ratios and correct p-values. |
| `periodsPerYear` | `Int`! | Return periods per year used to annualise: 365 for crypto, 252 for equities. |
| `scorecards` | [[`Scorecard`](#type-scorecard)!]! | `buy_hold` first, then `bot`, then each paper strategy. |
| `stress` | [[`StressWindow`](#type-stresswindow)!]! | Every buy & hold drawdown deeper than 35%, peak to trough, oldest first. |
| `signals` | [[`SignalHitRate`](#type-signalhitrate)!]! | Hit rate of each signal type (`zbuy`, `peak`). |
| `sensitivity` | [`Sensitivity`](#type-sensitivity) | How the bot's result moves when its thresholds are nudged. Null when not computed. |
| `integrity` | [`SignalIntegrity`](#type-signalintegrity) | How much of the signal history was recorded when it happened. Null until the signal log has run. |

<a id="type-wall"></a>

### `Wall`

A wall: one exact price holding far more than the levels around it. It must be
worth at least $100,000 and exceed the median level of its side (within 2% of
`mid`) by 10 scaled median absolute deviations, for 5 seconds. These are the
collector's defaults and can be configured.

A wall can be one order or many, by one participant or many: public data does
not tell.

| Field | Type | Description |
|---|---|---|
| `side` | `String`! | `bid` (buy orders, holding the price up) or `ask` (sell orders, holding it down). |
| `price` | `Float`! | The exact price. |
| `size` | `Float`! | Size resting there now, in the base asset. |
| `notional` | `Float`! | `price` × `size`, in the quote currency. |
| `distancePct` | `Float`! | Distance from `mid`, in percent. |
| `since` | `Float`! | When the wall was first seen, epoch milliseconds, UTC, by the exchange's clock. It may be older: tracking starts with the collector. Its age is `OrderBook.t - since`. |
| `absorbed` | `Float`! | Size that has traded against this price since then, in the base asset. A wall that absorbs volume and still stands is really holding the price. |

<a id="type-wallevent"></a>

### `WallEvent`

How a wall ended, meaning at least half of it went:

* `consumed`: trades at that price explain at least half of what vanished.
* `pulled`: it was cancelled while the price was within 0.3% and approaching,
  and no wall of similar size appeared on the same side at the same moment.

A pulled wall is a **hint** of spoofing (showing size with no intention to
trade), not proof: anyone may withdraw a large order as the price nears.

| Field | Type | Description |
|---|---|---|
| `side` | `String`! | `bid` or `ask`. |
| `price` | `Float`! | The exact price. |
| `size` | `Float`! | Size that stood there before it went, in the base asset. |
| `outcome` | `String`! | `consumed` or `pulled`. |
| `fillRatio` | `Float`! | Share of the vanished size that trades explain, 0–1. |
| `absorbed` | `Float`! | Size that traded against the wall over its whole life, in the base asset. |
| `distancePct` | `Float`! | Distance from `mid` when it ended, in percent. Negative when the price had passed it. |
| `since` | `Float`! | When the wall was first seen, epoch milliseconds, UTC, by the exchange's clock. |
| `endedAt` | `Float`! | When it ended, epoch milliseconds, UTC, by the exchange's clock. |

<a id="type-zscore"></a>

### `Zscore`

Rolling z-score of the close over the last 180 bars (30 days on 4-hour crypto,
about 8.5 months on daily equities), and the same window's bands in price
space, so `Close == hi` exactly when `value == 2`.

| Field | Type | Description |
|---|---|---|
| `value` | `Float`! | (close − mean) / standard deviation of the last 180 closes. 0 until 30 bars of history exist. |
| `mid` | `Float`! | Mean of the last 180 closes. |
| `hi` | `Float`! | Mean + 2 standard deviations, in price. |
| `lo` | `Float`! | Mean − 2 standard deviations, in price. A close below it is a −2σ deep-value reading. |

