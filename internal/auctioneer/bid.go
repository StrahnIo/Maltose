package auctioneer

import (
	"time"

	"github.com/google/uuid"
)

// Bid represents a single bid placed on an auction.
type Bid struct {
	// ID is the unique identifier for this bid.
	ID uuid.UUID `json:"id"`

	// AuctionID is the identifier of the auction this bid belongs to.
	AuctionID uuid.UUID `json:"auction_id"`

	// BidderID identifies who placed the bid.
	BidderID string `json:"bidder_id"`

	// Amount is the bid value.
	Amount float64 `json:"amount"`

	// PlacedAt is the timestamp when the bid was placed.
	PlacedAt time.Time `json:"placed_at"`

	// Retracted indicates whether this bid has been retracted.
	// Bids are soft-deleted to preserve the audit trail.
	Retracted bool `json:"retracted"`
}

// NewBid creates a new Bid with a generated UUID and the current timestamp.
func NewBid(auctionID uuid.UUID, bidderID string, amount float64) *Bid {
	return &Bid{
		ID:        uuid.New(),
		AuctionID: auctionID,
		BidderID:  bidderID,
		Amount:    amount,
		PlacedAt:  time.Now(),
	}
}
