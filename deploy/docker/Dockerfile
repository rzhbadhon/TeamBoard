# syntax=docker/dockerfile:1

# Build the frontend first; Vite output is embedded by the Go build below.
FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26.12-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
RUN go build -trimpath -ldflags="-s -w" -o /teamboard ./cmd/teamboard \
 && mkdir -p /data/uploads /data/backups \
 && chown -R 65532:65532 /data

# A single static binary on a distroless, non-root base.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /teamboard /teamboard
COPY --from=build --chown=65532:65532 /data /data

ENV TEAMBOARD_ENV=production \
    TEAMBOARD_HOST=0.0.0.0 \
    TEAMBOARD_PORT=8080 \
    TEAMBOARD_DB_PATH=/data/teamboard.db \
    TEAMBOARD_UPLOAD_DIR=/data/uploads \
    TEAMBOARD_SECURE_COOKIES=false

VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/teamboard", "healthcheck"]
ENTRYPOINT ["/teamboard"]
CMD ["serve"]
