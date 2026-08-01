package config

import(
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)
var(
	RedisClient *redis.Client
	RedisCtx= context.Background()
)

func ConnectRedis(cfg *Config) error {
	RedisClient=redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB: cfg.Redis.DB,
	})
	_, err:=RedisClient.Ping(RedisCtx).Result()
	if err!=nil {
		return fmt.Errorf("failed to connect Redis: %w", err)
	}
	fmt.Println("Connected to Redis")
	return nil
}
