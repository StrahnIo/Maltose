package auctioneer

import (
	"time"

	"github.com/google/uuid"
)

// Status represents the lifecycle state of an auction.
type Status string

const (
	StatusPending   Status = "pending"
	StatusActive    Status = "active"
	StatusEnded     Status = "ended"
	StatusCancelled Status = "cancelled"
)

// AuctionConfig holds configurable parameters for an auction, including
// soft-close extension behaviour.
type AuctionConfig struct {
	// ExtensionWindow is the duration before EndsAt within which a new bid
	// triggers an extension. A value of 0 disables soft-close extensions.
	ExtensionWindow time.Duration

	// ExtensionDuration is the amount of time added to EndsAt each time
	// an extension is triggered.
	ExtensionDuration time.Duration

	// MaxExtensions is the maximum number of times the auction can be
	// extended. 0 means unlimited.
	MaxExtensions int
}

// Auction represents a single auction with its full state and bid history.
type Auction struct {
	// ID is the unique identifier for this auction.
	ID uuid.UUID `json:"id"`

	// SellerID identifies the creator of the auction.
	SellerID string `json:"seller_id"`

	// Title is a short name for the item being auctioned.
	Title string `json:"title"`

	// Description is a longer description of the item.
	Description string `json:"description"`

	// StartingPrice is the minimum acceptable opening bid.
	StartingPrice float64 `json:"starting_price"`

	// ReservePrice is the hidden minimum price. If the final bid does not
	// meet this threshold, the auction ends without a winner. 0 means no
	// reserve.
	ReservePrice float64 `json:"reserve_price"`

	// CurrentBid points to the current highest (winning) bid, or nil if
	// no bids have been placed.
	CurrentBid *Bid `json:"current_bid,omitempty"`

	// BidHistory contains all bids placed on this auction in chronological
	// order, including retracted bids.
	BidHistory []*Bid `json:"bid_history"`

	// Status is the current lifecycle state.
	Status Status `json:"status"`

	// Config holds extension-related settings.
	Config AuctionConfig `json:"config"`

	// ExtensionCount tracks how many times this auction has been extended.
	ExtensionCount int `json:"extension_count"`

	// CreatedAt is when the auction was created.
	CreatedAt time.Time `json:"created_at"`

	// StartedAt is when the auction transitioned to Active, or nil if
	// still Pending.
	StartedAt *time.Time `json:"started_at,omitempty"`

	// EndsAt is the deadline for bids. This may shift due to extensions.
	EndsAt time.Time `json:"ends_at"`

	// WinnerID is set when the auction ends and a winning bidder exists.
	WinnerID string `json:"winner_id,omitempty"`
}

// NewAuction creates a new Auction in the Pending state with the given
// parameters. It generates a UUID and sets CreatedAt to the current time.
func NewAuction(sellerID, title, description string, startingPrice, reservePrice float64, duration time.Duration, config AuctionConfig) *Auction {
	now := time.Now()
	return &Auction{
		ID:            uuid.New(),
		SellerID:      sellerID,
		Title:         title,
		Description:   description,
		StartingPrice: startingPrice,
		ReservePrice:  reservePrice,
		Status:        StatusPending,
		Config:        config,
		CreatedAt:     now,
		EndsAt:        now.Add(duration),
	}
}

// IsOpen returns true when the auction is Active and the deadline has not
// yet passed.
func (a *Auction) IsOpen() bool {
	return a.Status == StatusActive && time.Now().Before(a.EndsAt)
}

// Start transitions the auction from Pending to Active. It returns
// ErrInvalidTransition if the auction is not in the Pending state.
func (a *Auction) Start() error {
	if a.Status != StatusPending {
		return ErrInvalidTransition
	}
	now := time.Now()
	a.Status = StatusActive
	a.StartedAt = &now
	return nil
}

// End transitions the auction from Active to Ended. It determines the
// winner based on the current highest bid and reserve price. Returns
// ErrInvalidTransition if the auction is not Active.
func (a *Auction) End() error {
	if a.Status != StatusActive {
		return ErrInvalidTransition
	}
	a.Status = StatusEnded
	a.resolveWinner()
	return nil
}

// Cancel transitions the auction from Pending or Active to Cancelled.
// Returns ErrInvalidTransition if the auction has already ended or been
// cancelled.
func (a *Auction) Cancel() error {
	if a.Status == StatusEnded || a.Status == StatusCancelled {
		return ErrInvalidTransition
	}
	a.Status = StatusCancelled
	return nil
}

// PlaceBid attempts to place a bid on the auction. It validates the bid
// against the auction's rules and, if successful, records it. The boolean
// return indicates whether the bid triggered a soft-close extension.
func (a *Auction) PlaceBid(bid *Bid) (bool, error) {
	if !a.IsOpen() {
		return false, ErrAuctionNotOpen
	}
	if bid.BidderID == a.SellerID {
		return false, ErrSelfBid
	}
	if bid.Amount < a.StartingPrice {
		return false, ErrBidBelowStarting
	}
	if a.CurrentBid != nil && bid.Amount <= a.CurrentBid.Amount {
		return false, ErrBidTooLow
	}

	bid.ID = uuid.New()
	bid.AuctionID = a.ID
	bid.PlacedAt = time.Now()

	a.CurrentBid = bid
	a.BidHistory = append(a.BidHistory, bid)

	// Check whether this bid triggers a soft-close extension.
	extended := a.maybeExtend()
	return extended, nil
}

// RetractBid retracts the specified bid. Only the current highest bid can
// be retracted, and only by the bidder who placed it. On retraction the
// CurrentBid rolls back to the previous non-retracted highest bid.
func (a *Auction) RetractBid(bidID uuid.UUID, bidderID string) error {
	if a.Status != StatusActive {
		return ErrAuctionNotOpen
	}

	// Locate the bid in history.
	var target *Bid
	for _, b := range a.BidHistory {
		if b.ID == bidID {
			target = b
			break
		}
	}
	if target == nil {
		return ErrBidNotFound
	}
	if target.BidderID != bidderID {
		return ErrNotBidOwner
	}
	if a.CurrentBid == nil || a.CurrentBid.ID != bidID {
		return ErrNotHighestBid
	}

	target.Retracted = true
	a.CurrentBid = a.findHighestNonRetractedBid()
	return nil
}

// maybeExtend checks whether the auction's soft-close extension window
// has been triggered and, if so, extends the deadline. It returns true
// if an extension was applied.
func (a *Auction) maybeExtend() bool {
	cfg := a.Config
	if cfg.ExtensionWindow <= 0 || cfg.ExtensionDuration <= 0 {
		return false
	}
	if cfg.MaxExtensions > 0 && a.ExtensionCount >= cfg.MaxExtensions {
		return false
	}

	now := time.Now()
	windowStart := a.EndsAt.Add(-cfg.ExtensionWindow)
	if now.Before(windowStart) {
		return false
	}

	a.EndsAt = a.EndsAt.Add(cfg.ExtensionDuration)
	a.ExtensionCount++
	return true
}

// resolveWinner sets WinnerID based on the current highest bid and
// reserve price.
func (a *Auction) resolveWinner() {
	if a.CurrentBid == nil {
		return
	}
	if a.ReservePrice > 0 && a.CurrentBid.Amount < a.ReservePrice {
		return
	}
	a.WinnerID = a.CurrentBid.BidderID
}

// findHighestNonRetractedBid scans the bid history and returns the
// highest non-retracted bid, or nil if none exist.
func (a *Auction) findHighestNonRetractedBid() *Bid {
	var highest *Bid
	for _, b := range a.BidHistory {
		if b.Retracted {
			continue
		}
		if highest == nil || b.Amount > highest.Amount {
			highest = b
		}
	}
	return highest
}
