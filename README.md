# Sheep Manager

自托管、手机优先的羊群管理 Web 应用：羊只档案与照片、配种记录、预产期计算与提醒、生产登记、羔羊建档、生命周期状态和羊群统计。

## 技术栈

- **后端：** Go + Gin + ent + SQLite（`modernc.org/sqlite`，纯 Go、无 CGO）
- **前端：** React + TypeScript + Vite + Tailwind CSS + TanStack Query + React Router
- **认证：** JWT Access Token（15 分钟）+ 轮换 Refresh Token（HttpOnly Cookie），bcrypt 密码哈希
- **部署：** Docker / Podman 单容器，数据目录持久化；也支持独立二进制
- **CI：** GitHub Actions 执行 ent 代码生成、gofmt、`go vet`、`go test ./...`、前端类型检查与生产构建

版本：**V0.1（第一版实现）**。

## 已实现的核心闭环

| 能力 | 状态 |
| --- | --- |
| 管理员登录、多设备会话、刷新令牌轮换、退出设备 | ✅ |
| 羊只新增 / 编辑 / 列表搜索筛选、自动 `SHEEP-NNN` 编号 | ✅ |
| 照片上传、512px WebP 缩略图、当前照片切换、历史照片、删除确认 | ✅ |
| 出售 / 死亡 / 淘汰及状态历史、历史档案查询 | ✅ |
| 配种登记、默认 147 天妊娠期、自动预产期、重复记录警告 | ✅ |
| 确认怀孕、标记未受孕、取消、预产期手动调整与历史 | ✅ |
| 生产登记事务（生产记录 + 羔羊明细 + 存活羔羊建档 + 配种状态） | ✅ |
| 一胎多羔、死胎登记、存活羔羊后续补建档 | ✅ |
| 首页统计、今日预产 / 未来 N 天 / 逾期提醒、待确认列表 | ✅ |
| 繁殖日历（月视图、预产与生产事件）、设置页 | ✅ |
| 审计日志、操作记录查询接口 | ✅ |
| PWA manifest + 静态资源缓存（API 与照片不缓存） | ✅ |
| Docker / compose 部署、健康检查 | ✅ |

## 快速开始（Docker）

```bash
cp .env.example .env
# 修改 .env 中的 AUTH_TOKEN_SECRET、ADMIN_PASSWORD

# 使用 CI 构建并推送到 GHCR 的镜像
docker compose pull
docker compose up -d

# 或者本地构建
docker compose up -d --build
```

CI 在 `main` 分支构建并推送镜像：

```text
ghcr.io/yusgsysh/sheep-manager:latest
ghcr.io/yusgsysh/sheep-manager:<commit-sha>
```

镜像包是**公开**的，可以匿名拉取（CI 会验证匿名 manifest 请求）。

打开 `http://服务器地址:8080`，使用 `.env` 中的管理员账号登录。数据库和照片保存在 Docker 命名卷 `sheep-manager-data` 中。

```bash
# 备份命名卷中的数据（示例）
docker run --rm -v sheep-manager_sheep-manager-data:/data -v "$PWD":/backup alpine \
  tar czf /backup/sheep-backup.tar.gz -C /data .

# 恢复：先停止容器，再把备份解压回同一个卷
docker compose stop
docker run --rm -v sheep-manager_sheep-manager-data:/data -v "$PWD":/backup alpine \
  tar xzf /backup/sheep-backup.tar.gz -C /data
docker compose start
```

> 生产环境请通过反向代理启用 HTTPS，并设置 `AUTH_SECURE_COOKIES=true`。
> 若改用宿主机目录挂载（`./data:/data`），请先创建目录并让容器用户可写。

## 本地开发

前置工具：Go 1.27+、Bun、`gofmt`。

```bash
# 后端
cd backend
go generate ./ent        # 生成 ent 代码（首次必须执行）
go mod tidy

set -a; source ../.env; set +a
export DATABASE_DSN="file:./data/sheep-manager.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate"
export STORAGE_LOCAL_PATH="./data/uploads"
go run ./cmd/server

# 前端（另一个终端）
cd frontend
bun install
bun run dev              # http://localhost:5173，/api 代理到 :8080
```

`.env` 只被 Docker Compose 自动读取；本地运行需要如上 `source` 并覆盖数据路径。

生产构建：

```bash
cd frontend && bun install && bun run build
cd ../backend && go build -o sheep-manager ./cmd/server
FRONTEND_DIR=../frontend/dist SERVER_MODE=all ./sheep-manager
```

## 配置

所有配置通过环境变量读取，说明见 [.env.example](.env.example)。关键项：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `APP_TIMEZONE` | `Asia/Shanghai` | 业务日期和“今天”的时区 |
| `SERVER_MODE` | `all` | `all` 同时托管前端；`api` 仅提供 API |
| `FRONTEND_DIR` | 空 | 前端 `dist` 目录，留空则不托管页面 |
| `DATABASE_DSN` | `./data/sheep-manager.db` | SQLite DSN，开启 WAL / 外键 / busy_timeout |
| `STORAGE_LOCAL_PATH` | `./data/uploads` | 照片目录 |
| `AUTH_TOKEN_SECRET` | 必填 | 至少 32 字符，`openssl rand -base64 48` |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | 必填 | 首次启动、用户表为空时创建管理员 |
| `MAX_UPLOAD_BYTES` | 8 MiB | 照片大小上限（JPG/PNG/WebP/GIF/BMP/TIFF） |

## API

统一前缀 `/api/v1`，JSON 请求/响应，错误格式：

```json
{ "error": { "code": "validation_error", "message": "请求数据校验失败", "fields": { "sex": "..." } } }
```

主要路由：

```text
POST   /auth/login | /auth/refresh | /auth/logout
GET    /auth/me | /auth/sessions
GET    /dashboard/summary | /dashboard/reminders
GET    /sheep         POST /sheep
GET    /sheep/:id     PATCH /sheep/:id     POST /sheep/:id/status
GET    /sheep/:id/photos  POST /sheep/:id/photos
POST   /sheep/:id/photos/:photoId/current   DELETE /sheep/:id/photos/:photoId
GET    /photos/:id        GET /photos/:id/thumbnail
GET    /breeding      POST /breeding      GET /breeding/:id
POST   /breeding/:id/confirm | /not-pregnant | /cancel
PATCH  /breeding/:id/due-date
GET    /births        POST /births        GET /births/:id
POST   /births/:id/lambs/:lambId/profile
GET    /calendar?month=YYYY-MM
GET    /settings      PUT /settings
GET    /audit-logs
```

除登录、刷新、健康检查外均需要 `Authorization: Bearer <access_token>`。

写接口（`POST` / `PUT` / `PATCH` / `DELETE`）支持 `Idempotency-Key` 请求头：同一管理员用相同键和相同请求体重试时，服务端直接重放第一次的成功响应（响应头 `Idempotent-Replayed: true`），不会重复写入。键只在 24 小时内保留，失败请求会立即释放；第一个请求仍在处理时，相同键的重试返回 `409 idempotency_in_progress`。前端会自动为相同写请求复用 5 分钟内的键，因此重复点击、超时重试或响应丢失都不会产生重复记录。相同键用于不同请求体时返回 `409 idempotency_key_reused`。

## 数据与业务规则

- 业务日期以 `YYYY-MM-DD` 存储，避免 UTC 本地时区导致日期偏移。
- 预产期 = 配种日期 + 妊娠天数；手动调整写入 `due_date_history` 和审计日志。
- 只有 `pending_confirmation` / `confirmed` 且羊只在养的记录参与提醒。
- 今日预产：`due_date = today`；未来：`today < due_date <= today + reminder_days`；逾期：`due_date < today`。
- 生产登记在单个数据库事务内完成：生产记录、羔羊明细、存活羔羊档案、配种状态、审计日志。
- 同一配种记录最多一条生产记录（数据库唯一约束 + 事务内检查）。
- 出售/死亡/淘汰不删除任何历史；存在未完成配种记录时 API 返回 409，需显式 `force`。
- 照片文件与数据库分离，数据库只保存随机存储键；照片访问需要认证。
- 上传支持 JPG、PNG、WebP、GIF、BMP、TIFF；原图保留原格式，缩略图统一生成 WebP。

## 测试

```bash
cd backend && go test ./...
```

覆盖：日期/预产期/提醒分类、数据库迁移幂等与外键/部分唯一索引、WebP 缩略图生成/透明背景/按需回填、配种状态流转与预产期调整、生产登记事务与幂等、写接口幂等键（重放/键复用/并发/过期接管）、认证令牌、登录后受保护路由与照片上传/缩略图冒烟测试。

CI 执行 ent 代码生成、`gofmt -l`、`go vet`、`go test ./...`、前端 `tsc` 与 `vite build`，并构建 Docker 镜像、启动容器、验证健康检查、网页和登录后的首页统计接口。

当前 CI 状态：[github.com/yusgsysh/sheep-manager/actions](https://github.com/yusgsysh/sheep-manager/actions)。

## 结构与取舍（V0.1）

- `backend/ent/schema` 是数据模型单一事实来源；建表 SQL 位于 `backend/migrations/sqlite`，由内置迁移器按序执行并记录校验和。
- 迁移文件沿用版本化命名，后续可接入 Atlas CLI 生成/校验（本版未引入 Atlas 运行时依赖，避免部署额外工具）。
- 缩略图在上传时生成（最长边 512px 的 WebP，保留透明通道）。旧照片或旧 JPEG 缩略图在第一次请求时按需重新生成 WebP 并回填数据库；同一照片的并发请求通过 singleflight 合并，最多 4 个 CPU 任务并行。前端不再对缩略图请求做并发排队，组件按需直接加载。
- 单管理员、单实例 SQLite；PostgreSQL 与 S3 存储接口保留为后续扩展。
- 前端类型与后端 DTO 手工保持一致；后续可接入 OpenAPI 生成客户端。
