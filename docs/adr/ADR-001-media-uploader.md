# ADR-001: Media Uploader Service

**Date:** 2026-05-17
**Status:** Approved

---

## Context

Need a media upload service where users upload images via multipart HTTP. Raw files go to MinIO (S3-compatible). Three async processing jobs run in parallel after upload. Metadata and processing state stored in SQLite.

---

## Decisions

### 1. Upload Flow — Synchronous MinIO, Async Processing

**Decision:** Upload raw image to MinIO synchronously in the request handler. Return 202 + media ID immediately. Enqueue 3 parallel asynq tasks for processing.

**Rejected:** Async MinIO upload (would require temp local storage on server disk, not feasible).

**Consequence:** Request path blocks on MinIO write (~50–200ms). Acceptable for 20MB max images.

---

### 2. Storage Interface — Swappable Backend

**Decision:** Introduce `ports.Storage` interface wrapping MinIO SDK. All feature code depends on the interface, not the concrete MinIO client.

```go
type Storage interface {
    Upload(ctx context.Context, bucket, objectName string, reader io.Reader, size int64, contentType string) error
    Download(ctx context.Context, bucket, objectName string) (io.ReadCloser, error)
    Delete(ctx context.Context, bucket, objectName string) error
    PresignedGetURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error)
    PresignedPutURL(ctx context.Context, bucket, objectName string, expires time.Duration) (string, error)
}
```

**Rationale:** MinIO may be replaced with AWS S3, GCS, or Cloudflare R2 in the future. Interface makes swap a 1-file change.

**Pre-signed URLs:** `PresignedGetURL` generates a time-limited URL for clients to download a file directly from storage (bypasses the API server). `PresignedPutURL` generates a time-limited URL for clients to upload directly to storage without streaming through the API server. Both are useful for future features (e.g., direct browser uploads, CDN-friendly asset serving). To re-implement on any S3-compatible backend: use `PresignedGetObject` / `PresignedPutObject` from the SDK.

---

### 3. Queue Tasks — 3 Parallel Tasks, Coordinator Pattern

**Decision:** Enqueue 3 tasks in parallel after upload:
- `media:compress` — compress to 70% quality, save to `compressed/<id>.<ext>`
- `media:thumbnail` — generate 150×150px thumbnail, save to `thumbnails/<id>.jpg`
- `media:webp` — convert to WebP, save to `webp/<id>.webp`

Each task:
1. Downloads raw from MinIO
2. Processes image
3. Uploads result to MinIO under its prefix
4. Updates its own path column in SQLite
5. Checks if all 3 path columns are non-null → if yes, sets `status = success`

**Status transitions:** `processing` → `success` (all 3 done) or `failed` (any task exhausts retries).

**Rejected:** Sequential chain (slower, compress blocks thumbnail). Finalize task (extra complexity, same SQLite check).

**Rationale:** SQLite single-writer serializes the final status update check — no race condition.

---

### 4. SQLite Schema — media_metadata

**Decision:**

```sql
CREATE TABLE media_metadata (
    id                TEXT PRIMARY KEY,         -- UUIDv7
    title             TEXT NOT NULL DEFAULT '',
    original_file_name TEXT NOT NULL,
    file_path         TEXT NOT NULL,            -- raw: raw/<id>.<ext>
    compressed_path   TEXT,                     -- compressed/<id>.<ext>
    thumbnail_path    TEXT,                     -- thumbnails/<id>.jpg
    webp_path         TEXT,                     -- webp/<id>.webp
    status            TEXT NOT NULL DEFAULT 'processing', -- processing|success|failed
    created_at        DATETIME NOT NULL,
    updated_at        DATETIME NOT NULL,
    deleted_at        DATETIME                  -- soft delete
);
```

**Rationale:** `compressed_path`, `thumbnail_path`, `webp_path` nullable — set when task completes. Coordinator checks all 3 non-null.

---

### 5. Accepted Formats — JPEG and PNG Only

**Decision:** Accept `image/jpeg` and `image/png` only. Validate by MIME type sniffing (first 512 bytes), not file extension. Max file size: 20MB.

**Rejected:** GIF (loses animation in WebP/thumbnail conversion). Video (separate concern, different toolchain).

**Library:** `gabriel-vasile/mimetype` — already in `go.sum`.

---

### 6. Image Processing Libraries

**Decision:**
- Thumbnail + JPEG compression: `github.com/disintegration/imaging`
- WebP encoding: `github.com/chai2010/webp`

**Rationale:** Go stdlib has no WebP encoder. `imaging` handles resize and JPEG quality cleanly.

---

### 7. Thumbnail Dimensions — 150×150

**Decision:** 150×150px, aspect ratio preserved via fit (not crop/distort). Standard web thumbnail size.

---

### 8. Feature Structure — Scaffold + SQLC

**Decision:** Use `make feature name=media` scaffold to generate feature skeleton. Use SQLC for type-safe query generation. Migration adds `media_metadata` table.

**MinIO infra:** New file `app/infra/storage/minio.go` implementing `ports.Storage`. Added to `Container`.

---

## File Layout

```
app/
├── features/media/
│   ├── model.go          -- MediaMetadata domain model
│   ├── dto.go            -- UploadRequest, UploadResponse
│   ├── errors.go         -- ErrUnsupportedFormat, ErrFileTooLarge
│   ├── repository.go     -- Repository interface
│   ├── service.go        -- Service interface + impl
│   ├── handler.go        -- POST /api/v1/media/upload
│   └── routes.go         -- route registration
├── infra/
│   ├── storage/
│   │   └── minio.go      -- ports.Storage implementation
│   ├── database/media/
│   │   └── sqlc_repository.go  -- SQLC-generated repo impl
│   └── queue/
│       ├── tasks/
│       │   └── media.go  -- task type constants + payloads
│       └── handlers/
│           ├── media_compress.go
│           ├── media_thumbnail.go
│           └── media_webp.go
└── shared/ports/
    └── storage.go        -- Storage interface
```

---

## MinIO Bucket Structure

```
bucket: media (configurable via env MINIO_BUCKET)
  raw/<uuid>.<ext>
  compressed/<uuid>.<ext>
  thumbnails/<uuid>.jpg
  webp/<uuid>.webp
```

---

## New Config Fields

```
MINIO_ENDPOINT      -- e.g. localhost:9000
MINIO_ACCESS_KEY
MINIO_SECRET_KEY
MINIO_BUCKET        -- default: media
MINIO_USE_SSL       -- default: false
```

---

## API

```
POST /api/v1/media/upload
Content-Type: multipart/form-data

Fields:
  file   (required) -- image file, JPEG or PNG, max 20MB
  title  (optional) -- human-readable label

Response 202:
{
  "data": {
    "id": "<uuidv7>",
    "status": "processing"
  }
}
```

---

## Open Questions (Resolved)

| Question | Decision |
|----------|----------|
| 4th queue task? | No 4th task — raw upload is sync; 3 processing tasks only |
| Where processed files go? | MinIO under prefixed paths |
| Video support? | Image-only now; video deferred |
| Thumbnail size? | 150×150px, aspect ratio preserved |
| Accepted formats? | JPEG and PNG only, MIME validated |
| Partial failure status? | Each task updates own path; last task to finish sets `success` |
