// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginByCodeLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewLoginByCodeLogic(ctx context.Context, common *CommonLogic) *LoginByCodeLogic {
	return &LoginByCodeLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *LoginByCodeLogic) LoginByCode(req *types.CodeLoginRequest, ip string) (*types.LoginResponse, error) {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if err := l.consume(l.ctx, email, accountmodel.PurposeLogin, req.Code, ip); err != nil {
		return nil, err
	}
	user, err := l.users.FindOrCreateByEmail(l.ctx, email, time.Now().UTC())
	if err != nil || user == nil {
		return nil, accountmodel.ErrDependency
	}
	return l.finishLogin(l.ctx, *user)
}
