#!/usr/bin/env bash
# 从 MinIO 官方源码构建本地 Docker 镜像。
#
# 背景：MinIO 已下架 Docker Hub 镜像与 dl.min.io 二进制，镜像站无法直接拉取；
# 本脚本在本地编译后生成 minio/minio:latest 与 minio/mc:latest，供 docker-compose 使用。
#
# 用法：bash scripts/build-minio-images.sh
set -euo pipefail

MINIO_TAG="${MINIO_TAG:-RELEASE.2025-10-15T17-29-55Z}"
MC_TAG="${MC_TAG:-RELEASE.2025-08-13T08-35-41Z}"
GOPROXY_ADDR="${GOPROXY_ADDR:-https://goproxy.cn,direct}"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

build_binary() {
  local repo="$1" tag="$2" out="$3"
  local dir="$WORK/$repo"
  mkdir -p "$dir"
  echo ">>> 下载 $repo@$tag"
  curl -L --fail -o "$dir/src.tar.gz" "https://github.com/minio/$repo/archive/refs/tags/$tag.tar.gz"
  tar -xzf "$dir/src.tar.gz" -C "$dir" --strip-components=1
  echo ">>> 编译 $repo"
  (
    cd "$dir"
    GOTOOLCHAIN=auto GOPROXY="$GOPROXY_ADDR" CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w" -o "$out" .
  )
}

echo ">>> 编译 minio 服务端"
build_binary minio "$MINIO_TAG" "$WORK/minio"
echo ">>> 编译 mc 客户端"
build_binary mc "$MC_TAG" "$WORK/mc"

echo ">>> 构建 docker 镜像"
mkdir -p "$WORK/minio-image" "$WORK/mc-image"
cp "$WORK/minio" "$WORK/minio-image/minio"
cp "$WORK/mc" "$WORK/mc-image/mc"

cat > "$WORK/minio-image/Dockerfile" <<'EOF'
FROM alpine:3.20
RUN apk add --no-cache ca-certificates curl tzdata && adduser -D -H -u 10001 minio
COPY minio /usr/bin/minio
RUN mkdir -p /data && chown -R minio:minio /data
USER minio
EXPOSE 9000 9001
ENTRYPOINT ["/usr/bin/minio"]
EOF

cat > "$WORK/mc-image/Dockerfile" <<'EOF'
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY mc /usr/bin/mc
ENTRYPOINT ["/usr/bin/mc"]
EOF

docker build -t minio/minio:latest "$WORK/minio-image"
docker build -t minio/mc:latest "$WORK/mc-image"

echo ">>> 完成：minio/minio:latest、minio/mc:latest"
