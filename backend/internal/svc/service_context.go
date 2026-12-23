// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"context"
	"errors"
	"fmt"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/infra"
	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	videomodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB
	Redis   *redis.Client
	Account *account.CommonLogic
	Video   *video.CommonLogic
	Session rest.Middleware
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	return NewWithSender(c, infra.SMTP{Config: c.Mail})
}

func NewWithSender(c config.Config, sender account.Sender) (*ServiceContext, error) {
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
	s := &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  cache,
	}
	s.Account, err = account.NewCommonLogic(accountmodel.NewUsersModel(db), cache, sender, c)
	if err != nil {
		_ = s.Close()
		return nil, err
	}
	s.Video = video.NewCommonLogic(videomodel.NewUploadsModel(db), videomodel.NewVideosModel(db), s.Account, c.UploadDir)
	s.Session = middleware.NewSessionMiddleware(s.Account.Authenticate).Handle
	return s, nil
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
