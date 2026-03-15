package auctioneer

import (
	"testing"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Edge Cases: Auction Count
// ---------------------------------------------------------------------------

func TestAuctionCount(t *testing.T) {
	engine := NewEngine()
	if got := engine.AuctionCount(); got != 0 {
		t.Errorf("expected 0, got %d", got)
	}

	createTestAuction(t, engine)
	if got := engine.AuctionCount(); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}

	createTestAuction(t, engine)
	if got := engine.AuctionCount(); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// Edge Cases: Place Bid on Non-Existent Auction
// ---------------------------------------------------------------------------

func TestPlaceBidOnNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	_, err := engine.PlaceBid(uuid.New(), "bidder-1", 10.0)
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Edge Cases: End Non-Existent Auction
// ---------------------------------------------------------------------------

func TestEndNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	_, err := engine.EndAuction(uuid.New())
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Edge Cases: Cancel Non-Existent Auction
// ---------------------------------------------------------------------------

func TestCancelNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	err := engine.CancelAuction(uuid.New())
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Edge Cases: Start Non-Existent Auction
// ---------------------------------------------------------------------------

func TestStartNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	err := engine.StartAuction(uuid.New())
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Edge Cases: Retract Bid on Non-Existent Auction
// ---------------------------------------------------------------------------

func TestRetractBidOnNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	err := engine.RetractBid(uuid.New(), uuid.New(), "bidder-1")
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}
