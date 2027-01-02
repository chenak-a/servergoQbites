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
├── internal/httpapi/
│   ├── http.go                       # HTTP routes, query handler, body limit and CORS
│   ├── http_test.go                  # HTTP, query guard and CORS tests
│   └── paper_test.go                 # Paper-account GraphQL response contract
├── paper/
│   ├── model.go                      # Practice-account models and list normalization
│   └── store.go                      # Owner-database practice-account reads
├── querylimits/limits.go             # Shared query load and cost bounds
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
│   ├── desk_test.go                  # Tests isolation of owner data in the configured desk database
│   ├── dto.go                        # Typed Mongo documents and conversion to GraphQL models
│   ├── dto_test.go                   # Tests document-to-model conversions
│   ├── guard.go                      # Reads Fall Guard results, accounts, curves and dollar rates
│   ├── guard_test.go                 # Tests Fall Guard and rate reads
│   ├── holding_trades.go             # Records imported broker trades against holdings
│   ├── holding_trades_test.go        # Tests trade imports and invalid input handling
│   ├── holdings.go                   # Reads and updates the owner's holdings
│   ├── holdings_test.go              # Tests holding changes and imports
│   ├── market_capability.go          # Market capability and original Store compatibility methods
│   ├── market_capability_test.go     # Market/owner boundary and GraphQL symbol listing tests
│   ├── market_data.go                # Market registry, candles, bots and user reads
│   ├── owner_holdings.go             # Owner-database capability for holding persistence
│   ├── orderbook.go                  # Reads crypto order books and assesses freshness
│   ├── orderbook_test.go             # Tests book decoding, absence, errors and freshness
│   ├── paperbot.go                   # Paper capability access and compatibility methods
│   ├── paperbot_test.go              # Tests paper-account reads
│   ├── paper_capability_test.go      # Tests bounded reads and error propagation
│   ├── store_test.go                 # Tests market reads, paging and errors with mocked Mongo
│   ├── tradebook.go                  # Reads stock trade-book data
│   ├── tradebook_test.go             # Tests stock trade-book reads
│   └── validation_test.go            # Tests decoding of stored signal-validation results
├── docs/
│   ├── README.md                     # API usage, concepts, limits and security guide
│   ├── file-guide.md                 # This guide
│   ├── openapi.base.yaml             # Handwritten HTTP endpoints and examples for OpenAPI generation
│   ├── openapi.yaml                  # Generated OpenAPI document
│   └── reference.md                  # Generated GraphQL reference
└── graph/
    ├── complexity.go                 # Query cost calculation and GraphQL configuration
    ├── complexity_test.go            # Tests query budgets and cost overflow handling
    ├── generated/generated.go        # Generated gqlgen executable schema
    ├── model/
    │   ├── guard.go                  # Fall Guard and holding model types
    │   ├── models_gen.go             # Generated GraphQL model types
    │   ├── orderbook.go              # Order-book model types and list normalization
    │   ├── paperbot.go               # Compatibility aliases to paper-account models
    │   ├── tradebook.go              # Trade-book model types and list normalization
    │   └── validation.go             # Signal-validation model types and list normalization
    ├── query_guard.go                # Bounds costly GraphQL document structures
    ├── query_guard_test.go           # Tests accepted and rejected documents
    ├── resolver.go                   # Independent resolver storage capability contracts
    ├── resolver_test.go              # Tests resolver use of storage capabilities
    ├── schema.graphqls               # GraphQL operations, types and their descriptions
    ├── schema.resolvers.go           # GraphQL resolvers connecting operations to the store
    └── schema_docs_test.go           # Checks schema descriptions and deprecation guidance
```

See the [development commands](../README.md#develop) for regeneration and
testing. The generated resolver file preserves resolver implementations when
gqlgen runs; review its changes after regeneration.
