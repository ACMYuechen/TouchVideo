// Code scaffolded by goctl. No recover, Safe to edit.

package video

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUploadLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewGetUploadLogic(ctx context.Context, common *CommonLogic) *GetUploadLogic {
	return &GetUploadLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *GetUploadLogic) GetUpload(req *types.UploadRequest) (*types.UploadResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	u, err := l.owned(l.ctx, user.ID, req.ID)
	if err != nil {
		return nil, err
	}
	return result(l.ctx, u), nil
}
