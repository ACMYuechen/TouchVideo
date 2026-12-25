// Code scaffolded by goctl. Only init once, Safe to edit.
// gorm

package video

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var _ VideosModel = (*customVideosModel)(nil)

type (
	// VideosModel 原生 DB 接口，不走缓存
	VideosModel interface {
		videosModel
		ReviewPage(ctx context.Context, status string, before uint64, limit int) ([]Videos, error)
		Transition(ctx context.Context, v *Videos, actor uint64, next, reason string) error
		ForOwner(ctx context.Context, owner uint64, ids []uint64) (map[uint64]Videos, error)
		ClaimNext(ctx context.Context, key string) (*Videos, error)
		Finish(ctx context.Context, v *Videos, code string) error
		Retry(ctx context.Context, v *Videos) error
		Recover(ctx context.Context, before time.Time) error
		InUse(ctx context.Context, id uint64, key string) (bool, error)
	}

	customVideosModel struct {
		*defaultVideosModel
	}
)

// NewVideosModel 创建纯 DB model
func NewVideosModel(conn *gorm.DB) VideosModel {
	return &customVideosModel{
		defaultVideosModel: newVideosModel(conn),
	}
}

// ForOwner fetches processing state in one query per upload page.
func (m *customVideosModel) ForOwner(ctx context.Context, owner uint64, ids []uint64) (map[uint64]Videos, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []Videos
	err := m.conn.WithContext(ctx).Where("user_id = ? AND id IN ?", owner, ids).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[uint64]Videos, len(rows))
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}

// Claim with a short conditional write. Never hold a transaction while FFmpeg runs.
func (m *customVideosModel) ClaimNext(ctx context.Context, key string) (*Videos, error) {
	db := m.conn.WithContext(ctx)
	var v Videos
	if err := db.Where("status = ?", PendingProcessing).Order("updated_at, id").Take(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	r := db.Model(&Videos{}).Where("id = ? AND status = ?", v.ID, PendingProcessing).
		Updates(map[string]any{"status": Processing, "process_key": key, "processing_error": ""})
	if r.Error != nil || r.RowsAffected == 0 {
		return nil, r.Error
	}
	v.Status, v.ProcessKey, v.ProcessingError = Processing, key, ""
	return &v, nil
}

// The process key also identifies the only generation of media that can be served.
func (m *customVideosModel) Finish(ctx context.Context, v *Videos, code string) error {
	status := Private
	if code != "" {
		status = ProcessingFailed
	}
	return changed(m.conn.WithContext(ctx).Model(&Videos{}).
		Where("id = ? AND status = ? AND process_key = ?", v.ID, Processing, v.ProcessKey).
		Updates(map[string]any{"status": status, "processing_error": code}))
}

func (m *customVideosModel) Retry(ctx context.Context, v *Videos) error {
	return changed(m.conn.WithContext(ctx).Model(&Videos{}).
		Where("id = ? AND user_id = ? AND status = ? AND process_key = ?", v.ID, v.UserID, ProcessingFailed, v.ProcessKey).
		Updates(map[string]any{"status": PendingProcessing, "processing_error": "", "process_key": ""}))
}

func (m *customVideosModel) Recover(ctx context.Context, before time.Time) error {
	return m.conn.WithContext(ctx).Model(&Videos{}).Where("status = ? AND updated_at < ?", Processing, before).
		Updates(map[string]any{"status": PendingProcessing, "process_key": ""}).Error
}

func (m *customVideosModel) InUse(ctx context.Context, id uint64, key string) (bool, error) {
	var n int64
	err := m.conn.WithContext(ctx).Model(&Videos{}).Where("id = ? AND process_key = ? AND status <> ?", id, key, ProcessingFailed).Count(&n).Error
	return n > 0, err
}
