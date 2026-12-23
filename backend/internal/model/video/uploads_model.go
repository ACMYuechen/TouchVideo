// Code scaffolded by goctl. Only init once, Safe to edit.
// gorm

package video

import (
	"context"
	"errors"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ UploadsModel = (*customUploadsModel)(nil)

type (
	// UploadsModel 原生 DB 接口，不走缓存
	UploadsModel interface {
		uploadsModel
		CreateOrFind(context.Context, *Uploads) (*Uploads, error)
		Owned(context.Context, uint64, uint64) (*Uploads, error)
		ByOwner(context.Context, uint64, uint64, int) ([]Uploads, error)
		Claim(context.Context, *Uploads, string) (bool, error)
		Verify(context.Context, *Uploads) error
		Fail(context.Context, *Uploads, string, bool) error
		Complete(context.Context, *Uploads, account.Users, string, int64) error
		Expire(context.Context, time.Time, time.Time) error
		Referenced(context.Context, uint64, string) (bool, error)
	}

	customUploadsModel struct {
		*defaultUploadsModel
	}
)

// NewUploadsModel 创建纯 DB model
func NewUploadsModel(conn *gorm.DB) UploadsModel {
	return &customUploadsModel{
		defaultUploadsModel: newUploadsModel(conn),
	}
}

func duplicate(err error) bool {
	var e *mysql.MySQLError
	return errors.As(err, &e) && e.Number == 1062
}

func (m *customUploadsModel) CreateOrFind(ctx context.Context, u *Uploads) (*Uploads, error) {
	err := m.InsertOne(ctx, u)
	if !duplicate(err) {
		return u, err
	}
	var found Uploads
	err = m.conn.WithContext(ctx).Where("user_id = ? AND client_upload_id = ?", u.UserID, u.ClientUploadID).First(&found).Error
	return &found, err
}

func (m *customUploadsModel) Owned(ctx context.Context, userID, id uint64) (*Uploads, error) {
	var u Uploads
	err := m.conn.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&u).Error
	return &u, err
}

func (m *customUploadsModel) ByOwner(ctx context.Context, userID, before uint64, limit int) ([]Uploads, error) {
	q := m.conn.WithContext(ctx).Where("user_id = ?", userID)
	if before != 0 {
		q = q.Where("id < ?", before)
	}
	var rows []Uploads
	err := q.Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

// The nullable unique key releases the account's slot when the attempt ends.
func (m *customUploadsModel) Claim(ctx context.Context, u *Uploads, attempt string) (bool, error) {
	r := m.conn.WithContext(ctx).Model(&Uploads{}).
		Where("id = ? AND user_id = ? AND status IN ?", u.ID, u.UserID, []string{Pending, Failed}).
		Updates(map[string]any{"status": Uploading, "attempt": attempt, "active_user_id": u.UserID, "error_code": ""})
	if duplicate(r.Error) {
		return false, ErrBusy
	}
	if r.Error != nil || r.RowsAffected == 0 {
		return false, r.Error
	}
	u.Attempt, u.Status, u.ErrorCode = attempt, Uploading, ""
	return true, nil
}

func active(db *gorm.DB, u *Uploads) *gorm.DB {
	return db.Model(&Uploads{}).Where("id = ? AND user_id = ? AND attempt = ? AND active_user_id = ?", u.ID, u.UserID, u.Attempt, u.UserID)
}

func changed(r *gorm.DB) error {
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return ErrStale
	}
	return nil
}

func (m *customUploadsModel) Verify(ctx context.Context, u *Uploads) error {
	return changed(active(m.conn.WithContext(ctx), u).Where("status = ?", Uploading).Update("status", Verifying))
}

func (m *customUploadsModel) Fail(ctx context.Context, u *Uploads, code string, retry bool) error {
	status := Rejected
	if retry {
		status = Failed
	}
	return changed(active(m.conn.WithContext(ctx), u).Updates(map[string]any{
		"status": status, "active_user_id": nil, "attempt": "", "error_code": code,
	}))
}

func (m *customUploadsModel) Complete(ctx context.Context, u *Uploads, user account.Users, key string, duration int64) error {
	v := Videos{UploadID: u.ID, UserID: u.UserID, SchoolID: u.SchoolID, Description: u.Description, StorageKey: key, DurationMS: duration, Status: "pending_processing"}
	err := m.conn.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current account.Users
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, u.UserID).Error; err != nil {
			return err
		}
		if current.Status != "active" || current.AuthVersion != user.AuthVersion || current.ID != user.ID {
			return account.ErrSession
		}
		if current.SchoolID == nil || *current.SchoolID != u.SchoolID {
			return account.ErrSchoolUnavailable
		}
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		// A stale writer rolls back the video insert as part of this transaction.
		return changed(active(tx, u).Where("status = ?", Verifying).Updates(map[string]any{
			"status": Completed, "video_id": v.ID, "active_user_id": nil,
		}))
	})
	if err == nil {
		u.VideoID, u.Status = v.ID, Completed
	}
	return err
}

func (m *customUploadsModel) Expire(ctx context.Context, stale, expired time.Time) error {
	db := m.conn.WithContext(ctx)
	if err := db.Model(&Uploads{}).Where("status IN ? AND updated_at < ?", []string{Uploading, Verifying}, stale).
		Updates(map[string]any{"status": Failed, "active_user_id": nil, "attempt": "", "error_code": "UPLOAD_INTERRUPTED"}).Error; err != nil {
		return err
	}
	return db.Model(&Uploads{}).Where("status IN ? AND updated_at < ?", []string{Pending, Failed}, expired).
		Updates(map[string]any{"status": Rejected, "error_code": "UPLOAD_EXPIRED"}).Error
}

// Check both references in a single snapshot so the commit cannot race cleanup.
func (m *customUploadsModel) Referenced(ctx context.Context, id uint64, attempt string) (bool, error) {
	var keep bool
	err := m.conn.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM uploads WHERE id=? AND attempt=? AND active_user_id IS NOT NULL)
 OR EXISTS(SELECT 1 FROM videos WHERE upload_id=? AND storage_key=CONCAT(?, '-', ?, '.mp4'))`, id, attempt, id, id, attempt).Scan(&keep).Error
	return keep, err
}
