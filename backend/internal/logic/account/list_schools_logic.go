package account

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListSchoolsLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewListSchoolsLogic(ctx context.Context, common *CommonLogic) *ListSchoolsLogic {
	return &ListSchoolsLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *ListSchoolsLogic) ListSchools() (*types.SchoolsResponse, error) {
	if _, err := middleware.CurrentUser(l.ctx); err != nil {
		return nil, err
	}
	return &types.SchoolsResponse{
		Code: "OK", Message: "ok", Data: l.schools, RequestID: middleware.RequestIDFrom(l.ctx),
	}, nil
}
