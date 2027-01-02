# API repository file guide

This describes tracked files in this branch. Generated files are identified
below; change their source and regenerate rather than editing them directly.

```text
nexora-api/
├── .dockerignore                     # Files excluded from the Docker build context
├── .github/workflows/ci.yml          # Go formatting, vet, static analysis, tests and vulnerability checks
├── .gitignore                        # Local build outputs, environment files and rendered docs
├── Dockerfile                        # Builds the Go server and copies it into a nonroot runtime image
├── README.md                         # API overview, configuration, run and development commands
├── go.mod                            # Go module, toolchain and direct dependencies
├── go.sum                            # Dependency checksums
├── gqlgen.yml                        # GraphQL code generation and model bindings
├── assetregistry/
│   └── store.go, store_test.go       # Market asset lookup, routing metadata and compatibility tests
├── bot/
│   ├── dto.go, dto_test.go           # Precomputed strategy BSON decoding and validation normalization
│   ├── model.go                      # Backtest and paper-strategy result models
│   ├── store.go, store_test.go       # Registry-routed bot reads from the market database
│   └── validation.go                 # Strategy validation and sensitivity models
├── candles/
│   ├── dto.go, dto_test.go           # Candle BSON decoding
│   ├── model.go                      # Candle and asset metadata models
│   └── store.go, store_test.go       # Registry-injected candle reads and boundary tests
├── internal/assetclass/symbol.go     # Shared market symbol classification
├── internal/httpapi/
│   ├── http.go                       # HTTP routes, query handler, body limit and CORS
│   ├── http_test.go                  # HTTP, query guard and CORS tests
│   └── paper_test.go                 # Paper-account GraphQL response contract
├── internal/health/
│   ├── health.go                     # Bounded readiness handler and local healthcheck probe
│   └── health_test.go                # Health probe response and endpoint tests
├── exchangerates/
│   └── store.go, store_test.go       # USD/CAD model and market-database read
├── fallguard/
│   ├── model.go                      # Rule and account models; currency-rate compatibility alias
│   ├── store.go, store_test.go       # Rule-only reader, legacy rate delegation and boundary tests
├── guardexecution/
│   └── model.go, model_test.go       # Shared execution document contract and compatibility tests
├── holdings/
│   ├── model.go                      # Owner holding and live-view models; shared execution aliases
│   ├── store.go                      # Owner-database holding reads/writes and presence-aware typed symbol lookup
│   └── trades.go                     # Broker trade imports
├── market/
│   ├── model.go                      # Candle, bot and user compatibility aliases
│   ├── orderbook.go, orderbook_model.go  # Compatibility methods and aliases for live books
│   ├── store.go, store_test.go       # Combined legacy market capability and delegation
│   ├── tradebook.go, tradebook_model.go # Compatibility methods and aliases for trade books
├── marketbook/
│   ├── orderbook.go                  # Live crypto order-book model and list normalization
│   ├── store.go                      # Market-database live-book reads, instrument selection and freshness
│   └── tradebook.go                  # Equity trade-book model and list normalization
├── paper/
│   ├── model.go                      # Practice-account models and list normalization
│   └── store.go                      # Owner-database practice-account reads
├── querylimits/limits.go             # Shared query load and cost bounds
├── symbolregistry/
│   ├── asset.go, asset_test.go       # Legacy asset lookup delegation and aliases
│   └── store.go                      # Owner-filtered market symbol listing
├── users/
│   └── store.go, store_test.go       # Legacy user-balance domain and market-database reads
├── redocly.yaml                      # OpenAPI lint and rendering configuration
├── server.go                         # Server lifecycle, connection setup and healthcheck command
├── server_test.go                    # Healthcheck command tests
├── tools.go                          # Pins code-generation tools outside the server build
├── zscaler-root-ca.crt               # CA certificate installed in the Docker build stage
├── apidocs/
│   ├── examples_test.go              # Checks guide and OpenAPI query examples against the schema
│   ├── openapi.go                    # Generates OpenAPI models from the schema and base document
│   ├── reference.go                  # Renders the GraphQL reference from schema descriptions
│   └── reference_test.go             # Tests generated documents and schema coverage
├── cmd/gendocs/
│   └── main.go                       # Command to regenerate the API reference and OpenAPI document
├── database/
│   ├── database.go                   # Mongo connection and market/owner database selection
│   ├── bot_adapter.go                # Bot domain construction and GraphQL compatibility adapter
│   ├── bot_adapter_test.go           # Bot GraphQL boundary and missing-asset compatibility tests
│   ├── desk_test.go                  # Tests isolation of owner data in the configured desk database
│   ├── exchangerates.go              # Rate capability construction and Store compatibility method
│   ├── fallguard.go                  # Rule-only and legacy Fall Guard construction, registry adapter
│   ├── fallguard_adapter_test.go     # Guard GraphQL wire contract and error propagation
│   ├── guard_test.go                 # Tests Fall Guard and rate reads
│   ├── holding_trades_test.go        # Tests trade imports and invalid input handling
│   ├── holdings_adapter_test.go      # Compatibility, wire contract and domain database isolation
│   ├── holdings_test.go              # Tests holding changes and imports
│   ├── market_adapter.go             # Market domain to GraphQL candle, bot and metadata conversion
│   ├── market_adapter_test.go        # Domain conversion and GraphQL market wire-contract tests
│   ├── market_books.go               # Direct market-only live-book capability construction
│   ├── market_books_test.go          # Book GraphQL contracts and database isolation
│   ├── market_capability.go          # Market-only candle capability and original Store compatibility methods
│   ├── market_capability_test.go     # Market/owner boundary and GraphQL symbol listing tests
│   ├── owner_holdings.go             # Holdings construction and GraphQL compatibility delegation
│   ├── orderbook_test.go             # Tests book decoding, absence and errors
│   ├── paperbot.go                   # Paper capability access and compatibility methods
│   ├── paperbot_test.go              # Tests paper-account reads
│   ├── paper_capability_test.go      # Tests bounded reads and error propagation
│   ├── store_test.go                 # Tests market reads, paging and errors with mocked Mongo
│   ├── symbols.go                    # Independent asset and symbol-listing capability construction
│   ├── users.go                      # User capability construction and GraphQL adapter
│   └── tradebook_test.go             # Tests stock trade-book reads
├── docs/
│   ├── README.md                     # API usage, concepts, limits and security guide
│   ├── file-guide.md                 # This guide
│   ├── openapi.base.yaml             # Handwritten HTTP endpoints and examples for OpenAPI generation
│   ├── openapi.yaml                  # Generated OpenAPI document
│   └── reference.md                  # Generated GraphQL reference
└── graph/
    ├── adapter/
    │   └── holdings.go, holdings_test.go # GraphQL holdings input adapter and domain-stub tests
    ├── complexity.go                 # Query cost calculation and GraphQL configuration
    ├── complexity_test.go            # Tests query budgets and cost overflow handling
    ├── generated/generated.go        # Generated gqlgen executable schema
    ├── model/
    │   ├── guard.go                  # Fall Guard and holdings compatibility aliases
    │   ├── models_gen.go             # Generated GraphQL model types
    │   ├── orderbook.go              # Compatibility aliases to market order-book models
    │   ├── paperbot.go               # Compatibility aliases to paper-account models
    │   ├── tradebook.go              # Compatibility aliases to market trade-book models
    │   └── validation.go             # Compatibility aliases to market validation models
    ├── query_guard.go                # Bounds costly GraphQL document structures
    ├── query_guard_test.go           # Tests accepted and rejected documents
    ├── resolver.go                   # Resolver capability contracts and independent compatibility wrappers
    ├── resolver_test.go              # Tests resolver use of storage capabilities
    ├── schema.graphqls               # GraphQL operations, types and their descriptions
    ├── schema.resolvers.go           # GraphQL resolvers connecting operations to the store
    └── schema_docs_test.go           # Checks schema descriptions and deprecation guidance
```

See the [development commands](../README.md#develop) for regeneration and
testing. The generated resolver file preserves resolver implementations when
gqlgen runs; review its changes after regeneration.
