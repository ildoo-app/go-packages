package events

import (
	"context"

	"google.golang.org/protobuf/proto"
)

// HeaderMerchantID is set on published messages when MerchantID is present.
const HeaderMerchantID = "Ildoo-Merchant-Id"

// HeaderStoreID is set on published messages when StoreID is present.
const HeaderStoreID = "Ildoo-Store-Id"

// Message is the domain payload plus metadata used to build events.v1.Event.
type Message struct {
	// EventType is the subject without merchant/entity ids, for example "orders.order.placed".
	EventType string
	EntityID  string
	// MerchantID is inserted after the domain in the subject when set.
	// Empty only for platform-level events.
	MerchantID string
	StoreID    string
	// ActorType defaults to SYSTEM when empty.
	ActorType     string
	ActorID       string
	TraceID       string
	SchemaVersion int32
	Payload       proto.Message
}

// Publisher publishes domain events wrapped in the shared Event envelope.
type Publisher interface {
	Publish(ctx context.Context, msg Message) error
}
