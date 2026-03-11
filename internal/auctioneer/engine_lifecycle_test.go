package auctioneer

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Core: Bid on Ended Auction
// ---------------------------------------------------------------------------

func TestBidOnEndedAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)
	placeTestBid(t, engine, auction.ID, "bidder-1", 25.0)

	if _, err := engine.EndAuction(auction.ID); err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}

	_, err := engine.PlaceBid(auction.ID, "bidder-2", 30.0)
	if err != ErrAuctionNotOpen {
		t.Errorf("expected ErrAuctionNotOpen, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Core: Bid on Cancelled Auction
// ---------------------------------------------------------------------------

func TestBidOnCancelledAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	if err := engine.CancelAuction(auction.ID); err != nil {
		t.Fatalf("CancelAuction failed: %v", err)
	}

	_, err := engine.PlaceBid(auction.ID, "bidder-1", 15.0)
	if err != ErrAuctionNotOpen {
		t.Errorf("expected ErrAuctionNotOpen, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Core: End Auction with Winner
// ---------------------------------------------------------------------------

func TestEndAuctionWithWinner(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)
	placeTestBid(t, engine, auction.ID, "bidder-1", 25.0)

	ended, err := engine.EndAuction(auction.ID)
	if err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}
	if ended.Status != StatusEnded {
		t.Errorf("expected Status Ended, got %s", ended.Status)
	}
	if ended.WinnerID != "bidder-1" {
		t.Errorf("expected WinnerID 'bidder-1', got %q", ended.WinnerID)
	}
}

// ---------------------------------------------------------------------------
// Core: End Auction No Bids
// ---------------------------------------------------------------------------

func TestEndAuctionNoBids(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	ended, err := engine.EndAuction(auction.ID)
	if err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}
	if ended.Status != StatusEnded {
		t.Errorf("expected Status Ended, got %s", ended.Status)
	}
	if ended.WinnerID != "" {
		t.Errorf("expected empty WinnerID, got %q", ended.WinnerID)
	}
}

// ---------------------------------------------------------------------------
// Core: End Auction Reserve Not Met
// ---------------------------------------------------------------------------

func TestEndAuctionReserveNotMet(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine) // ReservePrice = 20
	startTestAuction(t, engine, auction.ID)
	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0) // below reserve

	ended, err := engine.EndAuction(auction.ID)
	if err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}
	if ended.Status != StatusEnded {
		t.Errorf("expected Status Ended, got %s", ended.Status)
	}
	if ended.WinnerID != "" {
		t.Errorf("expected empty WinnerID since reserve not met, got %q", ended.WinnerID)
	}
}

// ---------------------------------------------------------------------------
// Core: Cancel Pending Auction
// ---------------------------------------------------------------------------

func TestCancelPendingAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)

	if err := engine.CancelAuction(auction.ID); err != nil {
		t.Fatalf("CancelAuction failed: %v", err)
	}

	updated, _ := engine.GetAuction(auction.ID)
	if updated.Status != StatusCancelled {
		t.Errorf("expected Status Cancelled, got %s", updated.Status)
	}
}

// ---------------------------------------------------------------------------
// Core: Cancel Active Auction
// ---------------------------------------------------------------------------

func TestCancelActiveAuction(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	if err := engine.CancelAuction(auction.ID); err != nil {
		t.Fatalf("CancelAuction failed: %v", err)
	}

	updated, _ := engine.GetAuction(auction.ID)
	if updated.Status != StatusCancelled {
		t.Errorf("expected Status Cancelled, got %s", updated.Status)
	}
}

// ---------------------------------------------------------------------------
// Core: Invalid Transitions
// ---------------------------------------------------------------------------

func TestInvalidTransitions(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(engine *Engine) uuid.UUID
		action func(engine *Engine, id uuid.UUID) error
	}{
		{
			name: "start already started",
			setup: func(e *Engine) uuid.UUID {
				a := createTestAuction(t, e)
				startTestAuction(t, e, a.ID)
				return a.ID
			},
			action: func(e *Engine, id uuid.UUID) error { return e.StartAuction(id) },
		},
		{
			name: "end pending auction",
			setup: func(e *Engine) uuid.UUID {
				return createTestAuction(t, e).ID
			},
			action: func(e *Engine, id uuid.UUID) error { _, err := e.EndAuction(id); return err },
		},
		{
			name: "end ended auction",
			setup: func(e *Engine) uuid.UUID {
				a := createTestAuction(t, e)
				startTestAuction(t, e, a.ID)
				if _, err := e.EndAuction(a.ID); err != nil {
					t.Fatalf("EndAuction failed: %v", err)
				}
				return a.ID
			},
			action: func(e *Engine, id uuid.UUID) error { _, err := e.EndAuction(id); return err },
		},
		{
			name: "cancel ended auction",
			setup: func(e *Engine) uuid.UUID {
				a := createTestAuction(t, e)
				startTestAuction(t, e, a.ID)
				if _, err := e.EndAuction(a.ID); err != nil {
					t.Fatalf("EndAuction failed: %v", err)
				}
				return a.ID
			},
			action: func(e *Engine, id uuid.UUID) error { return e.CancelAuction(id) },
		},
		{
			name: "cancel cancelled auction",
			setup: func(e *Engine) uuid.UUID {
				a := createTestAuction(t, e)
				if err := e.CancelAuction(a.ID); err != nil {
					t.Fatalf("CancelAuction failed: %v", err)
				}
				return a.ID
			},
			action: func(e *Engine, id uuid.UUID) error { return e.CancelAuction(id) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewEngine()
			id := tt.setup(engine)
			err := tt.action(engine, id)
			if err != ErrInvalidTransition {
				t.Errorf("expected ErrInvalidTransition, got %v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Core: List / Filter Auctions
// ---------------------------------------------------------------------------

func TestListAuctionsByStatus(t *testing.T) {
	engine := NewEngine()

	createTestAuction(t, engine) // pending
	a2 := createTestAuction(t, engine)
	startTestAuction(t, engine, a2.ID) // active
	a3 := createTestAuction(t, engine)
	startTestAuction(t, engine, a3.ID)
	if _, err := engine.EndAuction(a3.ID); err != nil { // ended
		t.Fatalf("EndAuction failed: %v", err)
	}

	pending := StatusPending
	active := StatusActive
	ended := StatusEnded

	if got := len(engine.ListAuctions(AuctionFilter{Status: &pending})); got != 1 {
		t.Errorf("expected 1 pending auction, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{Status: &active})); got != 1 {
		t.Errorf("expected 1 active auction, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{Status: &ended})); got != 1 {
		t.Errorf("expected 1 ended auction, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{})); got != 3 {
		t.Errorf("expected 3 total auctions, got %d", got)
	}
}

func TestListAuctionsBySeller(t *testing.T) {
	engine := NewEngine()

	engine.CreateAuction(CreateAuctionRequest{
		SellerID:      "seller-a",
		Title:         "Item A",
		StartingPrice: 10.0,
		Duration:      1 * time.Hour,
	})
	engine.CreateAuction(CreateAuctionRequest{
		SellerID:      "seller-b",
		Title:         "Item B",
		StartingPrice: 10.0,
		Duration:      1 * time.Hour,
	})
	engine.CreateAuction(CreateAuctionRequest{
		SellerID:      "seller-a",
		Title:         "Item C",
		StartingPrice: 10.0,
		Duration:      1 * time.Hour,
	})

	sellerA := "seller-a"
	sellerB := "seller-b"

	if got := len(engine.ListAuctions(AuctionFilter{SellerID: &sellerA})); got != 2 {
		t.Errorf("expected 2 auctions for seller-a, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{SellerID: &sellerB})); got != 1 {
		t.Errorf("expected 1 auction for seller-b, got %d", got)
	}
}

func TestListAuctionsByBidder(t *testing.T) {
	engine := NewEngine()

	a1 := createTestAuction(t, engine)
	startTestAuction(t, engine, a1.ID)
	placeTestBid(t, engine, a1.ID, "bidder-x", 15.0)

	a2 := createTestAuction(t, engine)
	startTestAuction(t, engine, a2.ID)
	placeTestBid(t, engine, a2.ID, "bidder-y", 15.0)

	a3 := createTestAuction(t, engine)
	startTestAuction(t, engine, a3.ID)
	placeTestBid(t, engine, a3.ID, "bidder-x", 25.0)

	bidderX := "bidder-x"
	bidderY := "bidder-y"
	bidderZ := "bidder-z"

	if got := len(engine.ListAuctions(AuctionFilter{BidderID: &bidderX})); got != 2 {
		t.Errorf("expected 2 auctions for bidder-x, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{BidderID: &bidderY})); got != 1 {
		t.Errorf("expected 1 auction for bidder-y, got %d", got)
	}
	if got := len(engine.ListAuctions(AuctionFilter{BidderID: &bidderZ})); got != 0 {
		t.Errorf("expected 0 auctions for bidder-z, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// Core: Get Non-Existent Auction
// ---------------------------------------------------------------------------

func TestGetNonExistentAuction(t *testing.T) {
	engine := NewEngine()
	_, err := engine.GetAuction(uuid.New())
	if err != ErrAuctionNotFound {
		t.Errorf("expected ErrAuctionNotFound, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Core: Concurrent Bids
// ---------------------------------------------------------------------------

func TestConcurrentBids(t *testing.T) {
	engine := NewEngine()
	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	var wg sync.WaitGroup
	numBidders := 20

	for i := range numBidders {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			amount := float64(n+1) * 10.0
			_, err := engine.PlaceBid(auction.ID, "bidder-1", amount)
			if err != nil && err != ErrBidTooLow {
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}
	wg.Wait()

	updated, _ := engine.GetAuction(auction.ID)
	if updated.CurrentBid == nil {
		t.Fatal("expected CurrentBid to be set")
	}
	expectedHighest := float64(numBidders) * 10.0
	if updated.CurrentBid.Amount != expectedHighest {
		t.Errorf("expected highest bid %f, got %f", expectedHighest, updated.CurrentBid.Amount)
	}
}
