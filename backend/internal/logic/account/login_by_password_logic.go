// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"
	"unicode/utf8"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginByPasswordLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewLoginByPasswordLogic(ctx context.Context, common *CommonLogic) *LoginByPasswordLogic {
	return &LoginByPasswordLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *LoginByPasswordLogic) LoginByPassword(req *types.PasswordLoginRequest, ip string) (*types.LoginResponse, error) {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if err := l.limitAttempts(l.ctx, "password", email, ip); err != nil {
		return nil, err
	}
	if req.Password == "" || !utf8.ValidString(req.Password) || utf8.RuneCountInString(req.Password) > l.policy.MaxPasswordLength {
		return nil, accountmodel.ErrAuth
	}
	user, err := l.users.FindByEmail(l.ctx, email)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	var hash *string
	if user != nil {
		hash = user.PasswordHash
	}
	ok, err := l.verifyPassword(l.ctx, hash, req.Password)
	if err != nil {
		return nil, err
	}
	if !ok || user == nil {
		return nil, accountmodel.ErrAuth
	}
	return l.finishLogin(l.ctx, *user)
}
