package media

import (
	"io"

	"github.com/google/uuid"
)

type UploadRequest struct {
	Title            string
	OriginalFileName string
	Size             int64
	Reader           io.Reader
}

type UploadResponse struct {
	ID     uuid.UUID `json:"id"`
	Status Status    `json:"status"`
}

type GetURLResponse struct {
	ID      uuid.UUID `json:"id"`
	Variant string    `json:"variant"`
	URL     string    `json:"url"`
	Status  Status    `json:"status"`
}
