package di

import (
	"fmt"
	"time"

	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/logger"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const natsDrainTimeout = 5 * time.Second

var NATSProvider = wire.NewSet(
	NewJetStream,
)

func NewJetStream(cfg config.NATS, log logger.Logger) (jetstream.JetStream, func(), error) {
	done := make(chan struct{})
	conn, err := nats.Connect(
		cfg.URL,
		nats.UserInfo(cfg.User, cfg.Password),
		nats.DrainTimeout(natsDrainTimeout),
		nats.ClosedHandler(func(*nats.Conn) {
			close(done)
		}),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to nats: %w", err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("create jetstream context: %w", err)
	}

	return js, func() {
		log.Info("Draining nats connection...")
		if err := conn.Drain(); err != nil {
			log.Error("drain nats connection", "error", err)
			conn.Close()
			return
		}
		select {
		case <-done:
		case <-time.After(natsDrainTimeout + time.Second):
			log.Warn("nats drain timed out, forcing close")
			conn.Close()
		}
	}, nil
}
