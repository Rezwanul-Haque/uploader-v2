package ports

import "context"

type QueueClient interface {
	EnqueueMediaCompress(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error
	EnqueueMediaThumbnail(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error
	EnqueueMediaWebp(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error
	Close() error
}
