// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetPasswordLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewSetPasswordLogic(ctx context.Context, common *CommonLogic) *SetPasswordLogic {
	return &SetPasswordLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *SetPasswordLogic) SetPassword(req *types.SetPasswordRequest, ip string) (*types.EmptyResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if user.ID == 0 {
		return nil, accountmodel.ErrSession
	}
	err = l.changePassword(l.ctx, user, accountmodel.PurposeSetPassword, req.Code, req.NewPassword, ip)
	return emptyResponse(l.ctx, err)
}
