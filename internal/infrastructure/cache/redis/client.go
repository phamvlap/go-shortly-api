package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func constructRedisURL(addr string, password string, db int, username string, tlsEnabled bool) string {
	protocol := "redis"
	if tlsEnabled {
		protocol = "rediss"
	}
	return protocol + "://" + username + ":" + password + "@" + addr + "/" + fmt.Sprintf("%d", db)
}

func NewClient(addr string, password string, db int, username string, tlsEnabled bool) (*redis.Client, error) {
	redisURL := constructRedisURL(addr, password, db, username, tlsEnabled)
	options, err := redis.ParseURL(redisURL)

	if err != nil {
		return nil, err
	}

	options.PoolSize = 20
	options.MinIdleConns = 5
	options.ReadTimeout = 5 * time.Second
	options.WriteTimeout = 5 * time.Second

	client := redis.NewClient(options)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}
