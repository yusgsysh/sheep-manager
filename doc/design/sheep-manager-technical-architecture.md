# ENTAtlas 技术架构设计文档（TAD）

**文档版本：** 1.0\
**状态：** 初步架构基线，部分运维策略待确认\
**项目：** ENTAtlas\
**目标：** 为 ENTAtlas 建立可自托管、手机优先、易部署、可扩展的技术架构，采用 ent + Atlas 管理数据模型与迁移，支持 SQLite 默认运行，并为 PostgreSQL 保留兼容能力。

---

## 1. 项目背景与架构目标

ENTAtlas 是一个面向羊场日常管理的自托管 Web 应用，主要管理羊只档案、照片、配种记录、预产期、生产记录、羔羊档案、羊只生命周期和统计提醒。

本项目第一阶段采用单管理员账号，但允许该账号在多部手机和电脑上同时登录。预计同时在线设备/用户操作规模为 3–5 人。系统默认部署在本机 SSD/HDD 上，优先使用 SQLite。

### 1.1 已确认的需求

| 项目 | 决策 |
| --- | --- |
| 后端语言 | Go |
| Web 框架 | Gin |
| ORM / 实体框架 | ent (`entgo.io/ent`) |
| 数据库迁移 | Atlas (`atlasgo.io`) |
| 部署方式 | Docker / Podman 与独立二进制均支持 |
| 用户模型 | 一个管理员账号，多部设备同时登录 |
| 并发规模 | 预计 3–5 人同时在线 |
| 数据库默认方案 | SQLite |
| PostgreSQL | 保持业务代码和 ent Schema 兼容；切换时允许手动处理数据 |
| 认证 | JWT Access Token + Refresh Token |
| 前端 | React + TypeScript |
| 前端开发工具 | Vite |
| UI 组件 | shadcn/ui + Tailwind CSS |
| 前端数据请求 | TanStack Query |
| 前端路由 | React Router |
| 前端表单 | React Hook Form + Zod（建议） |
| 前端部署 | 开发时独立运行；生产时可通过 Go `embed` 提供静态资源 |
| PWA | 需要，可安装到手机桌面 |
| 离线能力 | 页面资源可缓存；数据操作必须联网 |
| 图片存储 | 本地目录为默认实现，预留 S3 兼容存储接口 |
| 项目发布 | 计划公开发布到 GitHub |
| 未来方向 | 可能增加 App 客户端，届时服务端可以只提供 API |

### 1.2 架构目标

1. **简单部署：** 默认 SQLite，单个服务即可启动；提供 Docker / Podman 和独立二进制部署方式。
2. **前后端解耦：** 前端通过稳定 REST API 通信，页面托管不是后端运行的必要条件。
3. **数据库可替换：** 第一阶段使用 SQLite，依托 ent 的驱动抽象避免 SQLite 专属业务逻辑；未来可切换 PostgreSQL。
4. **类型安全与确定性迁移：** 利用 ent 代码生成保证类型安全，通过 Atlas 声明式/版本化迁移保障 Schema 演进可控。
5. **移动端体验：** 响应式界面、PWA 安装、离线缓存静态资源。
6. **数据可靠：** 生产登记、预产期调整等关键操作使用事务，并提供备份和恢复能力。
7. **渐进扩展：** 未来增加独立用户、App、多羊场或对象存储时，不要求推翻现有分层。
8. **开源可维护：** 使用常见技术、明确目录结构、自动化测试和 CI 工作流。

### 1.3 非目标

第一阶段不计划实现：

* 多租户 SaaS 或多个羊场之间的数据隔离。
* 多角色 RBAC 权限系统。
* 离线写入和联网后自动同步。
* 多实例共享 SQLite 数据库。
* 自动图像识别羊只。
* 微服务拆分。
* 必须依赖 Redis、消息队列或 Kubernetes 才能运行。

---

## 2. 总体技术架构

采用**模块化单体（Modular Monolith）**。后端在一个 Go 服务中按业务模块划分边界，避免第一阶段引入微服务的部署和运维成本。

```mermaid
flowchart TB
    subgraph Client["客户端"]
        Browser["浏览器 / 手机浏览器"]
        PWA["PWA 安装应用"]
        FutureApp["未来 App 客户端"]
    end

    subgraph Frontend["React 前端"]
        React["React + TypeScript"]
        Router["React Router"]
        Query["TanStack Query"]
        UI["shadcn/ui + Tailwind CSS"]
        SW["Service Worker"]
    end

    subgraph Backend["Go 后端服务"]
        Gin["Gin HTTP Router"]
        Middleware["认证 / CORS / 日志 / 错误处理中间件"]
        API["REST API 层"]
        Service["业务服务层"]
        Repo["Repository / ent Client 层"]
        Storage["文件存储抽象层"]
    end

    subgraph Persistence["持久化"]
        SQLite["SQLite（默认）"]
        PostgreSQL["PostgreSQL（可选）"]
        Local["本地文件目录（默认）"]
        S3["S3 兼容对象存储（可选）"]
    end

    Browser --> React
    PWA --> React
    FutureApp --> Gin
    React --> Router
    Router --> Query
    Router --> UI
    SW -.缓存静态资源.-> React
    Query -->|HTTPS / JSON| Gin
    Gin --> Middleware --> API --> Service --> Repo
    Repo --> SQLite
    Repo -.可选驱动.-> PostgreSQL
    Service --> Storage
    Storage --> Local
    Storage -.可选实现.-> S3
```

### 2.1 前后端边界

* React 只负责展示、交互、客户端路由和请求状态。
* Gin 负责 HTTP 路由、中间件、认证和 API 请求处理。
* 业务规则放在 Service 层，不放在 Gin Handler 或 React 组件中。
* Repository 层封装 ent Client 的数据库访问与复杂查询。
* 文件存储通过独立接口访问，不让业务代码依赖本地目录或 S3 SDK。
* 前端不直接访问数据库，也不依赖 Go 模板。

### 2.2 API-only 运行模式

后端必须能够在不提供任何前端静态资源的情况下独立运行：

* API 路由统一使用 `/api/v1` 前缀。
* 静态页面托管是可选配置。
* API-only 模式下不注册 SPA fallback。
* 未来 App 直接调用同一套 API。
* 不把业务逻辑写进静态页面处理函数。

---

## 3. 后端技术选型

### 3.1 核心技术栈

| 层次 | 推荐技术 | 用途 |
| --- | --- | --- |
| 语言 | Go | 后端开发 |
| HTTP 框架 | Gin | REST API、路由和中间件 |
| ORM / 实体框架 | ent (`entgo.io/ent`) | Schema 定义、代码生成与类型安全数据访问 |
| 数据库迁移 | Atlas (`atlasgo.io`) | 基于 ent Schema 的版本化迁移生成与执行 |
| SQLite Driver | `github.com/mattn/go-sqlite3` 或纯 Go SQLite 驱动（配置 `entsql`） | 默认数据库 |
| PostgreSQL Driver | `github.com/jackc/pgx/v5/stdlib` 或 `github.com/lib/pq` | 可选数据库 |
| 配置 | 环境变量 + 配置文件 | 部署配置 |
| 日志 | Go `log/slog` | 结构化日志 |
| API 契约 | OpenAPI | 接口文档与类型生成 |
| 文件存储 | 自定义 Storage 接口 | 本地与 S3 兼容存储 |
| 测试 | Go `testing` | 单元和集成测试 |

### 3.2 ORM 选择：ent

采用 **ent** 作为数据模型与 ORM 框架，原因：

* **Schema即代码（Schema-as-Code）：** 使用纯 Go 代码定义实体字段、边（Edges/关联关系）和索引，图结构清晰直观。
* **编译期类型安全：** 通过 `go generate` 生成强类型的查询构建器（Query Builders）和变更器（Mutations），减少运行时拼写错误与反射开销。
* **天然多数据库支持：** 同一套 `ent/schema` 可无缝编译并运行在 SQLite 和 PostgreSQL 之上。
* **与 Atlas 原生集成：** ent 官方深度集成 Atlas 作为底层迁移引擎。

官方资料：

* ent：<https://entgo.io/>
* ent SQL Dialect：<https://entgo.io/docs/sql-integration>

**重要约束：** 生产环境禁止使用 `client.Schema.Create(ctx)` 自动修改表结构。所有生产数据库结构变更必须通过 Atlas 生成的受控迁移文件执行。

### 3.3 数据库迁移：Atlas

使用 **Atlas** 配合 ent 管理数据库 Schema 演进：

* **声明式工作流与版本化迁移结合：** 以 `ent/schema` 为单一事实来源（Single Source of Truth），通过 `atlas migrate diff` 自动对比目标状态并生成版本化 SQL 迁移文件。
* **迁移文件校验（Hash Integrity）：** 自动维护 `atlas.sum` 校验文件，防止多人协作或部署时迁移脚本被意外篡改。
* **支持多方言生成：** 分别为 SQLite 与 PostgreSQL 生成对应的迁移目录，彻底规避方言差异隐患。
* **静态分析（Linting）：** 利用 `atlas migrate lint` 在 CI 阶段检测破坏性变更（如删除列、非空列无默认值等）。

Atlas：<https://atlasgo.io/>

### 3.4 数据库兼容策略

本项目的目标是**同一套 ent Schema 与业务代码可配置使用 SQLite 或 PostgreSQL**，但不要求第一阶段实现无人工干预的跨库数据迁移。

必须遵守：

1. 所有实体定义集中在 `ent/schema`，业务 Service 不拼接数据库方言 SQL。
2. 常规查询和写入统一使用 ent 生成的类型安全 API。
3. 如遇极少数必须使用原生 SQL 的复杂统计查询，通过 `sql.Selector` 封装在 Repository 层，并兼顾 SQLite 与 PostgreSQL 语法。
4. 避免依赖 SQLite 专属函数、隐式类型转换和宽松约束行为；在 `ent/schema` 中明确声明字段类型、长度、唯一索引和外键约束。
5. 统一使用 UTC 存储时间戳；日期型业务字段使用日期语义（如 `time.Time` 截断或标准日期格式化），不混用本地时间戳。
6. 迁移测试和集成测试分别在 SQLite、PostgreSQL 上执行。
7. 关键业务逻辑不能依赖数据库默认排序或不确定的 NULL 行为。

### 3.5 SQLite 运行参数

默认 SQLite 数据库位于持久化目录，例如：

```text
./data/entatlas.db
```

建议配置（通过 DSN 参数或连接初始化 Hook 设置）：

* 开启 WAL 模式（`_journal_mode=WAL`）。
* 设置锁等待超时（`_busy_timeout=5000`）。
* 启用外键约束（`_foreign_keys=on`，ent 高度依赖外键约束以保证关联一致性）。
* 合理限制写连接数（如单写连接池或读写分离连接池配置），避免多个连接争抢写锁。
* 数据库文件必须位于持久化 SSD/HDD 卷。
* 关键业务操作使用 ent 事务（`client.Tx(ctx)`）。
* 正确处理 `database is locked` 等错误，并记录诊断日志。

SQLite 适合当前单实例、3–5 人规模。WAL 能改善读写并发体验，但 SQLite 仍然只有一个写事务能在同一时刻提交。应通过真实并发集成测试验证配置，不应仅凭连接池参数推断性能。

SQLite 官方文档：

* WAL：<https://www.sqlite.org/wal.html>
* Transactions：<https://www.sqlite.org/lang_transaction.html>

**部署限制：** 不要将 SQLite 数据库文件放在不可靠的网络共享文件系统上，也不要让多个独立服务实例同时直接访问同一个 SQLite 文件。

### 3.6 PostgreSQL 切换边界

未来切换 PostgreSQL 时，预期步骤：

1. 停止应用写入或进入维护模式。
2. 备份 SQLite 数据库和图片目录。
3. 使用 Atlas 对目标 PostgreSQL 实例执行 `atlas migrate apply` 初始化表结构。
4. 使用独立的数据导出/导入工具迁移记录。
5. 校验记录数量、外键关系、照片引用和关键业务数据。
6. 修改数据库驱动（`dialect.Postgres`）和连接配置。
7. 执行完整集成测试后切换流量。

第一阶段不要求提供自动跨库迁移向导，但 `ent/schema` 设计应保持跨数据库兼容。

---

## 4. 后端代码组织

建议按业务模块组织，将 `ent` 生成代码与业务分层清晰隔离。

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── ent/
│   ├── schema/              # ent 实体 Schema 定义（单一事实来源）
│   │   ├── admin_user.go
│   │   ├── auth_session.go
│   │   ├── sheep.go
│   │   ├── sheep_photo.go
│   │   ├── breeding_record.go
│   │   ├── birth_record.go
│   │   ├── birth_lamb.go
│   │   ├── sheep_status_history.go
│   │   ├── due_date_history.go
│   │   ├── audit_log.go
│   │   └── app_setting.go
│   ├── generate.go          # go:generate 配置
│   └── ...                  # ent 自动生成的客户端、查询与实体代码
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   └── routes.go
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   ├── database.go      # 封装 ent.Client 初始化与事务辅助方法
│   │   ├── sqlite.go
│   │   └── postgres.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── request_id.go
│   │   └── recovery.go
│   ├── modules/
│   │   ├── auth/
│   │   ├── sheep/
│   │   ├── photo/
│   │   ├── breeding/
│   │   ├── birth/
│   │   ├── calendar/
│   │   ├── dashboard/
│   │   ├── audit/
│   │   └── settings/
│   ├── storage/
│   │   ├── storage.go
│   │   ├── local/
│   │   └── s3/
│   └── shared/
│       ├── errors/
│       ├── pagination/
│       └── response/
├── migrations/              # Atlas 生成与管理的迁移目录
│   ├── sqlite/
│   │   ├── *.sql
│   │   └── atlas.sum
│   └── postgres/
│       ├── *.sql
│       └── atlas.sum
├── atlas.hcl                # Atlas 项目配置（环境、方言、Dev DB 声明）
├── api/
│   └── openapi.yaml
├── tests/
├── go.mod
└── go.sum
```

### 4.1 分层职责

| 层 | 职责 | 不应该做的事 |
| --- | --- | --- |
| Handler | HTTP 参数解析、认证上下文、响应码 | 编写复杂业务规则或直接操作 `ent.Client` |
| Service | 业务校验、事务编排、状态转换 | 直接处理 HTTP Response |
| Repository | 封装 `ent.Client` 读写、复杂 Predicate 过滤与事务传递 | 决定业务流程 |
| ent Schema / Entity | 持久化模型、字段约束、图关联（Edges） | 充当所有对外的 API DTO |
| Storage | 文件保存、读取、删除 | 管理羊只业务状态 |

### 4.2 事务边界

以下操作必须使用 ent 事务（`tx, err := client.Tx(ctx)`）：

* 生产登记：创建生产记录、创建羔羊档案、更新配种记录状态、写审计记录。
* 修改预产期：更新当前预产期并写入历史记录。
* 羊只状态变更：更新羊只状态并写状态历史、审计日志。
* 照片替换：更新当前照片标识和照片元数据。

建议在 `internal/database` 中封装通用的 `WithTx(ctx, client, fn)` 辅助函数，确保 Panic 或 Error 时自动执行 `tx.Rollback()`，并支持在 Service 与 Repository 间无缝传递 `*ent.Tx`。

文件系统操作无法与 SQL 事务组成真正的原子事务。照片替换应采用临时文件、数据库事务提交、旧文件延迟清理等流程，并提供失败补偿机制。

---

## 5. 前端技术架构

### 5.1 推荐技术栈

| 层次 | 技术 | 用途 |
| --- | --- | --- |
| UI 框架 | React | 页面和组件 |
| 语言 | TypeScript | 静态类型 |
| 构建工具 | Vite | 开发服务器和生产构建 |
| UI 组件 | shadcn/ui | 基础组件 |
| CSS | Tailwind CSS | 样式和响应式布局 |
| 路由 | React Router | 页面路由 |
| 服务端状态 | TanStack Query | API 缓存、请求和失效 |
| 表单 | React Hook Form | 表单状态管理 |
| 校验 | Zod | 前端输入校验 |
| 图标 | Lucide | 图标 |
| PWA | Web App Manifest + Service Worker | 安装和静态资源缓存 |
| API 类型 | OpenAPI 生成 TypeScript 类型 | 前后端契约一致 |

### 5.2 为什么选择 shadcn/ui

shadcn/ui 不是传统意义上通过 npm 安装后完全封装的组件库，而是将组件源码添加到项目中，便于修改和维护。

优点：

* 组件可以按需引入。
* 视觉风格容易定制。
* 与 Tailwind CSS 配合自然。
* 适合手机优先的管理界面。
* 不会被固定的企业后台视觉风格限制。

官方资料：

* shadcn/ui：<https://ui.shadcn.com/>
* Tailwind CSS：<https://tailwindcss.com/>

### 5.3 前端目录建议

```text
frontend/
├── public/
│   ├── manifest.webmanifest
│   └── icons/
├── src/
│   ├── app/
│   │   ├── router.tsx
│   │   ├── providers.tsx
│   │   └── query-client.ts
│   ├── components/
│   │   ├── ui/
│   │   └── shared/
│   ├── features/
│   │   ├── dashboard/
│   │   ├── sheep/
│   │   ├── breeding/
│   │   ├── birth/
│   │   ├── calendar/
│   │   ├── photos/
│   │   ├── audit/
│   │   └── settings/
│   ├── lib/
│   │   ├── api/
│   │   ├── auth/
│   │   ├── utils/
│   │   └── validation/
│   ├── routes/
│   ├── types/
│   ├── styles/
│   └── main.tsx
├── index.html
├── vite.config.ts
└── package.json
```

### 5.4 状态管理原则

* TanStack Query 管理服务器数据。
* React 组件状态管理局部 UI 状态。
* 不要把服务器数据复制到全局状态库。
* 第一阶段不必引入 Redux、Zustand 等额外状态管理工具，除非出现明确需求。
* API 请求统一封装，统一处理 401、刷新 Token、错误提示和请求取消。

### 5.5 PWA 与离线边界

第一阶段 PWA 目标：

* 支持添加到手机主屏幕。
* 配置应用名称、图标、主题色和启动模式。
* 缓存前端 HTML、JS、CSS、字体和必要图标。
* 可缓存非敏感的静态页面外壳。
* 数据读取和写入仍然要求联网。
* 离线时明确显示网络状态，禁止把未提交操作伪装成已保存。

**安全注意：** 不应默认将带有认证信息的 API 响应、羊只个人数据或照片长期缓存到 Cache Storage。Service Worker 缓存策略应明确排除敏感 API 请求，并提供登出时清理本地缓存的逻辑。

---

## 6. 前端构建与静态资源托管

采用“开发阶段前后端分离，生产阶段可嵌入”的方案。

### 6.1 开发模式

* Vite 开发服务器提供 React 页面。
* Gin 独立运行 API。
* Vite 配置 `/api` 代理到 Gin。
* 前端热更新，后端独立调试。

### 6.2 生产模式

构建流程：

1. 使用 Bun 或项目选定的 JavaScript 包管理器安装依赖。
2. 执行前端类型检查和生产构建。
3. 将 `dist/` 作为 Go `embed` 输入。
4. Go 编译时可选择嵌入前端资源。
5. 启动时根据配置决定是否托管静态页面。

建议支持配置：

```text
SERVER_MODE=all
SERVER_MODE=api
```

* `all`：提供 API 和嵌入的前端页面。
* `api`：只提供 API，不注册静态页面路由。

如果采用 `go:embed`，应确保构建流程先生成 `dist/`，并在 CI 中验证嵌入产物存在。

---

## 7. 认证与会话设计

### 7.1 已确认方案

采用 JWT Access Token + Refresh Token，一个管理员账号允许多个设备同时登录。

### 7.2 建议策略

* Access Token：短有效期，例如 10–15 分钟。
* Refresh Token：较长有效期，例如 7–30 天，最终期限通过配置决定。
* Refresh Token 应具备轮换机制。
* 服务端保存 Refresh Token 的哈希或会话记录，而不是明文 Token。
* 每次刷新时使旧 Refresh Token 失效并签发新 Token。
* 检测已使用过的旧 Refresh Token 再次出现时，撤销对应会话或执行安全处理。
* 提供退出当前设备和退出全部设备的能力。
* 登录、刷新和密码修改接口实施速率限制。
* 密码使用 Argon2id 或 bcrypt 等专门密码哈希算法，不可明文保存。

### 7.3 Token 存储

优先考虑：

* Refresh Token：使用 `HttpOnly`、`Secure`、适当 `SameSite` 属性的 Cookie。
* Access Token：优先采用短期内存保存，避免长期放在 `localStorage`。
* 如果使用 Cookie 自动携带认证信息，必须评估 CSRF 风险并配置相应防护。
* 如果前后端跨域部署，明确 CORS、Cookie Domain、SameSite 和 HTTPS 配置。

具体存储策略应在部署域名和跨域方式确定后定稿。

### 7.4 单管理员、多设备模型

虽然只有一个管理员账号，仍建议在 `ent/schema` 中设计独立的会话实体（通过 ent Edge 关联 `AdminUser` 与 `AuthSession`）：

```text
AdminUser (admin_users)
- id
- username
- password_hash
- created_at
- updated_at
- Edge: sessions -> AuthSession

AuthSession (auth_sessions)
- id
- admin_user_id
- refresh_token_hash
- device_name
- created_at
- last_used_at
- expires_at
- revoked_at
- Edge: owner -> AdminUser
```

这样可以查看已登录设备、撤销单个设备会话，并为未来多用户扩展保留基础。

第一阶段可以限制只存在一个管理员用户，不需要实现复杂 RBAC。

---

## 8. 文件与照片存储

### 8.1 抽象接口

业务层依赖统一接口，例如：

```go
type Storage interface {
    Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
    Open(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
}
```

具体接口签名可以根据是否需要流式上传、文件元数据和预签名 URL 再调整。

### 8.2 默认实现

本地目录存储：

```text
data/
├── entatlas.db
├── uploads/
│   └── sheep/
│       └── <sheep-id>/
└── backups/
```

数据库只保存存储键和必要元数据，不把照片二进制直接写入 SQLite。

### 8.3 S3 扩展

未来增加 S3 兼容实现，可接入 MinIO、Cloudflare R2 等服务。业务层只调用 Storage 接口，不关心实际后端。

### 8.4 图片处理

建议第一阶段实现：

* 文件类型白名单。
* 文件大小限制。
* 随机化存储文件名。
* 校验实际文件内容，不只信任扩展名和 Content-Type。
* 限制图片尺寸或生成缩略图（可作为后续功能）。
* 上传失败清理临时文件。
* 下载或访问照片时检查用户认证权限。

---

## 9. 业务模块与数据模型边界

核心业务模块：

| 模块 | 主要职责 |
| --- | --- |
| Auth | 管理员登录、Token 刷新、设备会话 |
| Sheep | 羊只档案、性别、出生日期、生命周期状态 |
| Photo | 羊只照片上传、替换、历史照片 |
| Breeding | 配种记录、妊娠天数、预产期、确认状态 |
| Birth | 生产登记、羔羊明细和羔羊档案关联 |
| Calendar | 今日预产、未来预产、逾期日历 |
| Dashboard | 统计汇总和提醒 |
| Audit | 重要业务操作审计 |
| Settings | 默认妊娠天数、提醒提前天数、时区等 |

数据库在 `ent/schema` 中定义十一张核心实体（对应数据库表及实体间的图关联 Edges）：

 1. `AdminUser` (`admin_users`)
 2. `AuthSession` (`auth_sessions`)
 3. `Sheep` (`sheep`)
 4. `SheepPhoto` (`sheep_photos`)
 5. `BreedingRecord` (`breeding_records`)
 6. `BirthRecord` (`birth_records`)
 7. `BirthLamb` (`birth_lambs`)
 8. `SheepStatusHistory` (`sheep_status_history`)
 9. `DueDateHistory` (`due_date_history`)
10. `AuditLog` (`audit_logs`)
11. `AppSetting` (`app_settings`)

---

## 10. API 设计规范

### 10.1 基本约定

* API 前缀：`/api/v1`
* 数据格式：JSON
* 日期：ISO 8601 日期格式，例如 `2026-12-11`
* 时间戳：RFC 3339，建议 UTC
* ID：UUID
* 统一错误响应结构。
* 使用 HTTP 状态码表达请求结果。
* 列表接口支持分页、筛选和排序。
* 写操作校验请求数据，并在服务端重新执行全部业务校验。

### 10.2 API 路由示例

```text
/api/v1/auth/login
/api/v1/auth/refresh
/api/v1/auth/logout
/api/v1/auth/sessions

/api/v1/dashboard/summary
/api/v1/dashboard/reminders

/api/v1/sheep
/api/v1/sheep/{id}
/api/v1/sheep/{id}/photos
/api/v1/sheep/{id}/status-history

/api/v1/breeding
/api/v1/breeding/{id}
/api/v1/breeding/{id}/confirm
/api/v1/breeding/{id}/due-date

/api/v1/births
/api/v1/births/{id}

/api/v1/calendar
/api/v1/settings
/api/v1/audit-logs
```

具体路由应以 API 契约为准，避免前后端分别维护不一致的接口定义。

### 10.3 OpenAPI

建议将 OpenAPI 作为 API 契约源：

* 后端维护接口定义或通过受控方式生成。
* 前端根据 OpenAPI 生成 TypeScript 类型和 API 客户端。
* CI 检查 OpenAPI 文件和生成结果是否同步。
* API 发生破坏性变化时，更新版本或明确迁移策略。

---

## 11. 并发与数据一致性

### 11.1 当前并发模型

* 一个管理员账号。
* 多部手机、电脑同时登录。
* 预计 3–5 人同时在线。
* 单个服务实例。
* 本地 SSD/HDD 上的 SQLite 数据库。

### 11.2 关键约束

1. 生产登记必须是原子事务。
2. 同一配种记录不能重复创建生产记录（在 `ent/schema` 中为 `BirthRecord` 关联的配种边配置 `.Unique()` 唯一约束）。
3. 预产期修改必须同时写入历史。
4. 羊只状态变更必须写入状态历史。
5. 审计记录应与关键业务写入处于同一数据库事务。
6. 对可能重复提交的写操作，设计幂等校验。
7. 前端按钮禁用只能改善体验，不能代替后端并发保护。

### 11.3 生产登记事务示意

```text
BEGIN (tx, err := client.Tx(ctx))
  校验配种记录状态与有效性
  检查是否已存在关联的生产记录
  tx.BirthRecord.Create() 创建生产记录
  tx.BirthLamb.CreateBulk() 批量创建羔羊明细
  tx.Sheep.CreateBulk() 为存活羔羊创建羊只档案（如业务要求）
  tx.BreedingRecord.UpdateOneID() 更新配种记录状态为 birthed
  tx.AuditLog.Create() 写入审计日志
COMMIT (tx.Commit())
```

SQLite 的写锁行为与 PostgreSQL 的行级锁不同。不要在 SQLite 路径中依赖 `sql.LockRows()`（`SELECT ... FOR UPDATE`）实现并发控制。应使用事务、ent 唯一索引约束、条件更新（`Where(...)`）和冲突处理确保正确性；PostgreSQL 路径可以在需要时使用行锁。

---

## 12. 提醒和日历计算

提醒不需要在第一阶段建立独立的提醒表，优先根据有效配种记录动态计算：

* 今日预产：`due_date = today`
* 未来 5 天：`today < due_date <= today + 5`
* 已逾期：`due_date < today`
* 提醒对象：处于有效状态的配种记录，且对应羊只仍处于在养状态。
* 待确认记录是否参与提醒，应遵循产品业务规则；页面必须明确区分待确认与已确认，避免将待确认记录呈现为确定怀孕。

提前提醒天数从应用设置读取，默认值为 5 天。日期计算必须使用明确配置的业务时区，不能直接依赖服务器运行环境的本地时区。

---

## 13. 部署架构

### 13.1 Docker / Podman

默认部署：

```text
entatlas/
├── compose.yaml
├── .env
└── data/
    ├── entatlas.db
    ├── uploads/
    └── backups/
```

容器要求：

* 数据库和上传目录挂载到持久化卷。
* 容器重建不能丢失业务数据。
* 尽可能使用非 root 用户运行。
* 配置健康检查。
* 明确容器内外端口。
* 不将密钥写入镜像。
* 通过环境变量或受保护配置文件注入密钥。
* 默认只暴露必要端口。

### 13.2 独立二进制

支持 Linux 等目标平台的独立可执行文件：

* 可通过命令行参数或环境变量配置。
* 数据目录和配置目录可指定。
* 不要求系统安装 Go 运行时（若使用纯 Go SQLite 驱动，可进一步实现无 CGO 静态编译）。
* 前端嵌入模式可生成单个应用二进制。
* API-only 模式不要求构建或嵌入前端。

### 13.3 配置项建议

```text
APP_ENV=production
APP_TIMEZONE=Asia/Shanghai

SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_MODE=all

DATABASE_DRIVER=sqlite
DATABASE_DSN=file:./data/entatlas.db?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on

STORAGE_DRIVER=local
STORAGE_LOCAL_PATH=./data/uploads

AUTH_ACCESS_TOKEN_TTL=15m
AUTH_REFRESH_TOKEN_TTL=720h
AUTH_TOKEN_SECRET=<secret-from-environment>
```

以上是配置项示例，实际名称和默认值应在实现时统一定义。生产环境必须使用随机生成的强密钥，不得提交真实密钥到 Git。

---

## 14. 备份与恢复

**状态：待用户最终决定。**

虽然备份策略尚未确定，但系统设计必须为备份预留能力。至少需要同时考虑：

1. SQLite 数据库。
2. 羊只照片和上传文件。
3. 配置和必要的密钥恢复材料。
4. 备份完整性校验。
5. 定期恢复演练。

推荐的初始方案：

* 支持手动备份。
* 提供可配置的自动定时备份。
* 数据库备份使用 SQLite 一致性备份方式（如 `VACUUM INTO` 或 SQLite Online Backup API），不能在任意时刻简单复制正在写入的数据库文件而假设一定一致。
* 图片目录与数据库备份使用同一备份批次标识或清单，便于配对恢复。
* 备份包可加密。
* 允许备份到本地目录，未来可增加 S3。
* 提供恢复前检查和恢复后数据校验。

后续需要确定保留周期、备份频率、异地备份位置和加密密钥管理方式。

---

## 15. 安全要求

* 所有外网访问使用 HTTPS。
* 管理员密码使用专用密码哈希算法。
* Access Token 短有效期，Refresh Token 轮换。
* Refresh Token 不以明文形式持久化。
* 登录和刷新接口限速。
* 上传文件校验类型、大小和内容。
* 文件访问需要鉴权。
* CORS 采用明确白名单，不使用无条件通配符配合凭据。
* 生产环境关闭调试模式。
* 日志不得记录密码、完整 Token、密钥或敏感请求体。
* 审计日志记录重要业务变更。
* 定期更新 Go、前端依赖和基础镜像。
* GitHub 仓库不得提交 `.env`、数据库文件、真实用户数据或密钥。

---

## 16. 测试与 CI

GitHub Actions 应承担主要自动化验证职责。

### 16.1 后端

* 格式化检查。
* `go vet`。
* ent 生成代码随仓库提交；Schema 变更时在本地运行 `go generate ./ent` 并提交生成结果，CI 不执行代码生成。
* `atlas migrate validate` 与 `atlas migrate lint` 迁移完整性及安全检查。
* 单元测试。
* SQLite 集成测试（可使用内存 SQLite `file:ent?mode=memory&_fk=1` 加速测试）。
* PostgreSQL 集成测试。
* 并发生产登记测试。
* 构建多个目标平台二进制。

### 16.2 前端

* TypeScript 类型检查。
* ESLint。
* 单元测试。
* 生产构建。
* PWA 构建产物检查。
* API 类型生成结果检查。

### 16.3 端到端测试

至少覆盖：

 1. 管理员登录和刷新 Token。
 2. 多设备同时登录。
 3. 新增、编辑和查询羊只。
 4. 上传、替换和查看历史照片。
 5. 新增配种记录。
 6. 确认怀孕和调整预产期。
 7. 登记生产及创建羔羊档案。
 8. 羊只出售、死亡和淘汰。
 9. 日历和提醒计算。
10. 备份、恢复和数据一致性。

---

## 17. GitHub 项目组织建议

建议仓库采用 Monorepo：

```text
entatlas/
├── backend/
│   ├── cmd/
│   ├── ent/
│   ├── internal/
│   ├── migrations/
│   ├── atlas.hcl
│   └── ...
├── frontend/
├── docs/
│   ├── PRD.md
│   ├── DATABASE.md
│   ├── PAGE-INTERACTION.md
│   └── TECHNICAL-ARCHITECTURE.md
├── deploy/
│   ├── docker/
│   └── podman/
├── .github/
│   └── workflows/
├── compose.yaml
├── LICENSE
├── README.md
└── .gitignore
```

优点：

* 前后端版本统一。
* ent Schema、Atlas 迁移文件与 OpenAPI 契约可在同一仓库校验。
* 单次提交可以同步修改数据模型、API 和前端。
* GitHub Actions 可统一执行构建和测试。
* 文档、部署文件和源代码保持同步。

---

## 18. 实施阶段建议

### Phase 1：工程骨架

* 初始化 Go + Gin。
* 配置 ent Schema 框架与 `atlas.hcl` 迁移工作流。
* 初始化 React + TypeScript + Vite。
* 建立统一配置和日志。
* 建立 SQLite 连接与 Atlas 初始迁移。
* 建立 OpenAPI 基础结构。
* 实现 Docker / Podman 和二进制启动。

### Phase 2：基础业务

* 管理员登录和多设备会话。
* 羊只档案。
* 照片本地存储。
* 羊只状态历史。
* 审计日志。

### Phase 3：繁殖与生产

* 配种记录。
* 预产期计算和调整历史。
* 怀孕确认。
* 生产登记事务。
* 羔羊档案。

### Phase 4：前端体验

* 首页统计。
* 羊只列表和详情。
* 日历。
* 提醒。
* 手机响应式适配。
* PWA 安装和静态资源缓存。

### Phase 5：可靠性

* 自动化备份。
* 恢复流程。
* SQLite 并发压力测试。
* PostgreSQL 兼容测试。
* 安全检查和部署文档。

---

## 19. 待最终确认事项

| 事项 | 当前建议 | 状态 |
| --- | --- | --- |
| ORM / 实体框架 | ent (`entgo.io/ent`) | 已确认 |
| 数据库迁移 | Atlas (`atlasgo.io`) | 已确认 |
| SQLite 驱动 | CGO (`mattn/go-sqlite3`) 或纯 Go (`modernc.org/sqlite`) | 待结合交叉编译需求确认 |
| SQLite 并发 | WAL + busy_timeout + 外键开启 + 事务与唯一约束 | 推荐 |
| Refresh Token 存储 | HttpOnly Cookie + 服务端哈希会话记录 | 待结合域名和部署方式确认 |
| Access Token 存储 | 短期内存保存 | 推荐 |
| 备份频率 | 每日自动备份作为起点 | 待确认 |
| 备份位置 | 本地 + 可选 S3 异地备份 | 待确认 |
| 备份加密 | 支持加密 | 待确认 |
| PWA 缓存 | 缓存静态资源，不缓存敏感 API 数据 | 推荐 |
| API 契约 | OpenAPI | 推荐 |
| 多用户权限 | 第一阶段不实现 RBAC | 已按单管理员范围设计 |
| 多实例 | 第一阶段不支持 SQLite 多实例共享 | 已按单实例设计 |
| PostgreSQL 数据迁移 | 允许人工处理，提供迁移指引 | 已确认 |

---

## 20. 最终架构结论

ENTAtlas 第一阶段采用：

* **后端：** Go + Gin + ent + Atlas。
* **数据库：** SQLite 默认，PostgreSQL 作为可选后端。
* **前端：** React + TypeScript + Vite。
* **UI：** shadcn/ui + Tailwind CSS。
* **前端数据层：** TanStack Query。
* **路由：** React Router。
* **表单：** React Hook Form + Zod。
* **API 契约：** OpenAPI。
* **认证：** JWT Access Token + Refresh Token，服务端维护设备会话。
* **图片：** 本地文件系统默认，预留 S3 兼容存储。
* **PWA：** 支持安装和静态资源缓存，数据操作必须联网。
* **部署：** Docker / Podman 与独立二进制；生产可选 Go `embed`；同时支持 API-only 模式。
* **架构风格：** 模块化单体、前后端解耦、Schema 驱动与 Repository / Service 分层。

该架构满足当前单管理员、多设备、3–5 人同时在线的使用规模，同时借助 ent 与 Atlas 的强类型和声明式迁移能力，保留未来独立 App 客户端、PostgreSQL 和 S3 存储的扩展空间。

**架构原则：先保证数据正确、部署简单和恢复可靠，再引入更复杂的分布式能力。**