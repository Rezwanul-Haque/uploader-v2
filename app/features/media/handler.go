package media

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"uploader/app/shared/apperror"
	"uploader/app/shared/response"
)

const maxUploadSize = 20 << 20 // 20MB

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// Upload godoc
// @Summary     Upload a media file
// @Tags        media
// @Accept      multipart/form-data
// @Produce     json
// @Param       file   formData  file    true  "Image file (JPEG or PNG, max 20MB)"
// @Param       title  formData  string  false "Optional title"
// @Success     202    {object}  response.Response{data=media.UploadResponse}
// @Failure     400    {object}  response.Response
// @Failure     422    {object}  response.Response
// @Router      /api/v1/media/upload [post]
func (h *Handler) Upload(c echo.Context) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, apperror.New(http.StatusBadRequest, "file field is required"))
	}
	if fh.Size > maxUploadSize {
		return response.Error(c, apperror.New(http.StatusRequestEntityTooLarge, "file exceeds the 20MB size limit"))
	}

	f, err := fh.Open()
	if err != nil {
		return response.Error(c, err)
	}
	defer f.Close()

	req := &UploadRequest{
		Title:            c.FormValue("title"),
		OriginalFileName: fh.Filename,
		Size:             fh.Size,
		Reader:           f,
	}

	resp, err := h.svc.Upload(c.Request().Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrUnsupportedFormat):
			return response.Error(c, apperror.New(http.StatusUnprocessableEntity, err.Error()))
		case errors.Is(err, ErrFileTooLarge):
			return response.Error(c, apperror.New(http.StatusRequestEntityTooLarge, err.Error()))
		default:
			return response.Error(c, err)
		}
	}

	return c.JSON(http.StatusAccepted, response.Response{Success: true, Data: resp})
}

// Get godoc
// @Summary     Get a presigned URL for a media file
// @Tags        media
// @Produce     json
// @Param       id      path   string  true  "Media ID"
// @Param       variant query  string  false "Variant: raw (default), compressed, thumbnail, webp"
// @Success     200     {object}  response.Response{data=media.GetURLResponse}
// @Failure     400     {object}  response.Response
// @Failure     404     {object}  response.Response
// @Failure     202     {object}  response.Response
// @Router      /api/v1/media/{id} [get]
func (h *Handler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, apperror.New(http.StatusBadRequest, "invalid media ID"))
	}

	resp, err := h.svc.GetURL(c.Request().Context(), id, c.QueryParam("variant"))
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			return response.Error(c, apperror.New(http.StatusNotFound, err.Error()))
		case errors.Is(err, ErrVariantNotReady):
			return response.Error(c, apperror.New(http.StatusAccepted, err.Error()))
		case errors.Is(err, ErrInvalidVariant):
			return response.Error(c, apperror.New(http.StatusBadRequest, err.Error()))
		default:
			return response.Error(c, err)
		}
	}

	return c.JSON(http.StatusOK, response.Response{Success: true, Data: resp})
}
