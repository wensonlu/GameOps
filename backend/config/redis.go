package config

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

func InitRedis(cfg RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	log.Println("redis connected")
	return client, nil
}
