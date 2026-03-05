// Package auctioneer provides an in-memory auction engine supporting
// full lifecycle management, bidding, retractions, soft-close extensions,
// and event hooks for external integration.
package auctioneer

import "errors"

var (
	// ErrAuctionNotFound is returned when an auction ID does not exist.
	ErrAuctionNotFound = errors.New("auction not found")

	// ErrAuctionNotOpen is returned when attempting to bid on an auction
	// that is not in the Active state.
	ErrAuctionNotOpen = errors.New("auction is not open for bids")

	// ErrAuctionEnded is returned when attempting to modify an auction
	// that has already ended.
	ErrAuctionEnded = errors.New("auction has already ended")

	// ErrBidTooLow is returned when a bid does not exceed the current
	// highest bid.
	ErrBidTooLow = errors.New("bid is below current highest bid")

	// ErrBidBelowStarting is returned when a bid is below the auction's
	// starting price.
	ErrBidBelowStarting = errors.New("bid is below starting price")

	// ErrInvalidTransition is returned when attempting an illegal status
	// transition (e.g., ending a Pending auction).
	ErrInvalidTransition = errors.New("invalid status transition")

	// ErrSelfBid is returned when the seller attempts to bid on their
	// own auction.
	ErrSelfBid = errors.New("seller cannot bid on their own auction")

	// ErrBidNotFound is returned when a bid ID does not exist in the
	// auction's history.
	ErrBidNotFound = errors.New("bid not found")

	// ErrNotHighestBid is returned when attempting to retract a bid that
	// is not the current highest bid.
	ErrNotHighestBid = errors.New("only the current highest bid can be retracted")

	// ErrNotBidOwner is returned when a bidder attempts to retract a bid
	// that belongs to another bidder.
	ErrNotBidOwner = errors.New("only the bidder who placed the bid can retract it")

	// ErrMaxExtensionsReached is returned when a bid would trigger an
	// extension but the auction has already reached its maximum number
	// of extensions.
	ErrMaxExtensionsReached = errors.New("maximum number of extensions reached")
)
