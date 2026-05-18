package ports

import (
	"context"
	"io"
	"time"
)

type Storage interface {
	Upload(ctx context.Context, bucket, objectName string, reader io.Reader, size int64, contentType string) error
	Download(ctx context.Context, bucket, objectName string) (io.ReadCloser, error)
	Delete(ctx context.Context, bucket, objectName string) error
	PresignedGetURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error)
	PresignedPutURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error)
}
