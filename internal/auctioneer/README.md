# Auctioneer — In-Memory Auction Engine

The `auctioneer` package is a standalone, thread-safe auction engine written in Go. It manages the full lifecycle of auctions — creation, bidding, retractions, soft-close extensions, and event-driven integration — entirely in memory with zero external dependencies beyond `google/uuid`.

## Features

- **Full lifecycle management** — Pending → Active → Ended / Cancelled with strict state validation
- **Bidding** — Validates amounts against starting price, current high bid, and seller self-bid rules
- **Bid retraction** — Only the current highest bid can be retracted, by its owner; rolls back to previous high
- **Soft-close extensions** — Automatically extends the deadline when a bid arrives near the end (anti-sniping)
- **Event hooks** — Subscribe to domain events (created, started, bid placed, retracted, extended, ended, cancelled)
- **Thread-safe** — All engine operations are safe for concurrent use via `sync.RWMutex`
- **Audit trail** — Retracted bids are soft-deleted in `BidHistory` for full traceability

## Package Structure

```
internal/auctioneer/
├── doc.go          # Package-level documentation with usage example
├── auction.go      # Auction entity, Status enum, AuctionConfig, state transitions
├── bid.go          # Bid entity
├── engine.go       # Engine — central coordinator, thread-safe API
├── events.go       # Event types, Subscriber interface, SubscriberFunc adapter
├── errors.go       # Domain-specific sentinel errors
├── engine_test.go  # Core lifecycle tests
├── lifecycle_test.go  # Lifecycle transition tests
├── bidding_test.go    # Bidding, retraction, and extension tests
├── events_test.go     # Event subscription tests
└── edge_cases_test.go # Concurrent access and edge case tests
```

## Quick Start

```go
package main

import (
    "fmt"
    "time"
    "github.com/leviackerman/maltose/internal/auctioneer"
)

func main() {
    eng := auctioneer.NewEngine()

    // Subscribe to all events.
    eng.Subscribe(auctioneer.SubscriberFunc(func(e auctioneer.Event) {
        fmt.Printf("[%s] %s\n", e.Type, e.AuctionID)
    }))

    // Create an auction.
    auction, _ := eng.CreateAuction(auctioneer.CreateAuctionRequest{
        SellerID:      "seller-1",
        Title:         "Vintage Guitar",
        Description:   "1965 Fender Stratocaster",
        StartingPrice: 500.00,
        ReservePrice:  800.00,
        Duration:      30 * time.Minute,
    })

    // Start it.
    _ = eng.StartAuction(auction.ID)

    // Place bids.
    bid, _ := eng.PlaceBid(auction.ID, "buyer-1", 550.00)
    _, _ = eng.PlaceBid(auction.ID, "buyer-2", 600.00)

    // Retract a bid.
    _ = eng.RetractBid(auction.ID, bid.ID, "buyer-1")

    // End and determine winner.
    ended, _ := eng.EndAuction(auction.ID)
    fmt.Printf("Winner: %s\n", ended.WinnerID)
}
```

## Auction Lifecycle

```
Pending  ──Start()──→  Active  ──End()──→  Ended
   │                      │
   └──Cancel()──→  Cancelled  ←──Cancel()──┘
```

| State | Description |
|-------|-------------|
| `Pending` | Auction created but not yet accepting bids |
| `Active` | Accepting bids until `EndsAt` |
| `Ended` | Closed; winner determined (if reserve met) |
| `Cancelled` | Terminated before or during active phase |

## Soft-Close Extensions

Configured per-auction via `AuctionConfig`:

| Field | Purpose |
|-------|---------|
| `ExtensionWindow` | Time before `EndsAt` that triggers an extension (e.g., 1 minute) |
| `ExtensionDuration` | How much time to add (e.g., 2 minutes) |
| `MaxExtensions` | Maximum number of extensions (0 = unlimited) |

When a bid is placed within the extension window, `EndsAt` is pushed forward automatically.

## Domain Events

| Event | Payload | Triggered By |
|-------|---------|-------------|
| `auction.created` | `nil` | `CreateAuction` |
| `auction.started` | `nil` | `StartAuction` |
| `bid.placed` | `*Bid` | `PlaceBid` |
| `bid.retracted` | `*Bid` (with ID only) | `RetractBid` |
| `auction.extended` | `*ExtensionInfo` | `PlaceBid` (when extension triggers) |
| `auction.ended` | `nil` | `EndAuction` |
| `auction.cancelled` | `nil` | `CancelAuction` |

## Error Reference

| Error | Cause |
|-------|-------|
| `ErrAuctionNotFound` | Auction ID does not exist |
| `ErrAuctionNotOpen` | Bid/retract on non-Active auction |
| `ErrAuctionEnded` | Modify an already-ended auction |
| `ErrBidTooLow` | Bid ≤ current highest bid |
| `ErrBidBelowStarting` | Bid < starting price |
| `ErrInvalidTransition` | Illegal status change |
| `ErrSelfBid` | Seller bids on own auction |
| `ErrBidNotFound` | Bid ID not in history |
| `ErrNotHighestBid` | Retract a non-winning bid |
| `ErrNotBidOwner` | Retract another's bid |
| `ErrMaxExtensionsReached` | Extension cap hit |

## Design Decisions

- **In-memory only** — No persistence layer. Designed as a library for embedding in CLI tools, IPC systems, or network services.
- **float64 for prices** — Simple and sufficient for a demo engine. Production systems should use a fixed-point type.
- **Synchronous events** — Subscribers are called inline. They must not block; slow work should be dispatched to goroutines.
- **Soft-delete retractions** — `Bid.Retracted = true` preserves the audit trail instead of removing entries.
- **No networking** — The engine is protocol-agnostic. It can be wrapped by gRPC, HTTP, WebSocket, or CLI layers.
