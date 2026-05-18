package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"uploader/app/features/media"
	"uploader/app/infra/queue/handlers"
	"uploader/app/infra/queue/tasks"
)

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

// --- mock repo ---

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

// fakeJPEGBody returns an io.ReadCloser containing a minimal valid JPEG image.
func fakeJPEGBody(t *testing.T) io.ReadCloser {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return io.NopCloser(&buf)
}

func makeTask(t *testing.T, taskType string, mediaID, rawPath string) *asynq.Task {
	t.Helper()
	p := tasks.MediaProcessPayload{
		MediaID:  mediaID,
		RawPath:  rawPath,
		Bucket:   "media",
		MimeType: "image/jpeg",
	}
	data, err := json.Marshal(p)
	require.NoError(t, err)
	return asynq.NewTask(taskType, data)
}

func TestCompressHandler_Process_Success(t *testing.T) {
	stor := new(mockStorage)
	repo := new(mockRepo)
	h := handlers.NewCompressHandler(stor, repo)

	id, err := uuid.NewV7()
	require.NoError(t, err)
	rawPath := "raw/" + id.String() + ".jpg"

	stor.On("Download", mock.Anything, "media", rawPath).Return(fakeJPEGBody(t), nil)
	stor.On("Upload", mock.Anything, "media", "compressed/"+id.String()+".jpg", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	repo.On("UpdateCompressedPath", mock.Anything, id, "compressed/"+id.String()+".jpg").Return(nil)
	repo.On("FinalizeIfComplete", mock.Anything, id).Return(nil)

	task := makeTask(t, tasks.TypeMediaCompress, id.String(), rawPath)
	err = h.Process(context.Background(), task)
	require.NoError(t, err)

	stor.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestThumbnailHandler_Process_Success(t *testing.T) {
	stor := new(mockStorage)
	repo := new(mockRepo)
	h := handlers.NewThumbnailHandler(stor, repo)

	id, err := uuid.NewV7()
	require.NoError(t, err)
	rawPath := "raw/" + id.String() + ".jpg"

	stor.On("Download", mock.Anything, "media", rawPath).Return(fakeJPEGBody(t), nil)
	stor.On("Upload", mock.Anything, "media", "thumbnails/"+id.String()+".jpg", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	repo.On("UpdateThumbnailPath", mock.Anything, id, "thumbnails/"+id.String()+".jpg").Return(nil)
	repo.On("FinalizeIfComplete", mock.Anything, id).Return(nil)

	task := makeTask(t, tasks.TypeMediaThumbnail, id.String(), rawPath)
	err = h.Process(context.Background(), task)
	require.NoError(t, err)

	stor.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestWebpHandler_Process_Success(t *testing.T) {
	stor := new(mockStorage)
	repo := new(mockRepo)
	h := handlers.NewWebpHandler(stor, repo)

	id, err := uuid.NewV7()
	require.NoError(t, err)
	rawPath := "raw/" + id.String() + ".jpg"

	stor.On("Download", mock.Anything, "media", rawPath).Return(fakeJPEGBody(t), nil)
	stor.On("Upload", mock.Anything, "media", "webp/"+id.String()+".webp", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	repo.On("UpdateWebpPath", mock.Anything, id, "webp/"+id.String()+".webp").Return(nil)
	repo.On("FinalizeIfComplete", mock.Anything, id).Return(nil)

	task := makeTask(t, tasks.TypeMediaWebp, id.String(), rawPath)
	err = h.Process(context.Background(), task)
	require.NoError(t, err)

	stor.AssertExpectations(t)
	repo.AssertExpectations(t)
}

