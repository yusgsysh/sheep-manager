# Sheep Manager

自托管、手机优先的羊群管理 Web 应用：羊只档案与照片、配种、预产期、生产登记、羔羊建档、生命周期和羊群统计。

## 快速开始（Docker）

```bash
cp .env.example .env
# 修改 .env 中的 AUTH_TOKEN_SECRET
# 可选：设置 ADMIN_PASSWORD 跳过首次初始化页面

docker compose pull
docker compose up -d
```

打开 `http://服务器地址:8080`。首次启动会进入初始化页面；如果设置了 `ADMIN_PASSWORD`，则直接使用该账号登录。数据保存在命名卷 `sheep-manager-data` 中。

> 初始化页面只在数据库中没有管理员账号时开放。部署后请尽快完成初始化，避免他人抢先创建管理员。

备份和恢复命名卷：

```bash
# 备份
docker run --rm -v sheep-manager_sheep-manager-data:/data -v "$PWD":/backup alpine \
  tar czf /backup/sheep-backup.tar.gz -C /data .

# 恢复（先停止容器）
docker compose stop
docker run --rm -v sheep-manager_sheep-manager-data:/data -v "$PWD":/backup alpine \
  tar xzf /backup/sheep-backup.tar.gz -C /data
docker compose start
```

生产环境请通过反向代理启用 HTTPS，并设置 `AUTH_SECURE_COOKIES=true`。若经过反向代理，把代理 IP/CIDR 写入 `TRUSTED_PROXIES`，否则登录限流无法识别真实客户端；直连部署保持为空。若改用宿主机目录挂载（`./data:/data`），请先创建目录并让容器用户可写。

## Podman（Quadlet）

```bash
./deploy/install.sh                 # 默认端口 8080，当前用户
./deploy/install.sh --port 9000     # 自定义宿主机端口
sudo ./deploy/install.sh --root     # 系统级服务
./deploy/install.sh --uninstall     # 卸载，保留数据卷和 .env
```

脚本会生成 `.env`（随机 `AUTH_TOKEN_SECRET`）、安装 Quadlet 单元、启动服务并等待 `/healthz`。重复运行只更新单元并重启，不覆盖已有 `.env`。自动更新使用 `systemctl --user enable --now podman-auto-update.timer`。手工安装步骤见 `deploy/sheep-manager.container` 中的 `EnvironmentFile=` 和卷配置。

## 本地开发

前置工具：Go 1.27+、Bun、`gofmt`。

```bash
# 后端
cd backend
go mod download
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

所有配置都来自环境变量，完整列表和注释见 [.env.example](.env.example)。几个不可省略的约束：

- `AUTH_TOKEN_SECRET` 必填且至少 32 字符；不要提交真实值。
- `APP_TIMEZONE` 决定业务日期、“今天”和提醒边界。
- V1 只支持 SQLite 和本地目录存储；`DATABASE_DRIVER` / `STORAGE_DRIVER` 填其他值会启动失败。
- `SERVER_MODE=api` 只提供 API，不注册前端路由。
- `MAX_UPLOAD_BYTES` 是照片上传上限；缩略图统一生成 WebP。

配置默认值和 `.env.example` 的一致性由 `backend/internal/config/example_test.go` 固定。

## API

统一前缀 `/api/v1`，JSON 请求/响应。错误统一为：

```json
{ "error": { "code": "validation_error", "message": "请求数据校验失败", "fields": { "sex": "..." } } }
```

除初始化、登录、刷新、退出和 `/healthz` 外，所有路由都需要 `Authorization: Bearer <access_token>`。路由、方法和鉴权策略由 [routes_contract_test.go](backend/internal/app/routes_contract_test.go) 固定；新增或修改路由时请同步更新该测试。请求/响应结构见 [types.go](backend/internal/api/types.go)。

写接口支持 `Idempotency-Key`：同一管理员用相同键和相同请求体重试时，服务端重放第一次的成功响应（`Idempotent-Replayed: true`），不会重复写入。键保留 24 小时，失败请求立即释放；相同键用于不同请求体返回 `409 idempotency_key_reused`，第一个请求仍在处理时返回 `409 idempotency_in_progress`。前端会为相同写请求复用 5 分钟内的键。

## 业务规则与测试

日期、预产期、提醒分桶、事务、幂等和状态流转都由测试固定，不在文档里重复。运行：

```bash
cd backend && go test ./...
cd frontend && bun test
```

重点测试入口：

- [domain/date_test.go](backend/internal/domain/date_test.go)：业务日期、预产期和提醒分类。
- [database/schema_contract_test.go](backend/internal/database/schema_contract_test.go)：迁移版本、表和 ent schema 的一致性。
- [app/routes_contract_test.go](backend/internal/app/routes_contract_test.go)：路由与匿名访问拒绝。
- [idempotency/idempotency_test.go](backend/internal/idempotency/idempotency_test.go)：重放、键复用、并发和所有者隔离。
- [architecture/architecture_test.go](backend/internal/architecture/architecture_test.go)：分层、依赖和前端传输约束。

## CI 与发布

CI 在 `main` 分支构建并推送公开镜像（匿名拉取可用）：

```text
ghcr.io/yusgsysh/sheep-manager:latest
ghcr.io/yusgsysh/sheep-manager:<commit-sha>
```

CI 执行 `gofmt -l`、`go vet`、`go test -race`、ent 生成代码同步检查、前端 `bun test` / `tsc` / `vite build`，然后构建镜像、启动容器并验证健康检查、网页和登录后的首页统计接口。ent 生成代码已提交；修改 `backend/ent/schema` 后必须运行 `cd backend && go generate ./ent` 并提交结果。

## 开发约定

面向 agent 和贡献者的规则在 [AGENTS.md](AGENTS.md)。原则：能用测试、类型或 lint 固定的规则，不写成长篇说明；历史数据不物理删除；照片和密钥按现有安全边界处理。
