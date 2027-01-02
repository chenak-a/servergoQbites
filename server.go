package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chenak/hackernews/database"
	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/graph/adapter"
	"github.com/chenak/hackernews/internal/health"
	"github.com/chenak/hackernews/internal/httpapi"
)

const (
	defaultPort     = "8090"
	defaultMongoURI = "mongodb://localhost:27017"
	// The header limit bounds queries sent in the URL of a GET.
	maxHeaderBytes    = 64 << 10
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 120 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// healthcheck probes this process's /healthz; the distroless image has no
// curl, so the compose healthcheck runs the binary as `server healthcheck`.
func healthcheck(port string) int {
	if err := health.Check(port); err != nil {
		log.Print(err)
		return 1
	}
	return 0
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck(getenv("PORT", defaultPort)))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, disconnect, err := database.Connect(ctx, getenv("MONGO_URI", defaultMongoURI), os.Getenv("DESK_DB"))
	if err != nil {
		log.Fatal(err)
	}

	origins := httpapi.ParseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	resolver := &graph.Resolver{
		Owner: adapter.NewHoldings(store.HoldingsDomain()),
	}
	root := graph.WithPaper(resolver, store.PaperAccounts())
	root = graph.WithCandles(root, store.MarketCandles())
	root = graph.WithUsers(root, store.UserData())
	root = graph.WithBots(root, store.BotData())
	root = graph.WithGuardRules(root, store.GuardRules())
	root = graph.WithRates(root, store.ExchangeRates())
	root = graph.WithBooks(root, store.MarketBooks())
	root = graph.WithSymbols(root, store.Symbols())
	mux := httpapi.New(root, store.Ping, origins, os.Getenv("ENABLE_PLAYGROUND") == "true")

	port := getenv("PORT", defaultPort)
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	go func() {
		log.Printf("GraphQL API listening on :%s (/query)", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	if err := disconnect(shutdownCtx); err != nil {
		log.Printf("mongo disconnect: %v", err)
	}
}
