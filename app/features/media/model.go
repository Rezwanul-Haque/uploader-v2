package media

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusProcessing Status = "processing"
	StatusSuccess    Status = "success"
	StatusFailed     Status = "failed"
)

type MediaMetadata struct {
	ID               uuid.UUID
	Title            string
	OriginalFileName string
	FilePath         string
	CompressedPath   *string
	ThumbnailPath    *string
	WebpPath         *string
	Status           Status
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}
