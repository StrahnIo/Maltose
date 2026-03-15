package auctioneer

import (
	"time"

	"github.com/google/uuid"
)

// EventType categorises the kind of event that occurred.
type EventType string

const (
	EventAuctionCreated   EventType = "auction.created"
	EventAuctionStarted   EventType = "auction.started"
	EventBidPlaced        EventType = "bid.placed"
	EventBidRetracted     EventType = "bid.retracted"
	EventAuctionExtended  EventType = "auction.extended"
	EventAuctionEnded     EventType = "auction.ended"
	EventAuctionCancelled EventType = "auction.cancelled"
)

// Event represents a domain event emitted by the engine.
type Event struct {
	// Type indicates what happened.
	Type EventType `json:"type"`

	// AuctionID is the auction this event relates to.
	AuctionID uuid.UUID `json:"auction_id"`

	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`

	// Payload carries type-specific data. Callers should type-assert
	// based on EventType:
	//   EventBidPlaced       → *Bid
	//   EventBidRetracted    → *Bid
	//   EventAuctionExtended → *ExtensionInfo
	//   Others               → nil
	Payload any `json:"payload,omitempty"`
}

// ExtensionInfo contains details about an auction time extension.
type ExtensionInfo struct {
	// PreviousEndsAt is the auction's EndsAt before the extension.
	PreviousEndsAt time.Time `json:"previous_ends_at"`

	// NewEndsAt is the auction's EndsAt after the extension.
	NewEndsAt time.Time `json:"new_ends_at"`

	// ExtensionNumber indicates which extension this is (1-based).
	ExtensionNumber int `json:"extension_number"`
}

// Subscriber is the interface consumers implement to receive auction events.
type Subscriber interface {
	// OnEvent is called synchronously for each event emitted by the engine.
	// Implementations MUST NOT block — if they need to perform slow work
	// they should dispatch to a goroutine themselves.
	OnEvent(event Event)
}

// SubscriberFunc is a function adapter that implements Subscriber.
type SubscriberFunc func(event Event)

// OnEvent implements Subscriber.
func (f SubscriberFunc) OnEvent(event Event) {
	f(event)
}

// subscriptionID is an internal identifier for tracking subscribers.
// It is used instead of comparing Subscriber interface values directly,
// which would panic on function-adapter types like SubscriberFunc.
type subscriptionID uint64

// subscription pairs a subscriptionID with a Subscriber for internal
// subscriber management in the Engine.
type subscription struct {
	id  subscriptionID
	sub Subscriber
}
