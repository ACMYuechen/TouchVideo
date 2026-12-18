// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetPasswordLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewResetPasswordLogic(ctx context.Context, common *CommonLogic) *ResetPasswordLogic {
	return &ResetPasswordLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *ResetPasswordLogic) ResetPassword(req *types.ResetPasswordRequest, ip string) (*types.EmptyResponse, error) {
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	user, err := l.users.FindByEmail(l.ctx, email)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if user == nil {
		// A reset code must be consumed without registering an unknown email.
		user = &accountmodel.Users{Email: email}
	}
	err = l.changePassword(l.ctx, *user, accountmodel.PurposeResetPassword, req.Code, req.NewPassword, ip)
	return emptyResponse(l.ctx, err)
}
