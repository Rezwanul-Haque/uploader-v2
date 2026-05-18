package media_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"uploader/app/features/media"
	"uploader/app/shared/response"
)

type mockService struct{ mock.Mock }

func (m *mockService) GetURL(ctx context.Context, id uuid.UUID, variant string) (*media.GetURLResponse, error) {
	args := m.Called(ctx, id, variant)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*media.GetURLResponse), args.Error(1)
}

func (m *mockService) Upload(ctx context.Context, req *media.UploadRequest) (*media.UploadResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*media.UploadResponse), args.Error(1)
}

func buildMultipartRequest(t *testing.T, filename string, content []byte) *http.Request {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, err := w.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = fw.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.WriteField("title", "Test Title"))
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/media/upload", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func TestHandler_Upload_MissingFile(t *testing.T) {
	e := echo.New()
	svc := new(mockService)
	h := media.NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/media/upload", nil)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=xxxx")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.Upload(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Upload_Success(t *testing.T) {
	e := echo.New()
	svc := new(mockService)
	h := media.NewHandler(svc)

	jpegHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	content := append(jpegHeader, bytes.Repeat([]byte("x"), 100)...)

	req := buildMultipartRequest(t, "photo.jpg", content)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	id, _ := uuid.NewV7()
	svc.On("Upload", mock.Anything, mock.MatchedBy(func(r *media.UploadRequest) bool {
		return r.Title == "Test Title" && r.OriginalFileName == "photo.jpg"
	})).Return(&media.UploadResponse{ID: id, Status: media.StatusProcessing}, nil)

	err := h.Upload(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, rec.Code)

	var resp response.Response
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.True(t, resp.Success)
	svc.AssertExpectations(t)
}
