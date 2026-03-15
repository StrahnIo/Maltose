package auctioneer

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// CreateAuctionRequest contains the parameters needed to create a new auction.
type CreateAuctionRequest struct {
	// SellerID identifies the creator of the auction.
	SellerID string

	// Title is a short name for the item being auctioned.
	Title string

	// Description is a longer description of the item.
	Description string

	// StartingPrice is the minimum acceptable opening bid.
	StartingPrice float64

	// ReservePrice is the hidden minimum price. 0 means no reserve.
	ReservePrice float64

	// Duration is how long the auction runs once started.
	Duration time.Duration

	// ExtensionWindow is the duration before EndsAt within which a new bid
	// triggers an extension. 0 disables soft-close extensions.
	ExtensionWindow time.Duration

	// ExtensionDuration is the amount of time added to EndsAt per extension.
	ExtensionDuration time.Duration

	// MaxExtensions is the maximum number of extensions. 0 means unlimited.
	MaxExtensions int
}

// AuctionFilter provides optional filter criteria for listing auctions.
// Nil fields are ignored (no filtering on that dimension).
type AuctionFilter struct {
	// Status restricts results to auctions with this status.
	Status *Status

	// SellerID restricts results to auctions created by this seller.
	SellerID *string

	// BidderID restricts results to auctions where this bidder has placed
	// at least one bid.
	BidderID *string
}

// Engine is the central auction coordinator. It manages all auctions in
// memory and is safe for concurrent use.
type Engine struct {
	mu            sync.RWMutex
	auctions      map[uuid.UUID]*Auction
	nextSubID     subscriptionID
	subscriptions []subscription
}

// NewEngine creates a new empty Engine.
func NewEngine() *Engine {
	return &Engine{
		auctions: make(map[uuid.UUID]*Auction),
	}
}

// CreateAuction creates a new auction in the Pending state and emits an
// EventAuctionCreated event.
func (e *Engine) CreateAuction(req CreateAuctionRequest) (*Auction, error) {
	cfg := AuctionConfig{
		ExtensionWindow:   req.ExtensionWindow,
		ExtensionDuration: req.ExtensionDuration,
		MaxExtensions:     req.MaxExtensions,
	}
	auction := NewAuction(
		req.SellerID,
		req.Title,
		req.Description,
		req.StartingPrice,
		req.ReservePrice,
		req.Duration,
		cfg,
	)

	e.mu.Lock()
	e.auctions[auction.ID] = auction
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventAuctionCreated,
		AuctionID: auction.ID,
		Timestamp: time.Now(),
	})

	return auction, nil
}

// StartAuction transitions an auction from Pending to Active and emits an
// EventAuctionStarted event.
func (e *Engine) StartAuction(id uuid.UUID) error {
	e.mu.Lock()
	auction, err := e.getAuctionLocked(id)
	if err != nil {
		e.mu.Unlock()
		return err
	}
	if err := auction.Start(); err != nil {
		e.mu.Unlock()
		return err
	}
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventAuctionStarted,
		AuctionID: id,
		Timestamp: time.Now(),
	})
	return nil
}

// PlaceBid places a bid on the specified auction. It returns the created
// Bid on success. If the bid triggers a soft-close extension, an
// EventAuctionExtended event is also emitted.
func (e *Engine) PlaceBid(auctionID uuid.UUID, bidderID string, amount float64) (*Bid, error) {
	e.mu.Lock()

	auction, err := e.getAuctionLocked(auctionID)
	if err != nil {
		e.mu.Unlock()
		return nil, err
	}

	bid := &Bid{
		BidderID: bidderID,
		Amount:   amount,
	}

	extended, err := auction.PlaceBid(bid)
	if err != nil {
		e.mu.Unlock()
		return nil, err
	}

	// Capture extension info before releasing the lock.
	var extInfo *ExtensionInfo
	if extended {
		extInfo = &ExtensionInfo{
			PreviousEndsAt:  auction.EndsAt.Add(-auction.Config.ExtensionDuration),
			NewEndsAt:       auction.EndsAt,
			ExtensionNumber: auction.ExtensionCount,
		}
	}
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventBidPlaced,
		AuctionID: auctionID,
		Timestamp: time.Now(),
		Payload:   bid,
	})

	if extended {
		e.emit(Event{
			Type:      EventAuctionExtended,
			AuctionID: auctionID,
			Timestamp: time.Now(),
			Payload:   extInfo,
		})
	}

	return bid, nil
}

// RetractBid retracts the current highest bid on an auction. Only the
// bidder who placed the bid can retract it. Emits EventBidRetracted.
func (e *Engine) RetractBid(auctionID, bidID uuid.UUID, bidderID string) error {
	e.mu.Lock()

	auction, err := e.getAuctionLocked(auctionID)
	if err != nil {
		e.mu.Unlock()
		return err
	}

	if err := auction.RetractBid(bidID, bidderID); err != nil {
		e.mu.Unlock()
		return err
	}
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventBidRetracted,
		AuctionID: auctionID,
		Timestamp: time.Now(),
		Payload: &Bid{
			ID: bidID,
		},
	})
	return nil
}

// EndAuction transitions an auction from Active to Ended, determines the
// winner, and emits EventAuctionEnded.
func (e *Engine) EndAuction(auctionID uuid.UUID) (*Auction, error) {
	e.mu.Lock()

	auction, err := e.getAuctionLocked(auctionID)
	if err != nil {
		e.mu.Unlock()
		return nil, err
	}

	if err := auction.End(); err != nil {
		e.mu.Unlock()
		return nil, err
	}
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventAuctionEnded,
		AuctionID: auctionID,
		Timestamp: time.Now(),
	})
	return auction, nil
}

// CancelAuction transitions an auction to Cancelled and emits
// EventAuctionCancelled.
func (e *Engine) CancelAuction(auctionID uuid.UUID) error {
	e.mu.Lock()

	auction, err := e.getAuctionLocked(auctionID)
	if err != nil {
		e.mu.Unlock()
		return err
	}

	if err := auction.Cancel(); err != nil {
		e.mu.Unlock()
		return err
	}
	e.mu.Unlock()

	e.emit(Event{
		Type:      EventAuctionCancelled,
		AuctionID: auctionID,
		Timestamp: time.Now(),
	})
	return nil
}

// GetAuction returns a copy of the auction for the given ID, or
// ErrAuctionNotFound.
func (e *Engine) GetAuction(id uuid.UUID) (*Auction, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return e.getAuctionLocked(id)
}

// ListAuctions returns all auctions matching the provided filter. A zero-
// value AuctionFilter returns all auctions.
func (e *Engine) ListAuctions(filter AuctionFilter) []*Auction {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var result []*Auction
	for _, a := range e.auctions {
		if filter.Status != nil && a.Status != *filter.Status {
			continue
		}
		if filter.SellerID != nil && a.SellerID != *filter.SellerID {
			continue
		}
		if filter.BidderID != nil {
			found := false
			for _, b := range a.BidHistory {
				if b.BidderID == *filter.BidderID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		result = append(result, a)
	}
	return result
}

// AuctionCount returns the total number of auctions tracked by the engine.
func (e *Engine) AuctionCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.auctions)
}

// Subscribe registers a subscriber to receive all future events.
// Returns an ID that can be passed to Unsubscribe.
func (e *Engine) Subscribe(sub Subscriber) subscriptionID {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.nextSubID++
	id := e.nextSubID
	e.subscriptions = append(e.subscriptions, subscription{id: id, sub: sub})
	return id
}

// Unsubscribe removes a subscriber by its subscription ID.
func (e *Engine) Unsubscribe(id subscriptionID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, s := range e.subscriptions {
		if s.id == id {
			e.subscriptions = append(e.subscriptions[:i], e.subscriptions[i+1:]...)
			return
		}
	}
}

// getAuctionLocked returns the auction for the given ID. The caller must
// hold at least a read lock on e.mu.
func (e *Engine) getAuctionLocked(id uuid.UUID) (*Auction, error) {
	a, ok := e.auctions[id]
	if !ok {
		return nil, ErrAuctionNotFound
	}
	return a, nil
}

// emit fans out an event to all registered subscribers synchronously.
// The caller must NOT hold e.mu when calling emit to avoid deadlocks
// if a subscriber calls back into the engine.
func (e *Engine) emit(event Event) {
	e.mu.RLock()
	subs := make([]Subscriber, len(e.subscriptions))
	for i, s := range e.subscriptions {
		subs[i] = s.sub
	}
	e.mu.RUnlock()

	for _, sub := range subs {
		sub.OnEvent(event)
	}
}
