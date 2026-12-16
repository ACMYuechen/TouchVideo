// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"context"
	"errors"
	"fmt"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/infra"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	db, err := infra.NewMySQL(c.MySQL)
	if err != nil {
		return nil, err
	}
	cache, err := infra.NewRedis(c.Redis)
	if err != nil {
		pool, _ := db.DB()
		_ = pool.Close()
		return nil, err
	}
	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  cache,
	}, nil
}

func (s *ServiceContext) Ready(ctx context.Context) error {
	pool, err := s.DB.DB()
	if err != nil {
		return fmt.Errorf("mysql pool: %w", err)
	}
	var failures []error
	if err := pool.PingContext(ctx); err != nil {
		failures = append(failures, fmt.Errorf("mysql ping: %w", err))
	}
	if err := s.Redis.Ping(ctx).Err(); err != nil {
		failures = append(failures, fmt.Errorf("redis ping: %w", err))
	}
	return errors.Join(failures...)
}

func (s *ServiceContext) Close() error {
	pool, err := s.DB.DB()
	if err != nil {
		return errors.Join(err, s.Redis.Close())
	}
	return errors.Join(pool.Close(), s.Redis.Close())
}
