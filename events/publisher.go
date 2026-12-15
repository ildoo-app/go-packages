package events

import (
	"context"
	"fmt"

	eventsv1 "buf.build/gen/go/ildoo/contracts/protocolbuffers/go/events/v1"
	"github.com/ildoo-app/go-packages/idgen"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const defaultActorType = "SYSTEM"

type publisher struct {
	js  jetstream.JetStream
	ids idgen.Generator
}

// New builds a JetStream Publisher that wraps payloads in events.v1.Event.
func New(conn *nats.Conn, ids idgen.Generator) (Publisher, error) {
	if conn == nil {
		return nil, fmt.Errorf("events: nats conn is nil")
	}
	if ids == nil {
		return nil, fmt.Errorf("events: id generator is nil")
	}

	js, err := jetstream.New(conn)
	if err != nil {
		return nil, fmt.Errorf("create jetstream context: %w", err)
	}

	return &publisher{js: js, ids: ids}, nil
}

func (p *publisher) Publish(ctx context.Context, msg Message) error {
	if msg.EventType == "" {
		return fmt.Errorf("events: event type is required")
	}
	if msg.Payload == nil {
		return fmt.Errorf("events: payload is required")
	}

	subject, err := subjectFromEventType(msg.EventType, msg.EntityID, msg.MerchantID)
	if err != nil {
		return fmt.Errorf("events: build subject: %w", err)
	}

	payload, err := anypb.New(msg.Payload)
	if err != nil {
		return fmt.Errorf("events: pack payload: %w", err)
	}

	eventID := p.ids.NewV7().String()
	actorType := msg.ActorType
	if actorType == "" {
		actorType = defaultActorType
	}

	event := &eventsv1.Event{
		EventId:       eventID,
		EventType:     msg.EventType,
		EntityId:      msg.EntityID,
		MerchantId:    msg.MerchantID,
		StoreId:       msg.StoreID,
		OccurredAt:    timestamppb.Now(),
		ActorType:     actorType,
		ActorId:       msg.ActorID,
		TraceId:       msg.TraceID,
		SchemaVersion: msg.SchemaVersion,
		Payload:       payload,
	}

	data, err := proto.Marshal(event)
	if err != nil {
		return fmt.Errorf("events: marshal envelope: %w", err)
	}

	header := nats.Header{}
	if msg.MerchantID != "" {
		header.Set(HeaderMerchantID, msg.MerchantID)
	}
	if msg.StoreID != "" {
		header.Set(HeaderStoreID, msg.StoreID)
	}

	natsMsg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  header,
	}
	if _, err := p.js.PublishMsg(ctx, natsMsg, jetstream.WithMsgID(eventID)); err != nil {
		return fmt.Errorf("events: publish %s: %w", msg.EventType, err)
	}

	return nil
}
