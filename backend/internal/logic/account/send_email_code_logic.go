// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

type SendEmailCodeLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewSendEmailCodeLogic(ctx context.Context, common *CommonLogic) *SendEmailCodeLogic {
	return &SendEmailCodeLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *SendEmailCodeLogic) SendEmailCode(req *types.EmailCodeRequest, token, ip string) (*types.EmptyResponse, error) {
	raw, purpose := req.Email, req.Purpose
	switch purpose {
	case accountmodel.PurposeSetPassword:
		if raw != "" {
			return nil, accountmodel.ErrInvalid
		}
		user, err := l.Authenticate(l.ctx, token)
		if err != nil {
			return nil, err
		}
		raw = user.Email
	case accountmodel.PurposeLogin, accountmodel.PurposeResetPassword:
	default:
		return nil, accountmodel.ErrInvalid
	}
	email, err := normalizeEmail(raw)
	if err != nil {
		return nil, err
	}
	address := l.digest(email)
	if err = l.limit(l.ctx,
		quota{"cooldown:" + address, 1, l.policy.SendCooldown},
		quota{"send:email:" + address, l.policy.SendsPerEmailHour, time.Hour},
		quota{"send:ip:" + l.digest(ip), l.policy.SendsPerIP10Min, 10 * time.Minute},
		quota{"send:total", l.policy.SendsPerHour, time.Hour}); err != nil {
		return nil, err
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	code := fmt.Sprintf("%06d", n)
	// Activate only after SMTP accepts the message. A failed send cannot put
	// an undelivered code into use or overwrite a previously delivered code.
	if err = l.sender.SendCode(l.ctx, email, purpose, code, l.policy.CodeTTL); err != nil {
		return nil, accountmodel.ErrMail
	}
	key := l.codeKey(email, purpose)
	_, err = l.cache.TxPipelined(l.ctx, func(pipe redis.Pipeliner) error {
		pipe.HSet(l.ctx, key, "digest", l.digest(key, code), "failures", 0)
		pipe.PExpire(l.ctx, key, l.policy.CodeTTL)
		return nil
	})
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	return emptyResponse(l.ctx, nil)
}
