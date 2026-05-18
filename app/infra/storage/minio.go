package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"uploader/app/shared/config"
	"uploader/app/shared/ports"
)

type MinIOStorage struct {
	client        *minio.Client // internal: used for upload/download/delete
	presignClient *minio.Client // public-facing: used only for presigned URL generation
}

var _ ports.Storage = (*MinIOStorage)(nil)

func NewMinIOStorage(cfg *config.Config) (*MinIOStorage, error) {
	client, err := minio.New(cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.MinIOBucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket %q: %w", cfg.MinIOBucket, err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.MinIOBucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket %q: %w", cfg.MinIOBucket, err)
		}
	}

	// Build a separate client for presigned URL generation using the public URL.
	// Presigned URLs embed the host in the signature — the client the browser
	// hits must match the host the URL was signed with.
	presignClient := client
	if cfg.MinIOPublicURL != "" {
		pub, err := url.Parse(cfg.MinIOPublicURL)
		if err != nil {
			return nil, fmt.Errorf("parse MINIO_PUBLIC_URL: %w", err)
		}
		pc, err := minio.New(pub.Host, &minio.Options{
			Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
			Secure: pub.Scheme == "https",
			Region: "us-east-1", // skip region-discovery HTTP call against public URL (unreachable from inside Docker)
		})
		if err != nil {
			return nil, fmt.Errorf("minio presign client: %w", err)
		}
		presignClient = pc
	}

	return &MinIOStorage{client: client, presignClient: presignClient}, nil
}

func (s *MinIOStorage) Upload(ctx context.Context, bucket, objectName string, reader io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, bucket, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *MinIOStorage) Download(ctx context.Context, bucket, objectName string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

func (s *MinIOStorage) Delete(ctx context.Context, bucket, objectName string) error {
	return s.client.RemoveObject(ctx, bucket, objectName, minio.RemoveObjectOptions{})
}

func (s *MinIOStorage) PresignedGetURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error) {
	u, err := s.presignClient.PresignedGetObject(ctx, bucket, objectName, expires, url.Values{})
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (s *MinIOStorage) PresignedPutURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error) {
	u, err := s.presignClient.PresignedPutObject(ctx, bucket, objectName, expires)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
