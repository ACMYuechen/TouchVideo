package video

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// One immutable entry per transition. Resubmission is not part of this workflow.
type VideoReview struct {
	ID         uint64    `gorm:"primaryKey"`
	VideoID    uint64    `gorm:"not null;uniqueIndex:ux_video_review_step,priority:1"`
	ActorID    uint64    `gorm:"not null"`
	FromStatus string    `gorm:"size:24;not null;uniqueIndex:ux_video_review_step,priority:2"`
	ToStatus   string    `gorm:"size:24;not null"`
	Reason     string    `gorm:"size:200;not null;default:''"`
	CreatedAt  time.Time `gorm:"not null"`
}

type ReviewsModel struct{ db *gorm.DB }

func NewReviewsModel(db *gorm.DB) *ReviewsModel { return &ReviewsModel{db: db} }

func (m *ReviewsModel) CreateTable() error {
	if err := m.db.AutoMigrate(&VideoReview{}); err != nil {
		return err
	}
	// Older releases marked every successful transcode pending_review without
	// asking the author. Never enqueue those videos on upgrade or repeat migration.
	return m.db.Model(&Videos{}).Where("status = ? AND submitted_at IS NULL", PendingReview).UpdateColumn("status", Private).Error
}

func (m *customVideosModel) ReviewPage(ctx context.Context, status string, before uint64, limit int) ([]Videos, error) {
	db := m.conn.WithContext(ctx).Where("status = ? AND submitted_at IS NOT NULL", status)
	if before != 0 {
		db = db.Where("id < ?", before)
	}
	var rows []Videos
	err := db.Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (m *customVideosModel) Transition(ctx context.Context, v *Videos, actor uint64, next, reason string) error {
	return m.conn.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&Videos{}).Where("id = ? AND status = ? AND process_key = ?", v.ID, v.Status, v.ProcessKey)
		values := map[string]any{"status": next, "review_reason": reason}
		if next == PendingReview {
			q = q.Where("user_id = ? AND submitted_at IS NULL", actor)
			values["submitted_at"] = time.Now().UTC()
		} else {
			q = q.Where("submitted_at IS NOT NULL")
		}
		if err := changed(q.Updates(values)); err != nil {
			return err
		}
		return tx.Create(&VideoReview{VideoID: v.ID, ActorID: actor, FromStatus: v.Status, ToStatus: next, Reason: reason}).Error
	})
}
