package account

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SelectSchoolLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewSelectSchoolLogic(ctx context.Context, common *CommonLogic) *SelectSchoolLogic {
	return &SelectSchoolLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *SelectSchoolLogic) SelectSchool(req *types.SelectSchoolRequest) (*types.UserResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if req.SchoolID == "" {
		return nil, accountmodel.ErrInvalid
	}
	if l.school(req.SchoolID) == nil {
		return nil, accountmodel.ErrSchoolUnavailable
	}
	if user.SchoolID != nil && l.school(*user.SchoolID) != nil {
		if *user.SchoolID != req.SchoolID {
			return nil, accountmodel.ErrSchoolLocked
		}
		return l.userResponse(l.ctx, user), nil
	}

	updated, err := l.users.SelectSchool(l.ctx, user, req.SchoolID)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if updated {
		user.SchoolID = &req.SchoolID
		return l.userResponse(l.ctx, user), nil
	}

	// Another request may have committed the same choice after authentication.
	current, err := l.users.FindOne(l.ctx, user.ID)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if current == nil || current.Status != "active" || current.AuthVersion != user.AuthVersion {
		return nil, accountmodel.ErrSession
	}
	if current.SchoolID == nil || *current.SchoolID != req.SchoolID {
		return nil, accountmodel.ErrSchoolLocked
	}
	return l.userResponse(l.ctx, *current), nil
}
