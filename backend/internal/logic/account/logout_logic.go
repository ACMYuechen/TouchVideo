// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"context"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewLogoutLogic(ctx context.Context, common *CommonLogic) *LogoutLogic {
	return &LogoutLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *LogoutLogic) Logout(token string) (*types.EmptyResponse, error) {
	key, err := l.sessionKey(token)
	if err != nil {
		return nil, err
	}
	if err := l.cache.Del(l.ctx, key).Err(); err != nil {
		return nil, accountmodel.ErrDependency
	}
	return emptyResponse(l.ctx, nil)
}
