FROM golang:1.26-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go install github.com/swaggo/swag/cmd/swag@v1.16.6

COPY . .
RUN swag init -g cmd/main.go -o docs/swagger --parseDependency --parseInternal
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/main.go

FROM alpine:3.20 AS final

RUN apk add --no-cache ca-certificates \
    && addgroup -S app && adduser -S app -G app -u 10001 \
    && mkdir -p /data && chown app:app /data

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/app/infra/database/migrations ./app/infra/database/migrations

USER 10001:10001

EXPOSE 8080

CMD ["/app/server"]
