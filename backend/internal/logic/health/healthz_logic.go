// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package health

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HealthzLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHealthzLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthzLogic {
	return &HealthzLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HealthzLogic) Healthz() (resp *types.HealthResponse, err error) {
	return &types.HealthResponse{
		Code: "OK", Message: "ok", Data: types.HealthData{Status: "up"},
		RequestID: middleware.RequestIDFrom(l.ctx),
	}, nil
}
