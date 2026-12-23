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
	PendingReview     = "pending_review"
	ProcessingFailed  = "processing_failed"

	Pending   = "pending"
	Uploading = "uploading"
	Verifying = "verifying"
	Completed = "completed"
	Failed    = "failed"
	Rejected  = "rejected"
)
