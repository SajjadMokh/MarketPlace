package cache

import (
	"context"
	"fmt"

	config "MarketPlace/config"
	"MarketPlace/logging"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var Client *redis.Client

func InitRedis() {
	cfg := config.App.Redis

	Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	Client.AddHook(logging.NewRedisHook(logging.GetLogger()))

	_, err := Client.Ping(ctx).Result()
	if err != nil {
		logging.GetLogger().Fatalw("failed to connect to Redis", "error", err)
		return
	}

	logging.GetLogger().Infow(
		"connected to Redis successfully",
		"addr",
		fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
	)
}
