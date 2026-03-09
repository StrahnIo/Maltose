package auctioneer

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func createTestAuction(t *testing.T, engine *Engine) *Auction {
	t.Helper()
	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:      "seller-1",
		Title:         "Test Item",
		Description:   "A test auction item",
		StartingPrice: 10.0,
		ReservePrice:  20.0,
		Duration:      1 * time.Hour,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}
	return auction
}

func startTestAuction(t *testing.T, engine *Engine, id uuid.UUID) {
	t.Helper()
	if err := engine.StartAuction(id); err != nil {
		t.Fatalf("StartAuction failed: %v", err)
	}
}

func placeTestBid(t *testing.T, engine *Engine, auctionID uuid.UUID, bidderID string, amount float64) *Bid {
	t.Helper()
	bid, err := engine.PlaceBid(auctionID, bidderID, amount)
	if err != nil {
		t.Fatalf("PlaceBid failed: %v", err)
	}
	return bid
}

// ---------------------------------------------------------------------------
// Core: Create Auction
// ---------------------------------------------------------------------------

func TestCreateAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)

	if auction.ID == uuid.Nil {
		t.Error("expected a non-nil UUID")
	}
	if auction.SellerID != "seller-1" {
		t.Errorf("expected SellerID 'seller-1', got %q", auction.SellerID)
	}
	if auction.Title != "Test Item" {
		t.Errorf("expected Title 'Test Item', got %q", auction.Title)
	}
	if auction.StartingPrice != 10.0 {
		t.Errorf("expected StartingPrice 10.0, got %f", auction.StartingPrice)
	}
	if auction.ReservePrice != 20.0 {
		t.Errorf("expected ReservePrice 20.0, got %f", auction.ReservePrice)
	}
	if auction.Status != StatusPending {
		t.Errorf("expected Status Pending, got %s", auction.Status)
	}
	if auction.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	if auction.EndsAt.IsZero() {
		t.Error("expected EndsAt to be set")
	}
	if engine.AuctionCount() != 1 {
		t.Errorf("expected AuctionCount 1, got %d", engine.AuctionCount())
	}
}

// ---------------------------------------------------------------------------
// Core: Start Auction
// ---------------------------------------------------------------------------

func TestStartAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)

	if err := engine.StartAuction(auction.ID); err != nil {
		t.Fatalf("StartAuction failed: %v", err)
	}

	updated, err := engine.GetAuction(auction.ID)
	if err != nil {
		t.Fatalf("GetAuction failed: %v", err)
	}
	if updated.Status != StatusActive {
		t.Errorf("expected Status Active, got %s", updated.Status)
	}
	if updated.StartedAt == nil {
		t.Fatal("expected StartedAt to be set")
	}
	if updated.StartedAt.IsZero() {
		t.Error("expected non-zero StartedAt")
	}
}

// ---------------------------------------------------------------------------
// Core: Place Valid Bid
// ---------------------------------------------------------------------------

func TestPlaceValidBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	if bid.ID == uuid.Nil {
		t.Error("expected a non-nil bid ID")
	}
	if bid.AuctionID != auction.ID {
		t.Errorf("expected AuctionID %v, got %v", auction.ID, bid.AuctionID)
	}
	if bid.BidderID != "bidder-1" {
		t.Errorf("expected BidderID 'bidder-1', got %q", bid.BidderID)
	}
	if bid.Amount != 15.0 {
		t.Errorf("expected Amount 15.0, got %f", bid.Amount)
	}
	if bid.PlacedAt.IsZero() {
		t.Error("expected PlacedAt to be set")
	}
	if bid.Retracted {
		t.Error("expected Retracted to be false")
	}

	updated, _ := engine.GetAuction(auction.ID)
	if updated.CurrentBid == nil {
		t.Fatal("expected CurrentBid to be set")
	}
	if updated.CurrentBid.ID != bid.ID {
		t.Error("CurrentBid does not match placed bid")
	}
}

// ---------------------------------------------------------------------------
// Core: Bid Below Starting Price
// ---------------------------------------------------------------------------

func TestBidBelowStartingPrice(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	_, err := engine.PlaceBid(auction.ID, "bidder-1", 5.0)
	if err != ErrBidBelowStarting {
		t.Errorf("expected ErrBidBelowStarting, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Core: Bid Below Current Highest
// ---------------------------------------------------------------------------

func TestBidBelowCurrentHighest(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	_, err := engine.PlaceBid(auction.ID, "bidder-2", 12.0)
	if err != ErrBidTooLow {
		t.Errorf("expected ErrBidTooLow, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Core: Seller Self-Bid
// ---------------------------------------------------------------------------

func TestSellerSelfBid(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	_, err := engine.PlaceBid(auction.ID, "seller-1", 15.0)
	if err != ErrSelfBid {
		t.Errorf("expected ErrSelfBid, got %v", err)
	}
}
