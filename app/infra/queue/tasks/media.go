package tasks

const (
	TypeMediaCompress  = "media:compress"
	TypeMediaThumbnail = "media:thumbnail"
	TypeMediaWebp      = "media:webp"
)

type MediaProcessPayload struct {
	MediaID  string `json:"media_id"`
	RawPath  string `json:"raw_path"`
	Bucket   string `json:"bucket"`
	MimeType string `json:"mime_type"`
}
