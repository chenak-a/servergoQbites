# Nexora API
[![Go](https://img.shields.io/badge/-golang-00ADD8?logo=go&logoColor=ffffff)](https://golang.org/)
[![GraphQL](https://img.shields.io/badge/-graphql-E10098?logo=GraphQL&logoColor=FFFFFF.)](https://graphql.org/)

GraphQL API over the candles, indicators, trading signals, backtests and paper
accounts that `nexora-engine` computes into MongoDB. The one thing it writes is
what the owner holds.

## Documentation

* [API guide](docs/README.md): quickstart, concepts, common tasks, errors, limits, freshness and versioning.
* [File guide](docs/file-guide.md): repository structure and the purpose of each tracked file.
* [GraphQL reference](docs/reference.md): every query, mutation, type and field (generated from the schema).
* [OpenAPI 3.1 spec](docs/openapi.yaml): endpoints, status codes and worked examples. Render it with
  `npx @redocly/cli build-docs docs/openapi.yaml -o docs/index.html`, or load it into any OpenAPI viewer.
* The running server answers introspection, and `http://localhost:8090/` serves a playground
  when `ENABLE_PLAYGROUND=true`.

## Run

With the rest of the stack, from the repository root: `docker compose up -d`.

On its own, with MongoDB on `localhost:27017` and Go installed:

```bash
go run .
```

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8090` | Listen port. |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB the pipeline writes to (database `cryptoDatabase`). |
| `DESK_DB` | `cryptoDatabase` | Database of the owner's own data (`holdings`, `holdings_live`, `paperbot_*`), to try something without touching it. Market data always comes from `cryptoDatabase`. |
| `ENABLE_PLAYGROUND` | unset | `true` serves the GraphQL playground at `/`. |
| `CORS_ALLOWED_ORIGINS` | unset | Comma-separated browser origins allowed to call `/query`. |

## Try it

```bash
curl -s localhost:8090/query -H 'content-type: application/json' \
  -d '{"query":"{ symbols { crypto stocks } }"}'
```

More examples are in the [API guide](docs/README.md#common-tasks).

## Develop

```bash
go run github.com/99designs/gqlgen generate   # after editing graph/schema.graphqls
go run ./cmd/gendocs                          # regenerate docs/reference.md and docs/openapi.yaml
go test ./...                                 # includes documentation checks; needs no database
```

Query costs and their budget are in `graph/complexity.go`
([documented here](docs/README.md#query-cost)). A new query that loads lists
needs a cost there; without one it counts as one point per field.

HTTP route assembly is in `internal/httpapi`, separate from
connection and server lifecycle setup in `main`. `internal/health` owns the
bounded Mongo readiness handler and the in-container healthcheck probe; the
HTTP API mounts that handler and `main` retains the CLI exit-code wrapper.
Route and health tests use stub probes, so they do not require MongoDB.
GraphQL resolvers depend on the storage capabilities defined in
`graph/resolver.go`. The server wires independent candle, user, bot, rate,
book and symbol readers, `database.Store.GuardRules()` into Fall Guard reads,
`database.Store.PaperAccounts()` into the `paper` capability through
`graph.WithPaper`,
and `database.Store.HoldingsDomain()` through the GraphQL holdings adapter.
Paper owns its models and Mongo reads independently of GraphQL; GraphQL model
aliases and the original `database.Store` market, paper and portfolio methods
preserve existing Go callers. `candles` owns candle and asset metadata reads,
with an injected registry and no dependency on bots, books, users or holdings.
`Store.CandleDomain()` exposes the raw capability; registry errors, including
`mongo.ErrNoDocuments`, pass through unchanged. `Store.MarketCandles()` adapts
it to GraphQL and maps missing assets to the historical `market.ErrNotFound`.
`market.Store` and `Store.MarketData()` retain the combined legacy API and
candle model aliases, including the same missing-asset behavior. The aliases
preserve Go source compatibility, but reflection reports `candles` as the
defining package for those types.
`bot` independently owns precomputed strategy, backtest and validation models
and market-database reads. `bot.NewStoreWithRegistry` accepts an independent
asset registry; `bot.NewStore` retains the Mongo-backed default.
`Store.BotDomain()` exposes it directly,
`Store.BotData()` adapts its results to the existing GraphQL types, and
`graph.WithBots` wires it without changing the legacy market resolver or
`database.Store.Bot` method. Missing-asset errors retain the established
`asset "<name>": not found` message and sentinel at those compatibility
surfaces. `marketbook` independently owns live order-book and equity trade-book
models and reads from the market database; `market.Store` and `database.Store`
retain their existing book methods and model names as compatibility surfaces.
Its database dependency is market-only, and it preserves the crypto/equity
selection, missing-book behavior, empty-list normalization, and freshness rules.
`Store.MarketBooks()` exposes the book reader directly, and `graph.WithBooks`
wires it independently into the server. Legacy resolver roots continue to use
`Market.OrderBook` and `Market.TradeBook`; the existing interfaces and methods
remain available to Go callers.
`assetregistry` owns individual asset metadata and collection-routing reads.
`Store.Assets()` exposes it without an owner-filtered listing dependency;
bot, candle and Fall Guard validation use it. Missing assets return
`mongo.ErrNoDocuments` at this raw capability, while the existing compatibility
surfaces preserve their `ErrNotFound` behavior. `symbolregistry.Store.Asset`
delegates to the same lookup; its `Asset`, `TimeFrame` and `GainLose` names
remain Go aliases, though reflection reports `assetregistry` as their defining
package. `symbolregistry` independently owns the owner-filtered symbol listing.
`Store.Symbols()` and
`graph.WithSymbols` wire listing into GraphQL, and Fall
Guard uses the same capability for stances. Legacy market and database
`ListSymbols` methods remain available. It reads typed names from the configured
owner database, then filters the market registry (or lists all registered
symbols if no holdings exist). The market capability keeps a raw-ID constructor
for compatibility, but its composition uses the typed reader so MongoDB's
untyped `Distinct` values do not cross the owner/market boundary. That reader
carries a separate presence flag: no held IDs leave the registry unfiltered,
while nonempty holdings with no string IDs still apply an empty `$in` filter
instead of exposing every symbol. Guard stances use the same listing. This
organizational boundary does not change public access rules or provide
authorization. Resolver tests and other callers can provide only the
capabilities they exercise.
Asset lookup and symbol listing still read the same market `datastore`
collection; the split does not provide physical database isolation.
Registry listing and live books share the USDT classification rule via a
small internal package, rather than making registry reads depend on book storage.
The legacy market facade still composes multiple capabilities. These boundaries
do not isolate the underlying Mongo databases or pipeline-owned collections.
`holdings` owns the portfolio models and Mongo reads and writes without a
GraphQL dependency. `Store.HoldingsDomain()` exposes this owner-only capability;
GraphQL model aliases share its holding and trade result types. `graph/adapter`
translates GraphQL input types into the owner domain without directly importing
MongoDB or the database facade; the server wires that adapter directly to the
domain. Its model imports still transitively include MongoDB and other capabilities.
`Store.OwnerHoldings()` delegates to the same adapter and retains the original
`Store` methods for Go callers. The input types keep their existing JSON
representations; stored BSON fields and the paper bot's live-view join remain unchanged.
`fallguard` owns the rule, account and curve models and Mongo reads without
GraphQL dependencies. GraphQL uses those models directly, with
aliases preserving the previous Go model names. `guardexecution` owns the
paper-bot order and trade document contract shared by Fall Guard accounts and
holdings live views, so holdings no longer imports the Fall Guard capability.
The old `fallguard`, `holdings` and GraphQL model names are aliases, preserving
Go assignments and BSON/JSON fields; reflection reports `guardexecution` as
the defining package. The two capabilities still share that document contract.
`Store.GuardData()` and the original
`Store` methods remain available for Go callers. Fall Guard reads panels from
the market database, and accounts, curves and past results from
the owner database. It delegates asset validation and symbol listing to the
registry; symbol listing may read owner holdings.
`exchangerates` owns the USD/CAD rate model and market-database read independently
of Fall Guard and GraphQL; `Store.ExchangeRates()` exposes it directly. The
existing Fall Guard and `database.Store` rate methods and model aliases remain
available, including the GraphQL resolver's existing Guard contract.
`graph.WithGuardRules` wires a rule-only reader and `graph.WithRates` wires
the independent rate reader; neither requires the other. The legacy
`graph.GuardReader`, `Store.FallGuardDomain()` and `fallguard.Store` still
include `DollarRates`, and older resolver roots continue to use that method.
The `fallguard` Go package still imports `exchangerates` for compatibility;
the new boundary separates the reader contracts, not package dependencies.
Rate filtering and the `rule_inputs` document format are unchanged.
`users` owns legacy user-balance models and reads from the market database,
independently of market data and GraphQL. `Store.UserDomain()` exposes the
domain store and `Store.UserData()` adapts it for GraphQL, which is wired
separately in the server. Existing `market.Store.User`, `database.Store.User`,
`MarketStore.User`, and `market.User` callers remain supported. `graph.WithUsers`
overrides the legacy `Market.User` resolver without changing `graph.Resolver`;
older resolver roots continue to use `Market.User`. Missing users retain the
shared `ErrNotFound` identity, and empty
GraphQL balances remain non-null. This does not change authorization or move
the legacy `usercrypto` collection to the owner database.
Database queries explicitly select the market-data or owner-data database;
storage placement does not depend on collection names or prefixes.
The `querylimits` package supplies the same load bounds to storage and
query-cost configuration, keeping those safeguards in step.

CI (`.github/workflows/ci.yml`) also runs gofmt, vet, staticcheck, the race
detector and govulncheck. To update Go, change the `toolchain` line in `go.mod`
and the base image in `Dockerfile` together.

## License
[MIT](https://choosealicense.com/licenses/mit/)
