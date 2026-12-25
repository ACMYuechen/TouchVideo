package video

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

var (
	errAdmin        = &response.Error{Status: 403, Code: "ADMIN_REQUIRED", Message: "administrator required"}
	errState        = &response.Error{Status: 409, Code: "VIDEO_STATE_CHANGED", Message: "refresh the video state"}
	errMediaMissing = &response.Error{Status: 409, Code: "PREVIEW_UNAVAILABLE", Message: "preview unavailable"}
)

func (l *CommonLogic) admin(ctx context.Context) (uint64, error) {
	user, err := middleware.CurrentUser(ctx)
	if err != nil {
		return 0, err
	}
	if !l.account.IsAdmin(user.ID) {
		return 0, errAdmin
	}
	return user.ID, nil
}

func (l *CommonLogic) hasPreview(v *model.Videos) bool {
	if !validGeneration(v) {
		return false
	}
	for _, name := range []string{playbackName, coverName} {
		stat, err := os.Lstat(filepath.Join(l.generation(v), name))
		if err != nil || !stat.Mode().IsRegular() || stat.Size() == 0 {
			return false
		}
	}
	return true
}

func (l *CommonLogic) SubmitVideo(ctx context.Context, id uint64) (*types.UploadResponse, error) {
	user, err := middleware.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	v, err := l.ownedVideo(ctx, id)
	if err != nil {
		return nil, err
	}
	// A replay, even after a decision, only returns the current state.
	if v.SubmittedAt == nil {
		if v.Status != model.Private {
			return nil, errState
		}
		if !l.account.HasSchool(user, v.SchoolID) {
			return nil, accountmodel.ErrSchoolUnavailable
		}
		if !l.hasPreview(v) {
			return nil, errMediaMissing
		}
		err = l.videos.Transition(ctx, v, user.ID, model.PendingReview, "")
		if err != nil && !errors.Is(err, model.ErrStale) {
			return nil, accountmodel.ErrDependency
		}
	}
	return NewGetUploadLogic(ctx, l).GetUpload(&types.UploadRequest{ID: v.UploadID})
}

func (l *CommonLogic) ListReviews(ctx context.Context, in *types.ReviewListRequest) (*types.ReviewListResponse, error) {
	if _, err := l.admin(ctx); err != nil {
		return nil, err
	}
	switch in.Status {
	case model.PendingReview, model.Published, model.ReviewRejected, model.TakenDown:
	default:
		return nil, accountmodel.ErrInvalid
	}
	const page = 12
	rows, err := l.videos.ReviewPage(ctx, in.Status, in.Before, page+1)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	data := types.ReviewList{Items: make([]types.ReviewItem, 0, len(rows))}
	for i, v := range rows {
		if i == page {
			data.NextCursor = data.Items[i-1].ID
			break
		}
		data.Items = append(data.Items, types.ReviewItem{
			ID: strconv.FormatUint(v.ID, 10), AuthorID: strconv.FormatUint(v.UserID, 10),
			SchoolID: v.SchoolID, SchoolName: l.account.SchoolName(v.SchoolID), Description: v.Description,
			Status: v.Status, DurationMS: v.DurationMS, SubmittedAt: v.SubmittedAt.Unix(), ReviewReason: v.ReviewReason,
		})
	}
	return &types.ReviewListResponse{Code: "OK", Message: "ok", Data: data, RequestID: middleware.RequestIDFrom(ctx)}, nil
}

func (l *CommonLogic) ReviewVideo(ctx context.Context, in *types.ReviewRequest) (*types.EmptyResponse, error) {
	actor, err := l.admin(ctx)
	if err != nil {
		return nil, err
	}
	from, to := model.PendingReview, model.Published
	reason := strings.TrimSpace(in.Reason)
	switch in.Action {
	case "approve":
		if reason != "" {
			return nil, accountmodel.ErrInvalid
		}
	case "reject":
		to = model.ReviewRejected
	case "take_down":
		from, to = model.Published, model.TakenDown
	default:
		return nil, accountmodel.ErrInvalid
	}
	if to != model.Published && (reason == "" || utf8.RuneCountInString(reason) > 200) {
		return nil, accountmodel.ErrInvalid
	}
	v, err := l.videos.FindOne(ctx, in.ID)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if v == nil || v.SubmittedAt == nil {
		return nil, errVideoNotFound
	}
	if v.Status != from {
		return nil, errState
	}
	if to == model.Published {
		if l.account.SchoolName(v.SchoolID) == "" {
			return nil, accountmodel.ErrSchoolUnavailable
		}
		if !l.hasPreview(v) {
			return nil, errMediaMissing
		}
	}
	if err = l.videos.Transition(ctx, v, actor, to, reason); errors.Is(err, model.ErrStale) {
		return nil, errState
	} else if err != nil {
		return nil, accountmodel.ErrDependency
	}
	return &types.EmptyResponse{Code: "OK", Message: "ok", RequestID: middleware.RequestIDFrom(ctx)}, nil
}
