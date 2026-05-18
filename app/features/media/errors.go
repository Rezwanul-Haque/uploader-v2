package media

import "errors"

var (
	ErrUnsupportedFormat = errors.New("only JPEG and PNG files are accepted")
	ErrFileTooLarge      = errors.New("file exceeds the 20MB size limit")
	ErrNotFound          = errors.New("media not found")
	ErrVariantNotReady   = errors.New("requested variant is not yet ready")
	ErrInvalidVariant    = errors.New("invalid variant: use raw, compressed, thumbnail, or webp")
)
