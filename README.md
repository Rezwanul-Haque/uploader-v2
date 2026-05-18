# Uploader

A production-ready media upload service built in Go. Upload images via REST API, process them asynchronously into compressed, thumbnail, and WebP variants, store them in MinIO, and retrieve presigned URLs for direct browser access. Includes a bulk importer CLI for seeding achievements from a CSV + image folder.

---

## What It Does

- **Upload images** (JPEG/PNG, up to 20 MB) via a REST endpoint
- **Process asynchronously**: compression (70% quality JPEG), 150×150 thumbnail, WebP conversion — all queued in Redis and executed by background workers
- **Store everything in MinIO** (S3-compatible object storage) under prefix-separated folders (`raw/`, `compressed/`, `thumbnails/`, `webp/`)
- **Return presigned URLs** for time-limited direct browser access to any variant
- **Bulk import achievements** from a CSV + image directory, mapping each achievement logo through the same media pipeline
- **Visualize the queue** via Asynqmon dashboard at `http://localhost:8081`

---

## How It Works

### Architecture

Clean Architecture + Vertical Slice. Each feature owns its handler, service, and domain interfaces. Infrastructure (SQLite, MinIO, Redis/asynq) is injected at bootstrap — features never import infra directly.

```
HTTP request
  └── Echo handler
        └── Service (business logic)
              ├── Repository interface → SQLite via SQLC
              ├── Storage interface   → MinIO
              └── QueueClient interface → asynq (Redis)

asynq workers (background)
  └── CompressHandler  → download raw → encode JPEG 70% → upload compressed/
  └── ThumbnailHandler → download raw → resize 150×150  → upload thumbnails/
  └── WebpHandler      → download raw → encode WebP 80% → upload webp/
```

### Request flow (upload)

1. `POST /api/v1/media/upload` — multipart form with `file` + `title`
2. Handler detects MIME type, validates format (JPEG/PNG) and size
3. Raw file uploaded to MinIO at `raw/{uuid}.jpg`
4. Record inserted into `media_metadata` (SQLite) with `status=processing`
5. Three asynq tasks enqueued: compress, thumbnail, webp
6. Response: `202 Accepted` with the media UUID

Workers pick up the tasks from Redis, process the image, write the output path back to `media_metadata`, and mark `status=success` once all three variants exist.

### Presigned URL flow

```
GET /api/v1/media/{id}?variant=webp
  └── look up media_metadata by UUID
  └── get webp_path from DB
  └── call MinIO PresignedGetObject (1h expiry)
  └── return URL signed with public hostname → browser fetches directly
```

Supported variants: `raw`, `compressed`, `thumbnail`, `webp`.

### Project structure

```
uploader/
├── cmd/
│   ├── main.go                          # server entry point
│   └── importer/
│       ├── main.go                      # Cobra CLI — achievements importer
│       └── csv.go                       # CSV parsing logic
│
├── app/
│   ├── bootstrap/                       # wiring: container, Echo, routes
│   ├── features/
│   │   ├── health/                      # GET /health
│   │   ├── media/                       # upload + presigned URL API
│   │   └── achievement/                 # achievement domain model + repository interface
│   │
│   └── infra/
│       ├── database/
│       │   ├── migrations/              # SQL migration files (embedded into binary)
│       │   ├── queries/                 # SQLC query files
│       │   ├── generated/               # SQLC-generated Go code (do not edit)
│       │   ├── media/                   # media repository (SQLC)
│       │   └── achievement/             # achievement repository (SQLC)
│       ├── queue/
│       │   ├── client.go                # asynq client (enqueue tasks)
│       │   ├── server.go                # asynq server (run workers)
│       │   └── handlers/                # compress / thumbnail / webp workers
│       ├── storage/
│       │   └── minio.go                 # MinIO client (dual: internal + presign)
│       ├── cache/                       # Redis cache
│       ├── logger/                      # zerolog structured logger
│       └── middleware/                  # request logger, body limit
│
└── docker/Dockerfile                    # multi-stage CGO-enabled Alpine build
```

### Stack

| | |
|---|---|
| Language | Go 1.26 |
| HTTP | Echo v4 |
| Database | SQLite (`modernc.org/sqlite`, WAL mode, no CGO) |
| Queries | SQLC v1.31.1 |
| Migrations | golang-migrate (embedded via `embed.FS`) |
| Object Storage | MinIO (S3-compatible) |
| Queue / Workers | asynq (Redis-backed) |
| Image Processing | `disintegration/imaging` (resize, JPEG encode) |
| WebP encoding | `chai2010/webp` (CGO) |
| Queue Dashboard | Asynqmon |
| Logging | zerolog (structured) |
| Config | godotenv |
| Container | Docker + docker-compose |

---

## How to Run

### Prerequisites

- Docker and Docker Compose

### 1. Clone and configure

```bash
git clone <repo-url>
cd uploader
cp .env.example .env   # or create .env from the table below
```

Minimum `.env`:

```env
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_PUBLIC_URL=http://localhost:9000
```

### 2. Start all services

```bash
docker compose up --build -d
```

This starts:

| Service | URL | Description |
|---|---|---|
| API | `http://localhost:8080` | REST API + background workers |
| MinIO | `http://localhost:9000` | Object storage |
| MinIO Console | `http://localhost:9001` | MinIO UI (login: `minioadmin` / `minioadmin`) |
| Asynqmon | `http://localhost:8081` | Queue dashboard (login: `admin` / `admin`) |

Migrations run automatically on startup (`RUN_MIGRATIONS=true` is set in docker-compose).

### 3. Upload an image

```bash
curl -X POST http://localhost:8080/api/v1/media/upload \
  -F "file=@/path/to/photo.jpg" \
  -F "title=My Photo"
```

```json
{
  "success": true,
  "data": { "id": "019e38aa-...", "status": "processing" }
}
```

### 4. Get a presigned URL

After a few seconds the workers finish. Fetch a variant:

```bash
# WebP version
curl "http://localhost:8080/api/v1/media/019e38aa-...?variant=webp"

# Compressed JPEG
curl "http://localhost:8080/api/v1/media/019e38aa-...?variant=compressed"

# 150x150 thumbnail
curl "http://localhost:8080/api/v1/media/019e38aa-...?variant=thumbnail"

# Original
curl "http://localhost:8080/api/v1/media/019e38aa-...?variant=raw"
```

Response while still processing:

```json
{ "success": false, "error": "requested variant is not yet ready" }
```

Response when ready:

```json
{
  "success": true,
  "data": {
    "id": "019e38aa-...",
    "variant": "webp",
    "url": "http://localhost:9000/media/webp/019e38aa-....webp?X-Amz-Signature=...",
    "status": "success"
  }
}
```

Open the `url` directly in a browser to view the image.

### 5. Run locally (without Docker)

Requires MinIO and Redis running locally.

```bash
go mod download

export DB_PATH=./data.db
export REDIS_ADDR=localhost:6379
export MINIO_ENDPOINT=localhost:9000
export MINIO_ACCESS_KEY=minioadmin
export MINIO_SECRET_KEY=minioadmin
export MINIO_PUBLIC_URL=http://localhost:9000
export RUN_MIGRATIONS=true

go run ./cmd/main.go
```

---

## Achievements Bulk Importer

Import achievements with logo images from a directory.

### Directory layout

```
data/achievements/
  achievements.csv     # CSV with headers: id,title,description,filename
  P001.jpg
  P002.jpg
  P003.png
```

### CSV format

```csv
id,title,description,filename
001,Speed Runner,Complete a level in under 60 seconds,P001.jpg
002,Night Owl,Log in after midnight,P002.jpg
003,Centurion,Complete 100 tasks,P003.png
```

`filename` must match an image file in the same directory. Missing files are skipped with a warning; import continues.

### Build and run

```bash
go build -o bin/importer ./cmd/importer/

./bin/importer achievements --dir ./data/achievements
```

Output:

```
  imported [001] Speed Runner
  imported [002] Night Owl
  [warn] image not found in photos folder: P003.png
  skip [003]: image not found: P003.png

done — imported: 2  skipped: 1
```

- Reads the same env vars as the server (DB path, MinIO, Redis).
- Each imported image goes through the same compress/thumbnail/WebP pipeline automatically.
- Re-running is safe — rows already in the DB (matched by `id`) are skipped.
- Retrieve any achievement logo via `GET /api/v1/media/{logo_media_id}?variant=webp`.

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `8080` | HTTP server port |
| `DB_PATH` | `./data.db` | SQLite database file path |
| `LOG_LEVEL` | `info` | Log level (`debug`/`info`/`warn`/`error`) |
| `RUN_MIGRATIONS` | `false` | Auto-run migrations on startup |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password |
| `REDIS_DB` | `0` | Redis DB index (cache) |
| `QUEUE_DB` | `1` | Redis DB index (asynq queue) |
| `QUEUE_CONCURRENCY` | `10` | Max concurrent worker goroutines |
| `MINIO_ENDPOINT` | `localhost:9000` | MinIO host:port for internal ops (no scheme) |
| `MINIO_PUBLIC_URL` | _(empty)_ | Public base URL for presigned URLs (e.g. `http://localhost:9000`) |
| `MINIO_ACCESS_KEY` | `minioadmin` | MinIO access key |
| `MINIO_SECRET_KEY` | `minioadmin` | MinIO secret key |
| `MINIO_BUCKET` | `media` | MinIO bucket name |
| `MINIO_USE_SSL` | `false` | Use HTTPS for internal MinIO connection |

> **Docker note:** Set `MINIO_ENDPOINT=minio:9000` (container DNS) and `MINIO_PUBLIC_URL=http://localhost:9000` (browser-accessible). The dual-client setup ensures presigned URLs are signed with the public hostname so they work from a browser.

---

## API Reference

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Health check (DB + Redis ping) |
| `POST` | `/api/v1/media/upload` | Upload image (multipart: `file`, `title`) — max 20 MB |
| `GET` | `/api/v1/media/:id` | Get presigned URL (`?variant=raw\|compressed\|thumbnail\|webp`) |

---

## Tests

```bash
go test ./...
```

All tests use in-memory SQLite — no external services required.
