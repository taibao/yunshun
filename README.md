# 云枢智学

AI 驱动的学习平台：题库刷题、错题本、学习路线、AI 模拟面试，以及配套管理后台。

当前阶段：**工程骨架**。设计文档已完成并定稿，业务模块尚未实现。

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go 1.23 + Gin + GORM + golang-migrate |
| 认证 | JWT（学员 / 后台双 Realm）+ Redis |
| 前端 | Vue 3 + TypeScript + Vite；后台 Element Plus，前台自定义组件 |
| 数据 | MySQL 8.0 / Redis 7 / MinIO |
| AI | DeepSeek（`LlmClient` 抽象 + 适配器） |
| 部署 | Docker Compose + Nginx |

## 目录

```text
backend/    Go 服务、迁移、Prompt 模板
frontend/    pnpm workspace：portal / admin / packages/shared
deploy/      应用编排、Nginx、各镜像 Dockerfile
docs/        需求与设计文档（design/ 下为 01–05）
prototype/   HTML 页面原型（仅 UI 参照，不参与构建）
scripts/     SQL 基线与初始化脚本
```

## 本地开发

### 1. 启动基础设施

```bash
cp .env.example .env        # 按需修改密码
docker compose up -d        # MySQL(3307) / Redis(6380) / MinIO(9000/9001)
```

### 2. 初始化数据库

```bash
cd backend
go run ./cmd/migrate up     # 27 张表
make seed                   # 内置角色、权限、系统设置等初始化数据
make seed-admin             # 超级管理员；默认 admin / Admin@123456（仅本地开发）
make seed-student           # 开发学员；默认 13800138000 / Student@123456（仅本地开发）
# 自定义密码：make seed-admin ADMIN_PASSWORD='更安全的密码'
```

> `scripts/sql/schema.sql` 与 `seed.sql` 仍是可执行的全量基线；`migrations/` 是同一结构在 golang-migrate 下的版本化副本。

### 3. 启动后端

```bash
cd backend
go run ./cmd/server
# GET http://127.0.0.1:8080/healthz
# GET http://127.0.0.1:8080/readyz
```

后端配置优先级：环境变量 > `configs/config.yaml` > 默认值；启动时自动读取根目录 `.env`。
生产环境（`APP_ENV=prod`）必须设置 `JWT_ACCESS_SECRET` / `JWT_REFRESH_SECRET`。

### 4. 启动前端

```bash
cd frontend
pnpm install
pnpm dev:portal   # http://localhost:5173
pnpm dev:admin    # http://localhost:5174
```

Vite 将 `/api` 代理到 `http://127.0.0.1:8080`，可用 `VITE_PROXY_TARGET` 覆盖。

> 登录鉴权守卫默认关闭（`VITE_AUTH_GUARD` 未设置），方便在后端认证接口完成前预览页面；
> 设置 `VITE_AUTH_GUARD=true` 后启用路由守卫。

### MinIO 镜像说明

MinIO 已下架 Docker Hub 镜像与 `dl.min.io` 二进制，常见镜像站无法直接拉取。本项目通过官方源码在本地构建
`minio/minio:latest` 与 `minio/mc:latest`，`docker-compose.yml` 会直接使用本地镜像。

镜像丢失或需要升级时执行：

```bash
bash scripts/build-minio-images.sh
```

首次启动后 `minio-init` 会创建业务桶并设置匿名只读（头像/Logo 可被浏览器直接访问）。

### 5. 全容器部署

```bash
docker compose -f deploy/docker-compose.app.yml up -d --build
# 入口 http://localhost/  后台 http://localhost/admin/
```

## 已实现模块

- **认证**：学员/后台密码登录、刷新令牌轮换、注销、当前用户。
- **用户管理**：列表筛选、CRUD、启停、重置密码、批量操作、最近操作（`user:view` + `system:log_view`）。
- **角色管理**：角色 CRUD、9 组 33 项权限树、内置/超管保护、只读角色选项。
- **操作日志**：登录/注销与后台写操作审计、列表/详情、Excel 导出、清空后保留一条审计记录。
- **系统设置**：基本信息、Logo/默认头像上传（MinIO）、AI 配置（API Key AES-GCM 加密、掩码返回）与连接测试。
- **学科与阶段管理**：学科 CRUD（Emoji/主题色/排序）、统计卡、阶段 CRUD 与上下排序、名称唯一校验、关联删除校验。

后台页面位于 http://localhost:5174：`/users`、`/roles`、`/logs`、`/settings`。

## 工程约定

- 后端模块：`handler → service → repository → model`，禁止跨模块直接访问 Repository。
- 统一响应：`{ code, message, data, errors?, traceId }`；业务码与 HTTP 状态见 04 文档 1.4。
- 业务 ID 一律以字符串返回，避免前端大整数精度丢失；时间统一 `Asia/Shanghai`。
- 前端按钮级权限：`v-permission="'question:add'"`，权限码见 `frontend/packages/shared/src/constants/permissions.ts`。
- 禁止物理外键；业务数据逻辑删除，操作日志清空为物理删除。

## 设计文档

- [需求文档](docs/需求文档.md)
- [01 功能模块梳理](docs/design/01.功能模块梳理.md)
- [02 整体架构设计](docs/design/02.整体架构设计.md)
- [03 数据库设计](docs/design/03.数据库设计.md)
- [04 API 接口设计](docs/design/04.API接口设计.md)
- [05 设计方案评审结果](docs/design/05.设计方案评审结果.md)
