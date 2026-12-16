// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package health

import (
	"context"
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyzLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReadyzLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyzLogic {
	return &ReadyzLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReadyzLogic) Readyz() (resp *types.HealthResponse, err error) {
	ctx, cancel := context.WithTimeout(l.ctx, l.svcCtx.Config.ReadinessTimeout)
	defer cancel()
	if err := l.svcCtx.Ready(ctx); err != nil {
		l.Errorf("readiness failed: %v", err)
		return nil, &response.Error{
			Status: http.StatusServiceUnavailable, Code: "DEPENDENCY_UNAVAILABLE", Message: "service is not ready",
		}
	}
	return &types.HealthResponse{
		Code: "OK", Message: "ok", Data: types.HealthData{Status: "ready"},
		RequestID: middleware.RequestIDFrom(l.ctx),
	}, nil
}
