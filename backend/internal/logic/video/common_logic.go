package video

import (
	"context"
	"errors"
	"strconv"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

const MaxBytes = 100 << 20

var (
	errLarge       = &response.Error{Status: 413, Code: "VIDEO_TOO_LARGE", Message: "video exceeds 100 MiB"}
	errBusy        = &response.Error{Status: 429, Code: "UPLOAD_BUSY", Message: "retry later"}
	errMedia       = &response.Error{Status: 422, Code: "INVALID_VIDEO", Message: "unsupported or damaged video"}
	errStorage     = &response.Error{Status: 503, Code: "STORAGE_UNAVAILABLE", Message: "storage unavailable"}
	errInterrupted = &response.Error{Status: 400, Code: "UPLOAD_INTERRUPTED", Message: "incomplete upload"}
	errMismatch    = &response.Error{Status: 422, Code: "CONTENT_MISMATCH", Message: "size or digest mismatch"}
	errTimeout     = &response.Error{Status: 503, Code: "VERIFY_TIMEOUT", Message: "verification timed out"}
)

type CommonLogic struct {
	uploads             model.UploadsModel
	videos              model.VideosModel
	account             *account.CommonLogic
	dir                 string
	receiving, decoding chan struct{}
}

func NewCommonLogic(uploads model.UploadsModel, videos model.VideosModel, accounts *account.CommonLogic, dir string) *CommonLogic {
	return &CommonLogic{uploads: uploads, videos: videos, account: accounts, dir: dir, receiving: make(chan struct{}, 3), decoding: make(chan struct{}, 1)}
}

func (l *CommonLogic) owned(ctx context.Context, userID, id uint64) (*model.Uploads, error) {
	u, err := l.uploads.Owned(ctx, userID, id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, &response.Error{Status: 404, Code: "UPLOAD_NOT_FOUND", Message: "upload not found"}
	}
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	return u, nil
}

func item(u *model.Uploads, videos map[uint64]model.Videos) types.Upload {
	data := types.Upload{ID: strconv.FormatUint(u.ID, 10), SchoolID: u.SchoolID, Description: u.Description, SizeBytes: u.SizeBytes, Status: u.Status,
		ErrorCode: u.ErrorCode, Retryable: u.Status == model.Failed || u.Status == model.Pending, CreatedAt: u.CreatedAt.Unix()}
	if u.VideoID != 0 {
		data.VideoID = strconv.FormatUint(u.VideoID, 10)
		v := videos[u.VideoID]
		data.VideoStatus = v.Status
		data.ReviewReason = v.ReviewReason
		data.ProcessingError = v.ProcessingError
		data.ProcessingRetryable = retryable(&v)
	}
	return data
}

func retryable(v *model.Videos) bool {
	return v.Status == model.ProcessingFailed && v.ProcessingError != missingSource
}

func (l *CommonLogic) result(ctx context.Context, u *model.Uploads) (*types.UploadResponse, error) {
	var videos map[uint64]model.Videos
	if u.VideoID != 0 {
		var err error
		videos, err = l.videos.ForOwner(ctx, u.UserID, []uint64{u.VideoID})
		if err != nil {
			return nil, accountmodel.ErrDependency
		}
	}
	return &types.UploadResponse{Code: "OK", Message: "ok", Data: item(u, videos), RequestID: middleware.RequestIDFrom(ctx)}, nil
}
