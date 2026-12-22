// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MeLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewMeLogic(ctx context.Context, common *CommonLogic) *MeLogic {
	return &MeLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *MeLogic) Me() (*types.UserResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	return l.userResponse(l.ctx, user), nil
}
