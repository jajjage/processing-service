package redis

import (
	"context"
	"fmt"
	"time"

	"processing_service/config"
	"processing_service/infra/logger"

	"github.com/redis/go-redis/v9"
)

var _redisClient *redis.Client

func Connection() error {
	c := config.GetConfig()
	host := c.GetString("REDIS_HOST")
	port := c.GetInt("REDIS_PORT")
	password := c.GetString("REDIS_PASSWORD")
	db := c.GetInt("REDIS_DB")

	_redisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := _redisClient.Ping(ctx).Result(); err != nil {
		logger.Fatalf("Failed to connect to Redis: %v", err)
		return fmt.Errorf("failed to ping redis: %w", err)
	}

	logger.Infof("Redis connection established")

	return nil
}

func GetRedis() *redis.Client {
	return _redisClient
}

func CloseRedis() {
	if _redisClient != nil {
		_ = _redisClient.Close()
	}
}
