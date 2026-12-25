package video

import (
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound = gorm.ErrRecordNotFound
	ErrBusy     = errors.New("another upload is active")
	ErrStale    = errors.New("stale upload attempt")
)

const (
	PendingProcessing = "pending_processing"
	Processing        = "processing"
	Private           = "private"
	PendingReview     = "pending_review"
	Published         = "published"
	ReviewRejected    = "review_rejected"
	TakenDown         = "taken_down"
	ProcessingFailed  = "processing_failed"

	Pending   = "pending"
	Uploading = "uploading"
	Verifying = "verifying"
	Completed = "completed"
	Failed    = "failed"
	Rejected  = "rejected"
)
