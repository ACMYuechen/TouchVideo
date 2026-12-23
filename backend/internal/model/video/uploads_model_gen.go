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
	uploadsModel interface {
		CreateTable() error
		Insert(ctx context.Context, data []*Uploads) error
		InsertOne(ctx context.Context, data *Uploads) error
		FindOne(ctx context.Context, id uint64) (*Uploads, error)
		List(ctx context.Context, req UploadsListReq) ([]Uploads, int64, error)

		Update(ctx context.Context, data *Uploads) error
		Delete(ctx context.Context, id uint64) error
	}

	defaultUploadsModel struct {
		conn  *gorm.DB
		table string
	}

	Uploads struct {
		ID             uint64    `json:"id" gorm:"column:id;primaryKey;index:ix_upload_list,priority:2"`
		UserID         uint64    `json:"user_id" gorm:"column:user_id;not null;uniqueIndex:ux_upload_owner_key,priority:1;index:ix_upload_list,priority:1"`
		ClientUploadID string    `json:"client_upload_id" gorm:"column:client_upload_id;type:varchar(64) CHARACTER SET ascii COLLATE ascii_bin;not null;uniqueIndex:ux_upload_owner_key,priority:2"`
		SchoolID       string    `json:"school_id" gorm:"column:school_id;size:32;not null"`
		Description    string    `json:"description" gorm:"column:description;size:100;not null"`
		SizeBytes      int64     `json:"size_bytes" gorm:"column:size_bytes;not null"`
		SHA256         string    `json:"sha256" gorm:"column:sha256;type:char(64);not null"`
		Status         string    `json:"status" gorm:"column:status;size:16;not null;index:ix_upload_expiry,priority:1"`
		ActiveUserID   *uint64   `json:"active_user_id" gorm:"column:active_user_id;uniqueIndex:ux_upload_active"`
		Attempt        string    `json:"attempt" gorm:"column:attempt;size:32;not null;default:''"`
		ErrorCode      string    `json:"error_code" gorm:"column:error_code;size:48;not null;default:''"`
		VideoID        uint64    `json:"video_id" gorm:"column:video_id;not null;default:0"`
		CreatedAt      time.Time `json:"created_at" gorm:"column:created_at"`
		UpdatedAt      time.Time `json:"updated_at" gorm:"column:updated_at;index:ix_upload_expiry,priority:2"`
	}
)

func newUploadsModel(conn *gorm.DB) *defaultUploadsModel {
	return &defaultUploadsModel{
		conn:  conn,
		table: "`uploads`",
	}
}

func (m *defaultUploadsModel) Delete(ctx context.Context, id uint64) error {
	return m.conn.WithContext(ctx).Where("id = ?", id).Delete(&Uploads{}).Error
}

func (m *defaultUploadsModel) FindOne(ctx context.Context, id uint64) (*Uploads, error) {
	model := &Uploads{}
	err := m.conn.WithContext(ctx).Where("id = ?", id).First(model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return model, nil
}

type UploadsListReq struct {
	Page int `json:"page"` // Page number
	Size int `json:"size"` // Number of items per page
}

func (m *defaultUploadsModel) List(ctx context.Context, req UploadsListReq) ([]Uploads, int64, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}

	total := int64(0)
	list := make([]Uploads, 0)
	session := m.conn.WithContext(ctx).Model(&Uploads{})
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

func (m *defaultUploadsModel) CreateTable() error {
	return m.conn.AutoMigrate(&Uploads{})
}

func (m *defaultUploadsModel) Insert(ctx context.Context, data []*Uploads) error {
	return m.conn.WithContext(ctx).Create(data).Error
}

func (m *defaultUploadsModel) InsertOne(ctx context.Context, data *Uploads) error {
	return m.conn.WithContext(ctx).Create(data).Error
}

func (m *defaultUploadsModel) Update(ctx context.Context, data *Uploads) error {
	return m.conn.WithContext(ctx).Model(&Uploads{}).Where("id = ?", data.ID).Updates(data).Error
}

func (m *defaultUploadsModel) tableName() string {
	return m.table
}
