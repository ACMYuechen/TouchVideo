package video

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

var errVideoNotFound = &response.Error{Status: 404, Code: "VIDEO_NOT_FOUND", Message: "video not found"}

func (l *CommonLogic) ownedVideo(ctx context.Context, id uint64) (*model.Videos, error) {
	user, err := middleware.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	videos, err := l.videos.ForOwner(ctx, user.ID, []uint64{id})
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	v, ok := videos[id]
	if !ok {
		return nil, errVideoNotFound
	}
	return &v, nil
}

func (l *CommonLogic) RetryProcessing(ctx context.Context, id uint64) (*types.UploadResponse, error) {
	v, err := l.ownedVideo(ctx, id)
	if err != nil {
		return nil, err
	}
	if v.Status == model.ProcessingFailed {
		if _, ok := l.source(v); !ok || !retryable(v) {
			return nil, &response.Error{Status: 409, Code: missingSource, Message: "original video unavailable"}
		}
		if err = l.videos.Retry(ctx, v); err != nil && !errors.Is(err, model.ErrStale) {
			return nil, accountmodel.ErrDependency
		}
	}
	// Repeated requests return the actual state without starting another generation.
	return NewGetUploadLogic(ctx, l).GetUpload(&types.UploadRequest{ID: v.UploadID})
}

func (l *CommonLogic) OpenPreview(ctx context.Context, id uint64, cover bool) (*os.File, error) {
	v, err := l.ownedVideo(ctx, id)
	if err != nil {
		return nil, err
	}
	if v.Status != model.PendingReview || !generationName.MatchString(strconv.FormatUint(v.ID, 10)+"-"+v.ProcessKey) {
		return nil, errVideoNotFound
	}
	name := playbackName
	if cover {
		name = coverName
	}
	f, err := os.Open(filepath.Join(l.generation(v), name))
	if err != nil {
		return nil, errVideoNotFound
	}
	return f, nil
}
