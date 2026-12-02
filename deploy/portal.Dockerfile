# 学员前台镜像：构建上下文为仓库根目录
FROM node:22-alpine AS builder

RUN corepack enable
WORKDIR /app

COPY frontend/package.json frontend/pnpm-workspace.yaml ./
COPY frontend/portal/package.json portal/package.json
COPY frontend/admin/package.json admin/package.json
COPY frontend/packages/shared/package.json packages/shared/package.json
COPY frontend/pnpm-lock.yaml* ./
RUN pnpm install --no-frozen-lockfile

COPY frontend/ ./
RUN pnpm --filter @yunshu/portal build

FROM nginx:1.27-alpine
COPY deploy/nginx/portal.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/portal/dist /usr/share/nginx/html
EXPOSE 80
