package model

import "github.com/chenak/hackernews/market"

// Aliases preserve the Go and GraphQL book models while market owns them.
type OrderBook = market.OrderBook
type BookGroup = market.BookGroup
type BookLevel = market.BookLevel
type DepthBand = market.DepthBand
type Wall = market.Wall
type WallEvent = market.WallEvent
type Print = market.Print
type TradeFlow = market.TradeFlow
