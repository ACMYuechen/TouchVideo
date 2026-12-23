// Code scaffolded by goctl. No recover, Safe to edit.

package video

import (
	"context"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUploadsLogic struct {
	logx.Logger
	ctx context.Context
	*CommonLogic
}

func NewListUploadsLogic(ctx context.Context, common *CommonLogic) *ListUploadsLogic {
	return &ListUploadsLogic{
		Logger:      logx.WithContext(ctx),
		ctx:         ctx,
		CommonLogic: common,
	}
}

func (l *ListUploadsLogic) ListUploads(req *types.ListUploadsRequest) (*types.UploadListResponse, error) {
	user, err := middleware.CurrentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	const page = 20
	rows, err := l.uploads.ByOwner(l.ctx, user.ID, req.Before, page+1)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	var ids []uint64
	for _, row := range rows {
		if row.VideoID != 0 {
			ids = append(ids, row.VideoID)
		}
	}
	videos, err := l.videos.ForOwner(l.ctx, user.ID, ids)
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	data := types.UploadList{Items: make([]types.Upload, 0, len(rows))}
	for i := range rows {
		if i == page {
			data.NextCursor = data.Items[i-1].ID
			break
		}
		data.Items = append(data.Items, item(&rows[i], videos))
	}
	return &types.UploadListResponse{Code: "OK", Message: "ok", Data: data, RequestID: middleware.RequestIDFrom(l.ctx)}, nil
}
