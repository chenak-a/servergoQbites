# Nexora API guide

The Nexora API is a GraphQL API over the market data, technical indicators,
trading signals, backtests and paper accounts that the Nexora pipeline computes.
This guide explains how to use it. Two companion documents are generated from
the schema and cannot drift from the running server:

| Document | What it covers |
|---|---|
| [GraphQL reference](reference.md) | Every query, mutation, type, field and argument. |
| [OpenAPI 3.1 spec](openapi.yaml) | The HTTP layer: endpoints, status codes, errors and worked request/response examples, plus JSON Schema models of every type. |

**Contents:** [Overview](#overview) · [Quickstart](#quickstart) ·
[Core concepts](#core-concepts) · [Common tasks](#common-tasks) ·
[Errors](#errors) · [Limits and performance](#limits-and-performance) ·
[Data freshness](#data-freshness) · [Security](#security) ·
[Versioning and deprecation](#versioning-and-deprecation) ·
[Known issues](#known-issues) · [Maintaining these docs](#maintaining-these-docs) ·
[Glossary](#glossary)

## Overview

```
 exchanges ──► nexora-engine (Python) ──► MongoDB ──► nexora-api (Go) ──► /query ──► nexora-web
              fetches, computes,                      serves, records
              backtests, validates                    the holdings
```

* **Read-only, except for the holdings.** The four mutations record what the
  owner holds and when it was bought. The engine writes everything else, and nothing here places an order.
* **One endpoint.** All data comes from `POST /query` (or `GET /query`).
* **Computed upstream.** Every indicator, signal and score is computed by
  `nexora-engine`; the API decodes and serves it without recomputation.

## Quickstart

1. Start the stack from the repository root: `docker compose up -d`. The API
   listens on `http://localhost:8090`; `GET /healthz` returns `200` once
   MongoDB is reachable.
2. List the registered assets:

   ```bash
   curl -s localhost:8090/query \
     -H 'content-type: application/json' \
     -d '{"query":"{ symbols { crypto stocks } }"}'
   ```

   ```json
   {"data":{"symbols":{"crypto":["BTCUSDT","ETHUSDT"],"stocks":["AAPL","EXPE","GOOGL","MSFT","NVDA","SPY","TSLA"]}}}
   ```

3. Fetch an asset's header, using variables:

   ```bash
   curl -s localhost:8090/query -H 'content-type: application/json' -d '{
     "query": "query Meta($name: String!) { cryptoMeta(name: $name) { name time gainlose { D W M } } }",
     "variables": { "name": "BTCUSDT" }
   }'
   ```

4. Explore interactively: open `http://localhost:8090/` for the GraphQL
   playground (enabled by `ENABLE_PLAYGROUND=true`, which the compose file
   sets). Its docs panel shows the same descriptions as the
   [reference](reference.md).

From JavaScript:

```ts
async function gql<T>(query: string, variables?: Record<string, unknown>): Promise<T> {
  const res = await fetch('http://localhost:8090/query', {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ query, variables }),
  })
  const body = await res.json()
  // A 200 can still carry errors: always check them.
  if (body.errors?.length) throw new Error(body.errors.map((e: { message: string }) => e.message).join('; '))
  return body.data as T
}
```

## Core concepts

### Assets and timeframes

An asset is identified by its exchange symbol. The class follows from the name:

| Class | Example | Name rule | Bar size (`time`) | Quote |
|---|---|---|---|---|
| Crypto | `BTCUSDT` | ends in `USDT` | `4h` | USDT |
| Equity/ETF | `AAPL` | anything else | `1d` | USD |

All lengths in the schema ("14-bar RSI", "180-bar z-score") are in bars of the
asset's own timeframe. A 180-bar window is 30 days on crypto but about 8.5
months on equities.

### Candles and the forming bar

`candles` returns bars ascending by `hcl.opentime` (epoch **milliseconds**,
UTC). The last bar is usually still forming: its `Close`, `High`, `Low` and
`Volume` update about every minute (crypto) until it closes, and its
indicators and signal are recomputed when it does.

### Signals: where versus when

Each bar carries the model's signal in `ai.other`, in two views. They differ
because a top can only be recognised after price has fallen from it.

| Field family | Marks | Look-ahead? | Use for |
|---|---|---|---|
| `BUYSELL`, `BUYSELLevel`, `BUYSELLconf` | where a bottom or top **was** | Yes: a SELL is dated back to the peak | drawing markers |
| `ACTION`, `ACTIONconf`, `ACTIONref` | the bar the signal became **known** | No | trading, scoring, alerts |

Codes: `0` HOLD, `1` BUY (zbuy), `2` SELL (peak), `3` ACCUMULATE, `4` WATCH
(chart only; never appears in `ACTION`). For a SELL, `ACTIONref` holds the
`opentime` of the peak it refers to.

Example: a peak at bar 100 is confirmed by a 10% drawdown at bar 112. Bar 100
gets `BUYSELL: 2`; bar 112 gets `ACTION: 2, ACTIONref: <opentime of bar 100>`.

`BUYSELLconf` and `ACTIONconf` are model probabilities, not measured accuracy.
Measured hit rates are in `Bot.validation.signals`.

### The bot and the paper strategies

`bot(name)` returns a full backtest of the trading bot over the asset's
history, recomputed after every bar closes. Bar-indexed arrays (`t`, `close`,
`equity`, ...) share one index, and the trade lists (`entries`, `exits`, ...)
are indices into them. `t` is in epoch **seconds**.

`strategies` holds simpler daily paper strategies on the same span, sampled on
`paperT`. Their costs (0.15% per side for crypto) are lower than the bot's
(1% per side), so compare them through `validation`, not `mult`.

The bot's history, and that of every strategy that uses signals, replays the
**current** model over the past: it is in-sample. Only the paper record since
the strategies were registered is a clean test.

### The order book, walls and trades

`orderBook(name)` is the live book of a crypto pair on one exchange (`source`),
rewritten about once a second by a separate collector process. It is `null` for
equities and until the collector has run. When the collector stops or loses the
exchange, the last book stays readable with `stale: true`, so check `stale`
before showing or using a price.

Market data is anonymous. The API therefore describes **sizes, not people**:

* A **wall** (`walls`) is one exact price holding far more than its neighbours.
  `absorbed` is what has traded against it so far: a wall that absorbs volume
  and still stands is really holding the price.
* When a wall goes, `wallEvents` says whether it was `consumed` (traded
  through) or `pulled` (cancelled as the price approached, without reappearing
  elsewhere). A pulled wall is a hint of spoofing, not proof.
* A **large trade** (`large`) is one incoming order's fills added up.
  `side` is the side of that incoming order.

Walls shorter than 5 seconds are not reported, and orders split over several
prices are not joined. Most walls that go were only moved along with the price
by market makers; those are left out of `wallEvents`, and the wall at the new
price starts with a new `since`.

### Fall Guard: the rule, its paper account and the holdings

Fall Guard is the rule the terminal trades on paper. It holds an asset and leaves
it for the big falls: a coin when Bitcoin closes far enough under its 20 week
average or in the bad year of Bitcoin's four-year cycle, half of a stock when the
Nasdaq 100 closes far enough under its 200 day average. It costs 2% per side.

| Query | What it is |
|---|---|
| `fallGuard(name)` | The rule replayed on one asset since June 2018, against holding it. Every registered asset has one, a few minutes after it is added. |
| `guardStances` | Where the rule stands today on every registered asset, with both results: the end of each `fallGuard`. |
| `guardAccount`, `guardCurve` | The live paper account: the owner's holdings together (`own` is `true`), or $10,000 over six assets and a cash part while none is recorded. |
| `guardPast` | The $10,000 account replayed since June 2018. |
| `dollarRates` | What a US dollar was worth in Canadian dollars at the end of each day since 2005, to show past amounts in either. |
| `holdings` | What the owner holds. The rule takes over each one from the price at that moment, and `live` says what it did with it since. |

`part` is how much of an asset the rule holds: `1` is all of it, `0.5` half and
`0` none. The rule was chosen on the same past that `fallGuard` and `guardPast`
replay, so those results are in-sample; only the live account is a clean test.

A holding keeps its own rule when it is recorded again with nearly the amount the
rule holds (within 3%), for example after the owner has followed a sale. Any other
amount starts the rule again from the price of that moment.

`live.gains` is about the owner's own units, not about the rule. Each amount in it
is what a gain is counted from: units × `live.price` less `day`, `year` or `all` is
the gain of today, of this year or of all time. An amount is `null` when it is not
known, for example `year` without a purchase date. Sold units and dividends are not
in it. `live.bought` has the days: from a broker's list, or the day typed in
(`boughtOn`). `trades` has every purchase and sale recorded, with its units and money.
Those are in the shares of that day, so a later stock split is not in them; `live` has
it worked out.

### Validation: how much to trust a result

`bot.validation` exists because growth multiples over one asset's history
mostly measure a few big rallies. Read it in this order:

1. **`scorecards[].beatsHoldPAdj`**: the probability that a strategy's
   Sharpe edge over buy & hold is luck, corrected for `nTrials` configurations
   tried. Below `0.05` the edge survives the search that produced it. Anything
   higher means a bigger multiple is consistent with chance.
2. **`stress`**: each strategy's return through every buy & hold drawdown
   deeper than 35%. This is where timing has to earn its keep.
3. **`signals`**: a signal type has an edge only when its whole 95% interval
   (`ciLow` to `ciHigh`) is above `baseRate`.
4. **`sensitivity`**: if `worstMultChange` or the `sharpeMin`–`sharpeMax`
   spread is large, the multiple depends on exact settings (overfit risk).
5. **`integrity`**: `late` and `vanished` must be 0 (no rewriting of past
   signals). `live / logged` is the share of history proven point-in-time.

## Common tasks

### Load a chart with infinite scroll

Fetch the latest page, then page backwards with `before` while `hasMore`:

```ts
const PAGE = `query Page($name: String!, $before: Float, $limit: Int!) {
  candles(name: $name, before: $before, limit: $limit) {
    hasMore earliest data { hcl { opentime Open High Low Close Volume } }
  }
}`

let page = await gql<{ candles: CandlePage }>(PAGE, { name: 'BTCUSDT', limit: 1500 })
let bars = page.candles.data
while (page.candles.hasMore && userScrolledLeft()) {
  page = await gql(PAGE, { name: 'BTCUSDT', before: bars[0].hcl.opentime, limit: 1500 })
  bars = [...page.candles.data, ...bars] // older bars go in front
}
```

`before` is exclusive, so pages never overlap. `earliest` tells you how far
back history goes before you reach it.

### Poll the latest price cheaply

```graphql
query Quote($name: String!) {
  cryptoMeta(name: $name) { gainlose { D } }
  candles(name: $name, limit: 1) { data { hcl { Close } } }
}
```

About 110 bytes. Once a minute is enough; see [Data freshness](#data-freshness).

### Find the latest actionable signal

Fetch recent bars and take the last one with `ACTION > 0`:

```graphql
query Recent($name: String!) {
  candles(name: $name, limit: 500) {
    data { hcl { opentime Close } ai { other { ACTION ACTIONconf ACTIONref } } }
  }
}
```

### Follow the order book

Poll once a second at most, and only for the pair on screen (about 10 KB):

```graphql
query Book($name: String!) {
  orderBook(name: $name) {
    source stale ageMs bestBid bestAsk bucketSize
    bids { price size total }
    asks { price size total }
    walls { side price notional since absorbed }
    trades { t side price size large }
  }
}
```

### Get the bot's verdict without the series

Select only what you need; the full `Bot` with every series is about 3 MB.

```graphql
{
  bot(name: "BTCUSDT") {
    stance emaGapPct
    validation {
      scorecards { name sharpe maxDd beatsHoldPAdj }
      integrity { live logged late vanished }
    }
  }
}
```

### Record what the owner holds

`setHolding` replaces what was recorded for that asset. Every mutation returns all
holdings as they are afterwards.

```graphql
mutation Set($holding: HoldingInput!) {
  setHolding(holding: $holding) {
    symbol units price currency
    live { value hold part reason }
  }
}
```

```json
{ "holding": { "symbol": "NVDA", "units": 12.5, "price": 141.2, "currency": "USD" } }
```

`live` is `null` until the paper bot has seen the holding, a few seconds later.
Add `boughtOn` when all of it was bought on one day.

A broker's files go in with two mutations: `importHoldings` replaces what the last
report brought in, and `importTrades` records the purchases and sales of those
assets. The website reads Wealthsimple's Holdings report and Custom activity
statement and sends them this way; the files themselves never reach the API.

## Errors

Check the HTTP status **and** the `errors` array. A request that runs returns
`200` even if a field failed.

| HTTP | `extensions.code` | Cause | What to do |
|---|---|---|---|
| 200 | none | A resolver failed, for example `asset "X": not found`. The field is `null` and named in `path`. Other fields still return. | Check the symbol against `symbols`. |
| 200 | `COMPLEXITY_LIMIT_EXCEEDED` | The operation costs more than 1,000,000 points (see [Query cost](#query-cost)) or the query is over a size limit below; the message says which. Nothing ran. | Send one asset per request, lower `limit`, or select fewer fields. |
| 422 | `GRAPHQL_PARSE_FAILED` | The query is not valid GraphQL. | Fix the syntax at `locations`. |
| 422 | `GRAPHQL_VALIDATION_FAILED` | Unknown field or argument, or a wrong type. | Compare with the [reference](reference.md). |
| 400 | none | Body is not JSON, or the content type or method is not supported. | Send `POST` with `content-type: application/json`, or `GET`. |
| 406 | none | A mutation sent with `GET`. | Send it with `POST`. |
| 413 or 431 | none | The request body is over 1 MiB (413), or the URL and headers are over 64 KiB (431). | Send a smaller query. |
| 503 | none | `/healthz` only: MongoDB is unreachable. | Check the `mongo` container. |

Error messages are for humans and may change; branch on the HTTP status and
`extensions.code`, not on message text.

## Limits and performance

| Limit | Value |
|---|---|
| Operation complexity | 1,000,000 points (see [Query cost](#query-cost)) |
| Selections in a query, with every fragment expanded | 1,000 |
| Nesting depth | 20 levels |
| `__schema` and `__type` fields in one operation | 2 |
| Alias length | 64 characters |
| Request body | 1 MiB |
| URL and headers | 64 KiB |
| `candles.limit` | default 1,500, maximum 5,000 (larger values are capped) |
| Request read timeout | 10 seconds |
| Response write timeout | 30 seconds |
| Compression | none; responses are plain JSON |

Measured locally on BTCUSDT:

| Request | Size | Time |
|---|---|---|
| `cryptoMeta` | 158 B | 2 ms |
| `candles(limit: 1500)` with every field | 833 KB | 40 ms |
| `bot` with every series | 3.2 MB | 100 ms |

### Query cost

An operation's cost is the sum over its top-level fields, aliases included:

| Field | Points |
|---|---|
| `candles` | 10,000 + bars × (100 + fields) |
| `crypto` (deprecated) | 10,000 + 5,000 × (100 + fields) |
| `bot` | 10,000 + 5,000 × (40 + fields) |
| `orderBook` | 10,000 + 150 × (10 + fields) |
| `fallGuard`, `guardPast` | 10,000 + 5,000 × (10 + fields) |
| `guardCurve`, `dollarRates`, `holdings` and every mutation | 10,000 + 10,000 × (10 + fields) |
| `guardAccount` | 10,000 + 500 × (10 + fields) |
| `guardStances` | 10,000 + 100 × (10 + fields) |
| `cryptoMeta`, `User`, `symbols` | 10,000 + fields |

*bars* is `limit` after its default and cap are applied, not the number of
bars that exist. *fields* counts every field selected below the top-level one,
objects included: `data { hcl { Close } }` is 3.

| Request | Points |
|---|---|
| `candles(limit: 1500) { data { hcl { Close } } }` | 164,500 |
| `candles(limit: 5000)` with every field | 830,000 |
| `bot` with every field | 635,000 |
| Two `candles(limit: 5000)` in one operation | over 1,000,000: rejected |

So one request can load 5,000 bars with every field. For more bars, page with
`before`; for more assets, send one request each.

There is no rate limit. Every request reads MongoDB, so poll at the pace the
data changes, not faster.

## Data freshness

The API serves whatever the pipeline last wrote:

| Data | Updated |
|---|---|
| The forming bar's prices, `GainLoss` | every pipeline cycle: about 1 minute for crypto, about 1 hour for equities |
| Indicators and signals of closed bars, `bot`, `validation` | when a bar closes: every 4 hours for crypto, daily for equities |
| `validation.integrity` | after each bar close, once the signal log has been written |
| `guardAccount`, `holdings.live` | every few seconds; `stale` says when the bot has stopped |
| `guardCurve` | a point per minute for two days, then one per hour for 90 days, then one per day |
| `fallGuard`, `guardStances` | with the asset's prices, so also a few minutes after it is added; the rule itself decides once a day |
| `guardPast`, `dollarRates` | once a day |
| `orderBook` | about every second, crypto only; `ageMs` and `stale` say how current it is |

A response is not a consistent snapshot across fields. The forming candle is
patched every cycle, but `bot` is recomputed only when a bar closes, so the
bot's last `close` and `equity` can lag the latest candle's `Close` by up to
one bar. To line them up, match `bot.t` (seconds) to candle `opentime`
(milliseconds).

## Security

* **No authentication.** The API is designed to listen on localhost only; the
  compose file binds it to `127.0.0.1:8090`. Put authentication in front of it
  before exposing it to any network: whoever reaches it can read and change the
  holdings.
* **JSON only.** `POST /query` refuses forms, which any website could send from
  the owner's browser without asking. `GET` runs queries, not mutations.
* **CORS** is off by default. Set `CORS_ALLOWED_ORIGINS` (comma-separated) to
  allow specific browser origins. The dashboard uses a same-origin dev proxy
  and needs none.
* **The playground** is served only with `ENABLE_PLAYGROUND=true`.

## Versioning and deprecation

The API has one version and evolves without breaking clients:

* **Additive changes** (new types, fields, arguments with defaults) ship
  without notice.
* **Removals and behaviour changes** are announced first: the field gets
  `@deprecated(reason: ...)` naming what to use instead, which introspection,
  the playground and the [reference](reference.md) all show. It keeps working
  until no client uses it.

Current deprecations:

| Element | Use instead |
|---|---|
| `Query.crypto` | `cryptoMeta` for the header plus `candles` for paged history |
| `Query.paperBot`, `Query.paperChallenger` | `guardAccount`, `guardCurve` and `guardPast`. Both old accounts stopped on December 25, 2026. |
| `Ai.bigmome`, `Ai.sell`, `Ai.smallmome`, `Ai.buy`, `Ai.mome`, `Other.amo`, `Other.amo1` | Nothing: retired neural-network outputs, always 0. Use `Ai.other`. |

## Known issues

* **`Macd.histogram` is the MACD signal line**, the 9-bar EMA of
  `Macd.line`, not the histogram. Compute the histogram as
  `line - histogram`. The dashboard's MACD panel currently draws the signal
  line as histogram bars.
* **`projection` is in-sample.** It sums the stored signal history's
  BUY→SELL legs, using the current model's signals, without costs or
  compounding. It describes the past, not the future.
* **Signal history before the log started is backfilled.** Check
  `validation.integrity.live` before treating old signals as point-in-time.
* **Mixed time units.** Candle `opentime` and order book times are milliseconds, as are all Fall Guard and holding times; `Bot.t`,
  `paperT` and `StressWindow` times are seconds; `SignalIntegrity` times are
  milliseconds. Every field's description states its unit.

## Maintaining these docs

The GraphQL schema (`graph/schema.graphqls`) is the source of truth.

```bash
# After editing graph/schema.graphqls or docs/openapi.base.yaml:
go run github.com/99designs/gqlgen generate   # server code
go run ./cmd/gendocs                          # docs/reference.md and docs/openapi.yaml
go test ./...                                 # fails if any of the above is stale

# Lint the OpenAPI document and render it as a single HTML page:
npx @redocly/cli lint
npx @redocly/cli build-docs docs/openapi.yaml -o docs/index.html
```

`go test` enforces three rules: every type, field and argument has a
description; every deprecation gives a reason; and the generated documents
match the schema. Hand-written content lives in this guide and in
`docs/openapi.base.yaml` (the HTTP layer and examples).

## Glossary

| Term | Meaning |
|---|---|
| **Fall Guard** | The rule traded on paper: hold, but step out of the big falls. |
| **Bad year** | The year after the peak of Bitcoin's four-year cycle. Fall Guard holds no coins in it, except after a zbuy. |
| **zbuy** | A BUY signal: a confirmed deep-value bottom (z-score ≤ −2, oversold RSI, deep drawdown) that the zbuy model expects to recover. |
| **peak** | A SELL signal: a cycle top flagged by the peak model and confirmed by a 10% drawdown. |
| **Wall** | One price in the order book holding far more than the levels around it. |
| **Imbalance** | (buy orders − sell orders) / both, within a distance of the price. |
| **Spoofing** | Showing a large order with no intention to trade it, to move the price. |
| **Regime / 200-day EMA** | The bot's trend line (`Formula.ema`). Above it the bot holds; a deep break below it exits. |
| **In-sample** | Measured on the same data used to build or tune the model, so it overstates live performance. |
| **Sharpe ratio** | Annualised mean return divided by its volatility. |
| **Sortino ratio** | Like Sharpe, but only downside volatility counts. |
| **Calmar ratio** | Annual growth divided by the worst drawdown. |
| **Max drawdown** | Worst peak-to-trough loss. |
| **Deflated Sharpe** | Probability the true Sharpe is above zero after accounting for how many strategies were tried. |
| **Šidák correction** | Adjusts a p-value for many tries: `1 − (1 − p)^n`. |
| **Wilson interval** | A 95% confidence interval for a hit rate that stays sensible with few events. |
| **Base rate** | The hit rate of acting on every bar; what a signal must beat. |
| **Up/down capture** | Mean return on the benchmark's up (down) days as a share of the benchmark's. |
