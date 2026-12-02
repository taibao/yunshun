# 后端镜像：构建上下文为仓库根目录，见 deploy/docker-compose.app.yml
FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/yunshu-server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/yunshu-migrate ./cmd/migrate

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget && \
    adduser -D -H -u 10001 app

WORKDIR /app
COPY --from=builder /out/yunshu-server /app/yunshu-server
COPY --from=builder /out/yunshu-migrate /app/yunshu-migrate
COPY --from=builder /src/migrations /app/migrations
COPY --from=builder /src/prompts /app/prompts

ENV APP_ENV=prod \
    APP_PORT=8080 \
    TZ=Asia/Shanghai

USER app
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1

ENTRYPOINT ["/app/yunshu-server"]
