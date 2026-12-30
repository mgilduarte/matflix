# ---------- Build ----------
FROM node:24-alpine AS builder
WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

# ---------- Production ----------
FROM golang:1.27-alpine AS builder-go
RUN apk add --no-cache ffmpeg git ca-certificates tzdata
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY --from=builder /app/dist /src/web/dist
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w -X main.version=mvp-$(git rev-parse --short HEAD 2>/dev/null || echo 'local')" -o /matflix ./cmd/matflix

FROM alpine:3.22
RUN apk add --no-cache ffmpeg su-exec ca-certificates tzdata
RUN addgroup -g 1000 matflix && adduser -D -u 1000 -G matflix matflix
COPY --from=builder-go /matflix /usr/local/bin/matflix
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod 755 /entrypoint.sh /usr/local/bin/matflix && sed -i 's/\r$//' /entrypoint.sh
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s \
  CMD wget -q -O- http://localhost:8080/api/health || exit 1
USER 1000:1000
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/entrypoint.sh"]
CMD ["matflix"]