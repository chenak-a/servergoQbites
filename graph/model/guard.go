package model

import (
	"github.com/chenak/hackernews/fallguard"
	"github.com/chenak/hackernews/holdings"
)

// The capability packages own these types; aliases preserve the Go API.
type GuardPanel = fallguard.GuardPanel
type GuardStance = fallguard.GuardStance
type GuardAccount = fallguard.GuardAccount
type GuardPosition = fallguard.GuardPosition
type GuardDip = fallguard.GuardDip
type GuardOrder = fallguard.GuardOrder
type GuardTrade = fallguard.GuardTrade
type GuardLines = fallguard.GuardLines
type GuardLine = fallguard.GuardLine
type GuardNext = fallguard.GuardNext
type GuardPeriod = fallguard.GuardPeriod
type GuardPoint = fallguard.GuardPoint
type GuardPast = fallguard.GuardPast
type GuardLinesPast = fallguard.GuardLinesPast
type GuardLinePast = fallguard.GuardLinePast
type DollarRates = fallguard.DollarRates

type Holding = holdings.Holding
type HoldingTradeInput = holdings.HoldingTradeInput
type HoldingLive = holdings.HoldingLive
type Bought = holdings.Bought
type HoldingGains = holdings.HoldingGains
type Money = holdings.Money
type HoldingPoint = holdings.HoldingPoint
