package di

import (
	"fmt"

	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/config"
	"github.com/ildoo-app/go-packages/lifecycle"
	"github.com/ildoo-app/go-packages/logger"
	"github.com/ildoo-app/go-packages/redis"
)

var RedisProvider = wire.NewSet(
	NewRedisConfig,
	NewRedisClient,
	wire.Bind(new(redis.RedisClient), new(*redis.Client)),
)

func NewRedisConfig(cfg config.Redis) *redis.Config {
	return &redis.Config{
		Host:     cfg.Host,
		Port:     uint16(cfg.Port),
		Password: cfg.Password,
	}
}

func NewRedisClient(boot lifecycle.BootContext, cfg *redis.Config, log logger.Logger) (*redis.Client, func(), error) {
	client, err := redis.New(boot.Context(), cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	return client, func() {
		log.Info("Closing redis client...")
		if err := client.Close(); err != nil {
			log.Error("close redis client", "error", err)
		}
	}, nil
}
