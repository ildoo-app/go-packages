package events

import (
	"context"
	"errors"
	"fmt"
	"sync"

	eventsv1 "buf.build/gen/go/ildoo/contracts/protocolbuffers/go/events/v1"
	"github.com/ildoo-app/go-packages/logger"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/proto"
)

// ErrPoison marks a message that should be terminated rather than redelivered.
var ErrPoison = errors.New("events: poison message")

// Handler processes a decoded events.v1.Event. Return nil to ack; non-nil to nak
// for redelivery. Poison messages (decode failures) are terminated by the consumer.
type Handler func(ctx context.Context, event *eventsv1.Event) error

// ConsumerConfig binds to a durable JetStream consumer managed outside the service
// (compose/nats, NACK CRDs, etc.). Filter subject and ack policy live on that durable.
type ConsumerConfig struct {
	// Stream is the JetStream stream name, for example "MERCHANTS".
	Stream string
	// Durable is the durable consumer name (no dots). Example: "identity-service-merchant-created".
	Durable string
}

// Consumer is a lifecycle.Component that runs a durable JetStream consumer.
type Consumer interface {
	Start() error
}

type consumer struct {
	log     logger.Logger
	handler Handler
	cc      jetstream.ConsumeContext

	stopOnce sync.Once
}

// NewConsumer looks up an existing durable consumer and starts pulling messages.
// The returned cleanup stops the subscription; call it from Wire teardown.
func NewConsumer(
	js jetstream.JetStream,
	cfg ConsumerConfig,
	handler Handler,
	log logger.Logger,
) (Consumer, func(), error) {
	if js == nil {
		return nil, nil, fmt.Errorf("events: jetstream is nil")
	}
	if handler == nil {
		return nil, nil, fmt.Errorf("events: handler is nil")
	}
	if log == nil {
		return nil, nil, fmt.Errorf("events: logger is nil")
	}
	if cfg.Stream == "" {
		return nil, nil, fmt.Errorf("events: stream is required")
	}
	if cfg.Durable == "" {
		return nil, nil, fmt.Errorf("events: durable is required")
	}

	cons, err := js.Consumer(context.Background(), cfg.Stream, cfg.Durable)
	if err != nil {
		return nil, nil, fmt.Errorf("events: lookup consumer %s on %s: %w", cfg.Durable, cfg.Stream, err)
	}

	c := &consumer{log: log, handler: handler}
	cc, err := cons.Consume(c.onMsg)
	if err != nil {
		return nil, nil, fmt.Errorf("events: consume %s: %w", cfg.Durable, err)
	}
	c.cc = cc

	return c, func() {
		c.stopOnce.Do(func() {
			c.log.Info("Stopping event consumer", "durable", cfg.Durable, "stream", cfg.Stream)
			cc.Stop()
		})
	}, nil
}

func (c *consumer) Start() error {
	<-c.cc.Closed()
	return nil
}

func (c *consumer) onMsg(msg jetstream.Msg) {
	ctx := context.Background()

	var event eventsv1.Event
	if err := proto.Unmarshal(msg.Data(), &event); err != nil {
		c.log.ErrorContext(ctx, "discard malformed event envelope", "error", err, "subject", msg.Subject())
		if termErr := msg.TermWithReason("malformed event envelope"); termErr != nil {
			c.log.ErrorContext(ctx, "term malformed event", "error", termErr)
		}
		return
	}

	if err := c.handler(ctx, &event); err != nil {
		c.log.ErrorContext(ctx, "event handler failed",
			"error", err,
			"event_id", event.GetEventId(),
			"event_type", event.GetEventType(),
			"subject", msg.Subject(),
		)
		if errors.Is(err, ErrPoison) {
			if termErr := msg.TermWithReason(err.Error()); termErr != nil {
				c.log.ErrorContext(ctx, "term poison event", "error", termErr, "event_id", event.GetEventId())
			}
			return
		}
		if nakErr := msg.Nak(); nakErr != nil {
			c.log.ErrorContext(ctx, "nak event", "error", nakErr, "event_id", event.GetEventId())
		}
		return
	}

	if err := msg.Ack(); err != nil {
		c.log.ErrorContext(ctx, "ack event", "error", err, "event_id", event.GetEventId())
	}
}
