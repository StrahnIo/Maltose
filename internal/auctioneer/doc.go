/*
Package auctioneer provides an in-memory auction engine for managing
auctions, bids, retractions, soft-close extensions, and event-driven
integration.

Architecture

The package is organised around four core concepts:

  - Auction — the central entity representing a single auction with its
    full lifecycle (Pending → Active → Ended / Cancelled), bid history,
    and soft-close extension configuration.

  - Bid — an immutable record of a bid placed on an auction. Bids are
    soft-deleted on retraction to preserve the audit trail.

  - Engine — the thread-safe coordinator that manages all auctions,
    validates operations, and emits domain events. All public methods
    on Engine are safe for concurrent use.

  - Events — a subscriber pattern that allows external code to react
    to state changes (auction created, bid placed, auction extended,
    etc.) without coupling to the engine internals.

Lifecycle

An auction progresses through these states:

    ┌─────────┐  Start()  ┌────────┐  End()   ┌────────┐
    │ Pending │ ────────→ │ Active │ ───────→ │ Ended  │
    └─────────┘           └────────┘          └────────┘
          │                    │
          │  Cancel()          │  Cancel()
          ▼                    ▼
      ┌───────────┐    ┌───────────┐
      │ Cancelled │    │ Cancelled │
      └───────────┘    └───────────┘

Bids are only accepted while the auction is Active and the current time
is before EndsAt.

Soft-Close Extensions

When a bid is placed within the ExtensionWindow before EndsAt, the
auction deadline is automatically extended by ExtensionDuration. This
prevents sniping — placing a last-second bid that others cannot
respond to. Extensions can be capped with MaxExtensions.

Bid Retraction

Only the current highest bid can be retracted, and only by the bidder
who placed it. On retraction, the CurrentBid rolls back to the previous
highest non-retracted bid. Retracted bids remain in BidHistory with
Retracted=true for audit purposes.

Event Hooks

The Engine exposes Subscribe/Unsubscribe methods. Subscribers implement
the Subscriber interface and receive synchronous callbacks for every
domain event. Subscribers MUST NOT block — they should dispatch to
goroutines if they need to perform slow work.

Usage Example

    package main

    import (
        "fmt"
        "time"
        "github.com/leviackerman/maltose/internal/auctioneer"
    )

    func main() {
        eng := auctioneer.NewEngine()

        // Subscribe to events.
        eng.Subscribe(auctioneer.SubscriberFunc(func(e auctioneer.Event) {
            fmt.Printf("event: %s  auction=%s\n", e.Type, e.AuctionID)
        }))

        // Create and start an auction.
        auction, _ := eng.CreateAuction(auctioneer.CreateAuctionRequest{
            SellerID:      "seller-1",
            Title:         "Vintage Guitar",
            Description:   "1965 Fender Stratocaster, sunburst",
            StartingPrice: 500.00,
            ReservePrice:  800.00,
            Duration:      30 * time.Minute,
        })
        _ = eng.StartAuction(auction.ID)

        // Place bids.
        bid, _ := eng.PlaceBid(auction.ID, "buyer-1", 550.00)
        _, _ = eng.PlaceBid(auction.ID, "buyer-2", 600.00)

        // Retract a bid.
        _ = eng.RetractBid(auction.ID, bid.ID, "buyer-1")

        // End the auction.
        ended, _ := eng.EndAuction(auction.ID)
        fmt.Printf("winner: %s\n", ended.WinnerID)
    }
*/
package auctioneer
