package media_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"uploader/app/features/media"
)

// --- mock repository ---

type mockRepo struct{ mock.Mock }

func (m *mockRepo) Insert(ctx context.Context, mm *media.MediaMetadata) error {
	return m.Called(ctx, mm).Error(0)
}
func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*media.MediaMetadata, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*media.MediaMetadata), args.Error(1)
}
func (m *mockRepo) UpdateCompressedPath(ctx context.Context, id uuid.UUID, path string) error {
	return m.Called(ctx, id, path).Error(0)
}
func (m *mockRepo) UpdateThumbnailPath(ctx context.Context, id uuid.UUID, path string) error {
	return m.Called(ctx, id, path).Error(0)
}
func (m *mockRepo) UpdateWebpPath(ctx context.Context, id uuid.UUID, path string) error {
	return m.Called(ctx, id, path).Error(0)
}
func (m *mockRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status media.Status) error {
	return m.Called(ctx, id, status).Error(0)
}
func (m *mockRepo) FinalizeIfComplete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

// --- mock storage ---

type mockStorage struct{ mock.Mock }

func (m *mockStorage) Upload(ctx context.Context, bucket, objectName string, reader io.Reader, size int64, contentType string) error {
	return m.Called(ctx, bucket, objectName, reader, size, contentType).Error(0)
}
func (m *mockStorage) Download(ctx context.Context, bucket, objectName string) (io.ReadCloser, error) {
	args := m.Called(ctx, bucket, objectName)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}
func (m *mockStorage) Delete(ctx context.Context, bucket, objectName string) error {
	return m.Called(ctx, bucket, objectName).Error(0)
}
func (m *mockStorage) PresignedGetURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error) {
	args := m.Called(ctx, bucket, objectName, expires)
	return args.String(0), args.Error(1)
}
func (m *mockStorage) PresignedPutURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error) {
	args := m.Called(ctx, bucket, objectName, expires)
	return args.String(0), args.Error(1)
}

// --- mock queue ---

type mockQueue struct{ mock.Mock }

func (m *mockQueue) EnqueueSendEmail(ctx context.Context, to, subject, body string) error {
	return m.Called(ctx, to, subject, body).Error(0)
}
func (m *mockQueue) EnqueueExampleTask(ctx context.Context, userID, message string) error {
	return m.Called(ctx, userID, message).Error(0)
}
func (m *mockQueue) EnqueueMediaCompress(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	return m.Called(ctx, mediaID, rawPath, bucket, mimeType).Error(0)
}
func (m *mockQueue) EnqueueMediaThumbnail(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	return m.Called(ctx, mediaID, rawPath, bucket, mimeType).Error(0)
}
func (m *mockQueue) EnqueueMediaWebp(ctx context.Context, mediaID, rawPath, bucket, mimeType string) error {
	return m.Called(ctx, mediaID, rawPath, bucket, mimeType).Error(0)
}
func (m *mockQueue) Close() error { return nil }

// fakeJPEGReader returns a reader whose first bytes are a valid JPEG magic number.
func fakeJPEGReader() io.Reader {
	// JPEG magic: FF D8 FF
	header := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	rest := strings.Repeat("x", 100)
	return io.MultiReader(bytes.NewReader(header), strings.NewReader(rest))
}

func newTestService(t *testing.T) (media.Service, *mockRepo, *mockStorage, *mockQueue) {
	t.Helper()
	repo := new(mockRepo)
	stor := new(mockStorage)
	q := new(mockQueue)
	svc := media.NewService(repo, stor, q, "media")
	return svc, repo, stor, q
}

func TestService_Upload_UnsupportedMIME(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	req := &media.UploadRequest{
		Title:            "test",
		OriginalFileName: "file.txt",
		Size:             100,
		Reader:           strings.NewReader("plain text content here"),
	}
	_, err := svc.Upload(context.Background(), req)
	assert.ErrorIs(t, err, media.ErrUnsupportedFormat)
}

func TestService_Upload_FileTooLarge(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	req := &media.UploadRequest{
		Title:            "big",
		OriginalFileName: "big.jpg",
		Size:             21 * 1024 * 1024, // 21MB — over limit
		Reader:           fakeJPEGReader(),
	}
	_, err := svc.Upload(context.Background(), req)
	assert.ErrorIs(t, err, media.ErrFileTooLarge)
}

func TestService_Upload_Success(t *testing.T) {
	svc, repo, stor, q := newTestService(t)

	stor.On("Upload", mock.Anything, "media", mock.MatchedBy(func(s string) bool {
		return len(s) > 4 // "raw/uuid.jpg"
	}), mock.Anything, int64(106), "image/jpeg").Return(nil)

	repo.On("Insert", mock.Anything, mock.AnythingOfType("*media.MediaMetadata")).Return(nil)

	q.On("EnqueueMediaCompress", mock.Anything, mock.Anything, mock.Anything, "media", "image/jpeg").Return(nil)
	q.On("EnqueueMediaThumbnail", mock.Anything, mock.Anything, mock.Anything, "media", "image/jpeg").Return(nil)
	q.On("EnqueueMediaWebp", mock.Anything, mock.Anything, mock.Anything, "media", "image/jpeg").Return(nil)

	req := &media.UploadRequest{
		Title:            "My Photo",
		OriginalFileName: "photo.jpg",
		Size:             106,
		Reader:           fakeJPEGReader(),
	}

	resp, err := svc.Upload(context.Background(), req)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, resp.ID)
	assert.Equal(t, media.StatusProcessing, resp.Status)

	stor.AssertExpectations(t)
	repo.AssertExpectations(t)
	q.AssertExpectations(t)
}
