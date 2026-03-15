package auctioneer

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Bid Retraction: Retract Highest Bid
// ---------------------------------------------------------------------------

func TestRetractHighestBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	bid1 := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)
	bid2 := placeTestBid(t, engine, auction.ID, "bidder-2", 25.0)

	if err := engine.RetractBid(auction.ID, bid2.ID, "bidder-2"); err != nil {
		t.Fatalf("RetractBid failed: %v", err)
	}

	updated, _ := engine.GetAuction(auction.ID)
	if updated.CurrentBid == nil {
		t.Fatal("expected CurrentBid to roll back to bid1")
	}
	if updated.CurrentBid.ID != bid1.ID {
		t.Error("expected CurrentBid to be the first bid after retraction")
	}
}

// ---------------------------------------------------------------------------
// Bid Retraction: Retract Only Bid
// ---------------------------------------------------------------------------

func TestRetractOnlyBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	if err := engine.RetractBid(auction.ID, bid.ID, "bidder-1"); err != nil {
		t.Fatalf("RetractBid failed: %v", err)
	}

	updated, _ := engine.GetAuction(auction.ID)
	if updated.CurrentBid != nil {
		t.Error("expected CurrentBid to be nil after retracting the only bid")
	}
}

// ---------------------------------------------------------------------------
// Bid Retraction: Retract Non-Highest Bid
// ---------------------------------------------------------------------------

func TestRetractNonHighestBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	bid1 := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)
	placeTestBid(t, engine, auction.ID, "bidder-2", 25.0)

	err := engine.RetractBid(auction.ID, bid1.ID, "bidder-1")
	if err != ErrNotHighestBid {
		t.Errorf("expected ErrNotHighestBid, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Bid Retraction: Retract Another Bidder's Bid
// ---------------------------------------------------------------------------

func TestRetractAnotherBiddersBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	err := engine.RetractBid(auction.ID, bid.ID, "bidder-2")
	if err != ErrNotBidOwner {
		t.Errorf("expected ErrNotBidOwner, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Bid Retraction: Retract on Ended Auction
// ---------------------------------------------------------------------------

func TestRetractOnEndedAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)
	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	if _, err := engine.EndAuction(auction.ID); err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}

	err := engine.RetractBid(auction.ID, bid.ID, "bidder-1")
	if err != ErrAuctionNotOpen {
		t.Errorf("expected ErrAuctionNotOpen, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Bid Retraction: Retract Non-Existent Bid
// ---------------------------------------------------------------------------

func TestRetractNonExistentBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	err := engine.RetractBid(auction.ID, uuid.New(), "bidder-1")
	if err != ErrBidNotFound {
		t.Errorf("expected ErrBidNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Auction Extensions: Bid in Extension Window
// ---------------------------------------------------------------------------

func TestBidTriggersExtension(t *testing.T) {
	engine := NewEngine()
	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:          "seller-1",
		Title:             "Extendable Item",
		StartingPrice:     10.0,
		Duration:          1 * time.Hour,
		ExtensionWindow:   30 * time.Minute,
		ExtensionDuration: 15 * time.Minute,
		MaxExtensions:     3,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	startTestAuction(t, engine, auction.ID)

	// Manually wind EndsAt close to the deadline so a bid triggers extension.
	engine.mu.Lock()
	auction.EndsAt = time.Now().Add(5 * time.Minute) // within 30min window
	engine.mu.Unlock()

	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	updated, _ := engine.GetAuction(auction.ID)
	if updated.ExtensionCount != 1 {
		t.Errorf("expected ExtensionCount 1, got %d", updated.ExtensionCount)
	}
	if updated.CurrentBid.ID != bid.ID {
		t.Error("expected CurrentBid to be the placed bid")
	}
}

// ---------------------------------------------------------------------------
// Auction Extensions: Bid Outside Extension Window
// ---------------------------------------------------------------------------

func TestBidOutsideExtensionWindow(t *testing.T) {
	engine := NewEngine()
	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:          "seller-1",
		Title:             "Item",
		StartingPrice:     10.0,
		Duration:          1 * time.Hour,
		ExtensionWindow:   30 * time.Minute,
		ExtensionDuration: 15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	startTestAuction(t, engine, auction.ID)

	// EndsAt is still 1 hour from start — bid is well outside the window.
	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	updated, _ := engine.GetAuction(auction.ID)
	if updated.ExtensionCount != 0 {
		t.Errorf("expected ExtensionCount 0, got %d", updated.ExtensionCount)
	}
}

// ---------------------------------------------------------------------------
// Auction Extensions: Max Extensions Reached
// ---------------------------------------------------------------------------

func TestMaxExtensionsReached(t *testing.T) {
	engine := NewEngine()
	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:          "seller-1",
		Title:             "Item",
		StartingPrice:     10.0,
		Duration:          1 * time.Hour,
		ExtensionWindow:   30 * time.Minute,
		ExtensionDuration: 15 * time.Minute,
		MaxExtensions:     1,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	startTestAuction(t, engine, auction.ID)

	// First bid triggers extension.
	engine.mu.Lock()
	auction.EndsAt = time.Now().Add(5 * time.Minute)
	engine.mu.Unlock()

	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	// Second bid should still be accepted but not extend.
	engine.mu.Lock()
	auction.EndsAt = time.Now().Add(5 * time.Minute)
	engine.mu.Unlock()

	bid2 := placeTestBid(t, engine, auction.ID, "bidder-2", 25.0)

	updated, _ := engine.GetAuction(auction.ID)
	if updated.ExtensionCount != 1 {
		t.Errorf("expected ExtensionCount 1 (capped), got %d", updated.ExtensionCount)
	}
	if updated.CurrentBid.ID != bid2.ID {
		t.Error("expected second bid to be current")
	}
}

// ---------------------------------------------------------------------------
// Auction Extensions: Extension Window of 0
// ---------------------------------------------------------------------------

func TestExtensionWindowDisabled(t *testing.T) {
	engine := NewEngine()
	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:          "seller-1",
		Title:             "Item",
		StartingPrice:     10.0,
		Duration:          1 * time.Hour,
		ExtensionWindow:   0, // disabled
		ExtensionDuration: 15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	startTestAuction(t, engine, auction.ID)

	engine.mu.Lock()
	auction.EndsAt = time.Now().Add(5 * time.Minute)
	engine.mu.Unlock()

	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	updated, _ := engine.GetAuction(auction.ID)
	if updated.ExtensionCount != 0 {
		t.Errorf("expected ExtensionCount 0 (disabled), got %d", updated.ExtensionCount)
	}
}
