package infra

import (
	"context"
	"fmt"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/redis/go-redis/v9"
)

func NewRedis(c config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr: c.Addr, Password: c.Password, DB: c.DB,
		DialTimeout: c.Timeout, ReadTimeout: c.Timeout, WriteTimeout: c.Timeout,
		ContextTimeoutEnabled: true, MaxRetries: -1,
	})
	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect redis at %s: %w", c.Addr, err)
	}
	return client, nil
}
