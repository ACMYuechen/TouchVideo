// Code scaffolded by goctl. No recover, Safe to edit.

package video

import (
	"context"
	"encoding/hex"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateUploadLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewCreateUploadLogic(ctx context.Context, common *CommonLogic) *CreateUploadLogic {
	return &CreateUploadLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *CreateUploadLogic) CreateUpload(req *types.CreateUploadRequest) (*types.UploadResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if req.SizeBytes > MaxBytes {
		return nil, errLarge
	}
	if !validUpload(req) {
		return nil, accountmodel.ErrInvalid
	}
	if !l.account.HasSchool(user, req.SchoolID) {
		return nil, accountmodel.ErrSchoolUnavailable
	}
	u := &model.Uploads{UserID: user.ID, ClientUploadID: req.ClientUploadID, SchoolID: *user.SchoolID, Description: req.Description,
		SizeBytes: req.SizeBytes, SHA256: strings.ToLower(req.SHA256), Status: model.Pending}
	found, err := l.uploads.CreateOrFind(l.ctx, u)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if found.SchoolID != u.SchoolID || found.Description != u.Description || found.SizeBytes != u.SizeBytes || found.SHA256 != u.SHA256 {
		return nil, &response.Error{Status: 409, Code: "UPLOAD_CONFLICT", Message: "upload parameters changed"}
	}
	return result(l.ctx, found), nil
}

var validKey = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func validUpload(r *types.CreateUploadRequest) bool {
	if !validKey.MatchString(r.ClientUploadID) || r.SizeBytes <= 0 || len(r.SHA256) != 64 || utf8.RuneCountInString(r.Description) > 100 {
		return false
	}
	_, err := hex.DecodeString(r.SHA256)
	return err == nil
}
