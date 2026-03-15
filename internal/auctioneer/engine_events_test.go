package auctioneer

import (
	"sync"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventAuctionCreated
// ---------------------------------------------------------------------------

func TestEventAuctionCreated(t *testing.T) {
	engine := NewEngine()
	var got Event
	engine.Subscribe(SubscriberFunc(func(e Event) {
		got = e
	}))

	auction, err := engine.CreateAuction(CreateAuctionRequest{
		SellerID:      "seller-1",
		Title:         "Item",
		StartingPrice: 10.0,
		Duration:      1 * time.Hour,
	})
	if err != nil {
		t.Fatalf("CreateAuction failed: %v", err)
	}

	if got.Type != EventAuctionCreated {
		t.Errorf("expected EventAuctionCreated, got %s", got.Type)
	}
	if got.AuctionID != auction.ID {
		t.Errorf("expected AuctionID %v, got %v", auction.ID, got.AuctionID)
	}
	if got.Timestamp.IsZero() {
		t.Error("expected non-zero Timestamp")
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventBidPlaced
// ---------------------------------------------------------------------------

func TestEventBidPlaced(t *testing.T) {
	engine := NewEngine()
	var events []Event
	var mu sync.Mutex
	engine.Subscribe(SubscriberFunc(func(e Event) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}))

	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)
	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	mu.Lock()
	last := events[len(events)-1]
	mu.Unlock()

	if last.Type != EventBidPlaced {
		t.Errorf("expected EventBidPlaced, got %s", last.Type)
	}
	if last.AuctionID != auction.ID {
		t.Errorf("expected AuctionID %v, got %v", auction.ID, last.AuctionID)
	}
	payload, ok := last.Payload.(*Bid)
	if !ok {
		t.Fatalf("expected Payload *Bid, got %T", last.Payload)
	}
	if payload.ID != bid.ID {
		t.Errorf("expected bid ID %v, got %v", bid.ID, payload.ID)
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventBidRetracted
// ---------------------------------------------------------------------------

func TestEventBidRetracted(t *testing.T) {
	engine := NewEngine()
	var events []Event
	var mu sync.Mutex
	engine.Subscribe(SubscriberFunc(func(e Event) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}))

	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)
	bid := placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	if err := engine.RetractBid(auction.ID, bid.ID, "bidder-1"); err != nil {
		t.Fatalf("RetractBid failed: %v", err)
	}

	mu.Lock()
	last := events[len(events)-1]
	mu.Unlock()

	if last.Type != EventBidRetracted {
		t.Errorf("expected EventBidRetracted, got %s", last.Type)
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventAuctionExtended
// ---------------------------------------------------------------------------

func TestEventAuctionExtended(t *testing.T) {
	engine := NewEngine()
	var events []Event
	var mu sync.Mutex
	engine.Subscribe(SubscriberFunc(func(e Event) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}))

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

	engine.mu.Lock()
	auction.EndsAt = time.Now().Add(5 * time.Minute)
	engine.mu.Unlock()

	placeTestBid(t, engine, auction.ID, "bidder-1", 15.0)

	mu.Lock()
	defer mu.Unlock()

	var gotExtended bool
	for _, e := range events {
		if e.Type == EventAuctionExtended {
			gotExtended = true
			payload, ok := e.Payload.(*ExtensionInfo)
			if !ok {
				t.Fatalf("expected Payload *ExtensionInfo, got %T", e.Payload)
			}
			if payload.ExtensionNumber != 1 {
				t.Errorf("expected ExtensionNumber 1, got %d", payload.ExtensionNumber)
			}
			if payload.NewEndsAt.Before(payload.PreviousEndsAt) {
				t.Error("NewEndsAt should be after PreviousEndsAt")
			}
		}
	}
	if !gotExtended {
		t.Error("expected EventAuctionExtended event")
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventAuctionEnded
// ---------------------------------------------------------------------------

func TestEventAuctionEnded(t *testing.T) {
	engine := NewEngine()
	var events []Event
	var mu sync.Mutex
	engine.Subscribe(SubscriberFunc(func(e Event) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}))

	auction := createTestAuction(t, engine)
	startTestAuction(t, engine, auction.ID)

	if _, err := engine.EndAuction(auction.ID); err != nil {
		t.Fatalf("EndAuction failed: %v", err)
	}

	mu.Lock()
	last := events[len(events)-1]
	mu.Unlock()

	if last.Type != EventAuctionEnded {
		t.Errorf("expected EventAuctionEnded, got %s", last.Type)
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Subscribe receives EventAuctionCancelled
// ---------------------------------------------------------------------------

func TestEventAuctionCancelled(t *testing.T) {
	engine := NewEngine()
	var events []Event
	var mu sync.Mutex
	engine.Subscribe(SubscriberFunc(func(e Event) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}))

	auction := createTestAuction(t, engine)

	if err := engine.CancelAuction(auction.ID); err != nil {
		t.Fatalf("CancelAuction failed: %v", err)
	}

	mu.Lock()
	last := events[len(events)-1]
	mu.Unlock()

	if last.Type != EventAuctionCancelled {
		t.Errorf("expected EventAuctionCancelled, got %s", last.Type)
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: Unsubscribe stops receiving events
// ---------------------------------------------------------------------------

func TestUnsubscribe(t *testing.T) {
	engine := NewEngine()
	var mu sync.Mutex
	count := 0
	sub := SubscriberFunc(func(e Event) {
		mu.Lock()
		count++
		mu.Unlock()
	})

	subID := engine.Subscribe(sub)
	createTestAuction(t, engine) // should increment

	engine.Unsubscribe(subID)
	createTestAuction(t, engine) // should NOT increment

	mu.Lock()
	if count != 1 {
		t.Errorf("expected 1 event after unsubscribe, got %d", count)
	}
	mu.Unlock()
}

// ---------------------------------------------------------------------------
// Event Hooks: Multiple subscribers all receive events
// ---------------------------------------------------------------------------

func TestMultipleSubscribers(t *testing.T) {
	engine := NewEngine()
	const numSubs = 5
	counts := make([]int, numSubs)
	var mu sync.Mutex
	for i := range numSubs {
		idx := i
		engine.Subscribe(SubscriberFunc(func(e Event) {
			mu.Lock()
			counts[idx]++
			mu.Unlock()
		}))
	}

	createTestAuction(t, engine)

	mu.Lock()
	defer mu.Unlock()
	for i, c := range counts {
		if c != 1 {
			t.Errorf("subscriber %d received %d events, expected 1", i, c)
		}
	}
}

// ---------------------------------------------------------------------------
// Event Hooks: SubscriberFunc adapter works
// ---------------------------------------------------------------------------

func TestSubscriberFuncAdapter(t *testing.T) {
	engine := NewEngine()
	called := false
	engine.Subscribe(SubscriberFunc(func(e Event) {
		called = true
	}))

	createTestAuction(t, engine)

	if !called {
		t.Error("expected SubscriberFunc to be called")
	}
}
