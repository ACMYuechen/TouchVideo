// Code scaffolded by goctl. Only init once, Safe to edit.
// gorm

package video

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type (
	videosModel interface {
		CreateTable() error
		Insert(ctx context.Context, data []*Videos) error
		InsertOne(ctx context.Context, data *Videos) error
		FindOne(ctx context.Context, id uint64) (*Videos, error)
		List(ctx context.Context, req VideosListReq) ([]Videos, int64, error)
		Update(ctx context.Context, data *Videos) error
		Delete(ctx context.Context, id uint64) error
	}

	defaultVideosModel struct {
		conn  *gorm.DB
		table string
	}

	Videos struct {
		ID              uint64     `json:"id" gorm:"column:id;primaryKey;index:ix_video_review,priority:2"`
		UploadID        uint64     `json:"upload_id" gorm:"column:upload_id;not null;uniqueIndex:ux_video_upload"`
		UserID          uint64     `json:"user_id" gorm:"column:user_id;not null"`
		SchoolID        string     `json:"school_id" gorm:"column:school_id;size:32;not null"`
		Description     string     `json:"description" gorm:"column:description;size:100;not null"`
		StorageKey      string     `json:"storage_key" gorm:"column:storage_key;size:64;not null;uniqueIndex:ux_video_storage"`
		DurationMS      int64      `json:"duration_ms" gorm:"column:duration_ms;not null"`
		Status          string     `json:"status" gorm:"column:status;size:24;not null;index:ix_video_processing,priority:1;index:ix_video_review,priority:1"`
		ProcessKey      string     `json:"-" gorm:"column:process_key;size:32;not null;default:''"`
		ProcessingError string     `json:"processing_error" gorm:"column:processing_error;size:48;not null;default:''"`
		SubmittedAt     *time.Time `json:"submitted_at" gorm:"column:submitted_at"`
		ReviewReason    string     `json:"review_reason" gorm:"column:review_reason;size:200;not null;default:''"`
		CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
		UpdatedAt       time.Time  `json:"updated_at" gorm:"column:updated_at;index:ix_video_processing,priority:2"`
	}
)

func newVideosModel(conn *gorm.DB) *defaultVideosModel {
	return &defaultVideosModel{
		conn:  conn,
		table: "`videos`",
	}
}

func (m *defaultVideosModel) Delete(ctx context.Context, id uint64) error {
	return m.conn.WithContext(ctx).Where("id = ?", id).Delete(&Videos{}).Error
}

func (m *defaultVideosModel) FindOne(ctx context.Context, id uint64) (*Videos, error) {
	model := &Videos{}
	err := m.conn.WithContext(ctx).Where("id = ?", id).First(model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return model, nil
}

type VideosListReq struct {
	Page int `json:"page"` // Page number
	Size int `json:"size"` // Number of items per page
}

func (m *defaultVideosModel) List(ctx context.Context, req VideosListReq) ([]Videos, int64, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}

	total := int64(0)
	list := make([]Videos, 0)
	session := m.conn.WithContext(ctx).Model(&Videos{})
	err := session.Count(&total).Error
	if err != nil {
		return list, total, err
	}
	if total == 0 {
		return list, total, err
	}

	offset := (req.Page - 1) * req.Size
	err = session.Limit(req.Size).Offset(offset).Find(&list).Error

	return list, total, err
}

func (m *defaultVideosModel) CreateTable() error {
	return m.conn.AutoMigrate(&Videos{})
}

func (m *defaultVideosModel) Insert(ctx context.Context, data []*Videos) error {
	return m.conn.WithContext(ctx).Create(data).Error
}

func (m *defaultVideosModel) InsertOne(ctx context.Context, data *Videos) error {
	return m.conn.WithContext(ctx).Create(data).Error
}

func (m *defaultVideosModel) Update(ctx context.Context, data *Videos) error {
	return m.conn.WithContext(ctx).Model(&Videos{}).Where("id = ?", data.ID).Updates(data).Error
}

func (m *defaultVideosModel) tableName() string {
	return m.table
}
