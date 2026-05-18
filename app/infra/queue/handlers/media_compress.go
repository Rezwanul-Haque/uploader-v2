package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"

	"uploader/app/features/media"
	"uploader/app/infra/queue/tasks"
	"uploader/app/shared/ports"
)

const (
	compressJPEGQuality = 70
	compressedPrefix    = "compressed/"
)

type CompressHandler struct {
	storage ports.Storage
	repo    media.Repository
}

func NewCompressHandler(storage ports.Storage, repo media.Repository) *CompressHandler {
	return &CompressHandler{storage: storage, repo: repo}
}

func (h *CompressHandler) Process(ctx context.Context, t *asynq.Task) (err error) {
	var p tasks.MediaProcessPayload
	if unmarshalErr := json.Unmarshal(t.Payload(), &p); unmarshalErr != nil {
		return fmt.Errorf("%w: unmarshal compress payload: %s", asynq.SkipRetry, unmarshalErr)
	}

	id, parseErr := uuid.Parse(p.MediaID)
	if parseErr != nil {
		return fmt.Errorf("%w: invalid media id: %s", asynq.SkipRetry, parseErr)
	}

	defer func() {
		if err != nil {
			retried, retryOK := asynq.GetRetryCount(ctx)
			maxRetry, maxOK := asynq.GetMaxRetry(ctx)
			if retryOK && maxOK && retried >= maxRetry {
				_ = h.repo.UpdateStatus(ctx, id, media.StatusFailed)
			}
		}
	}()

	rc, err := h.storage.Download(ctx, p.Bucket, p.RawPath)
	if err != nil {
		return fmt.Errorf("download raw: %w", err)
	}
	defer rc.Close()

	img, err := imaging.Decode(rc)
	if err != nil {
		return fmt.Errorf("%w: decode image: %s", asynq.SkipRetry, err)
	}

	var buf bytes.Buffer
	if err = imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(compressJPEGQuality)); err != nil {
		return fmt.Errorf("encode compressed: %w", err)
	}

	compressedPath := compressedPrefix + p.MediaID + ".jpg"
	data := buf.Bytes()

	if err = h.storage.Upload(ctx, p.Bucket, compressedPath, bytes.NewReader(data), int64(len(data)), "image/jpeg"); err != nil {
		return fmt.Errorf("upload compressed: %w", err)
	}

	if err = h.repo.UpdateCompressedPath(ctx, id, compressedPath); err != nil {
		return fmt.Errorf("update compressed path: %w", err)
	}

	if err = h.repo.FinalizeIfComplete(ctx, id); err != nil {
		return fmt.Errorf("finalize check: %w", err)
	}

	return nil
}
