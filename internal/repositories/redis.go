package repositories

import (
	"context"
	"fmt"

	"otp-auth-service/config"

	"github.com/go-redis/redis/v8"
)

func InitRedis(cfg *config.Config) (*redis.Client, error) {
	addr := cfg.RedisAddr
	if addr == "" && cfg.RedisHost != "" && cfg.RedisPort != "" {
		addr = fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	}
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.RedisPassword,
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return rdb, nil
}
