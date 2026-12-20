# UI/UX 升级报告 — 牧记（Sheep Manager）

日期：2026-12-20

## 1. 参考与设计方向

- 参考 [VoltAgent/awesome-design-md](https://github.com/VoltAgent/awesome-design-md) 收录的设计系统文档，吸收 Linear 的排版克制与层级、Vercel 的留白与高对比、Notion 的暖色表面、Stripe 的金融数据呈现和 Tailwind 的工程化一致性。
- 结合项目定位（单人管理、单实例、移动端优先、中文界面）确定 **Field Ledger / 牧场手账** 方向：暖纸色画布、深松绿主色、清晰的数字排版、克制的边框与阴影，并完整支持浅色/深色主题。
- 设计规范落地为根目录 [`DESIGN.md`](DESIGN.md)，与实现 token、组件类名和交互规则逐项对应。

## 2. 主要界面与体验改动

### 全局与导航

- 建立浅/深两套运行时 CSS 变量：`canvas`、`surface`、`subtle`、`sunken`、`line*`、`ink*`、`muted`、`faint`、`primary*`、`hero`、`overlay`、`focus`，以及完整的 `brand-*` 与 `warn/danger/info/violet` 状态色阶；Tailwind 主题通过 `@theme inline` 映射，页面统一使用语义类。
- 新增主题系统：`system` / `light` / `dark` 三态偏好，写入 `localStorage`（`sheep-manager.theme`），默认跟随系统并监听系统切换；`frontend/public/theme-init.js` 在首帧前应用主题，避免闪烁且符合现有 CSP（禁止内联脚本）。
- Header 与 AuthShell 增加主题切换按钮；设置页新增「外观」三选一分段控件（`role="group"`、`aria-pressed`），说明偏好仅保存在本设备。
- Header/移动底部导航/登录页统一重做：跳过链接直达 `#main-content`；桌面导航与移动底栏采用主色选中态；保留应用切换器（繁殖/经济）并在设置入口展示当前用户名。

### 组件层（`frontend/src/components/ui.tsx`）

- `Button` / `LinkButton`：统一四类变体与两档尺寸（36px / 44px），主按钮使用 `on-primary`，加入 `aria-busy` 与加载态；新增 `IconButton` 统一图标按钮可访问名称与触控尺寸。
- `Input`：支持 `leadingIcon` / `trailing`，搜索框可带图标和清除按钮；原生日期输入保留 Safari 兼容包装层并补充无效态样式；焦点、禁用、无效状态统一 token 化。
- `Field`：自动克隆 `id`、`aria-invalid`、`aria-describedby`，错误 `role="alert"`，提示与错误共用消息节点，保证标签与控件关联。
- `PageHeader`：眉标 + 标题 + 副标题 + 操作区结构，移动/桌面响应式字号。
- `Modal`：移动端底部抽屉、桌面居中；打开时锁滚动、自动聚焦首个字段（无字段则聚焦关闭按钮）、Tab 焦点陷阱、Esc/遮罩关闭、关闭后恢复焦点；关闭按钮扩大至 36px。
- `EmptyState` / `ErrorState` / `ErrorNotice` / `PageLoading` / `Skeleton`：统一空态虚线卡片、图标底、单一动作与加载骨架；卡片内加载改用行骨架而非整页加载器。
- `Badge`：全部使用语义状态 token；`StatusBadge`、`SexDot` 同步迁移；状态始终有文字/图标，不单靠颜色。

### 页面逐项

- **Dashboard**：新 `PageHeader`（今日日期、刷新操作），提醒区、统计卡、快捷操作与产能工具统一 token；移除悬浮位移动画；提醒卡不再重复包含日历链接，保留主操作与确认逻辑。
- **羊只列表/新建/详情/编辑**：搜索组件升级为带图标、清除按钮与防抖体验；新建页照片选择从隐藏 input + label 改为真实按钮触发文件选择（键盘可达）；详情页照片历史按钮补充 `aria-label`/禁用态与 40px 触控区，强制删除复选框使用主色强调。
- **繁殖（配种、生产、预产期）**：列表筛选与状态块 token 化；预产期预览加入 `aria-live="polite"`；新增/编辑表单与详情保留原业务逻辑，仅统一组件与状态呈现。
- **日历**：修复错误颜色类 `bg-info-soft0`；月份切换按钮扩大至 44px 触控区；事件点与选中态在浅/深主题下可辨。
- **历史档案**：分段标签 44px 最小高度、统一选中态与骨架加载。
- **经济模块**：概览页主操作与最近记录加载/错误态优化；统计页柱状图补充 `role="img"`、`aria-label` 与数值标题，成本构成进度条补充 `role="progressbar"` 与 `aria-valuenow/min/max`；台账页新增 300ms 搜索防抖并同步 URL，筛选栏支持清除；交易表单的类型/分摊方式改成语义化 `aria-pressed` 切换组，窄屏网格重排；估值/批次页改用统一 `EmptyState`，修复卡片 padding 冲突与重复底色；分类与核算期间设置拆分成本/收入错误状态，补充输入 `aria-label`，卡片内加载改为骨架，窄屏字段堆叠。
- **登录/初始化/设置/更多**：AuthShell 重写为深松绿品牌区 + 清晰表单卡片；密码可见性开关与强度条无障碍化；系统设置保留时区与登录设备管理逻辑，新增外观设置；更多页统一列表与退出状态。

## 3. 技术实现要点

- **设计 token 架构**：`frontend/src/styles/index.css` 中 `:root` 与 `.dark` 定义 `--tk-*` 变量，`@theme inline` 映射为 Tailwind 语义工具类（如 `bg-surface`、`text-ink`、`border-line`、`text-danger-ink`）。深浅色切换只需切换根类，无需逐页 `dark:` 类。
- **主题运行时**：`frontend/src/lib/theme.ts` 使用模块级 store 与 `useSyncExternalStore`，在 `main.tsx` 渲染前调用 `initTheme()`；首帧前脚本 `public/theme-init.js` 已加入 `index.html` 与 Service Worker 预缓存列表（缓存版本升至 v3）；`manifest.webmanifest` 背景色更新为浅色画布色。
- **CSP 兼容**：主题启动脚本使用外部文件，不引入内联脚本，保持后端 CSP `script-src 'self'` 不变。
- **组件复用**：所有页面继续复用 `ui.tsx` 组件；未新增运行时依赖，未改动 API 契约、查询键、ent schema 或业务数据流。
- **架构测试例外**：`backend/internal/architecture` 原先禁止前端任何 `localStorage`。主题偏好为不含凭据的纯 UI 数据，仅对 `frontend/src/lib/theme.ts` 放开 `localStorage`，其余模块及 `sessionStorage`/`document.cookie` 等限制保持不变。
- **文档预算守卫**：`backend/cmd/doccheck` 允许根目录 `DESIGN.md` 与 `UI_UX_UPGRADE_REPORT.md`，分别为其设置独立字节预算并将总预算提升至 60KB，新增对应通过/超限测试；仍拒绝任意其他 Markdown 文件。
- **无障碍增强**：跳过链接、全局 `:focus-visible` 焦点环、语义地标、表单错误关联、模态焦点管理、`aria-live` 日期预览、图表/进度条 ARIA、实时状态文本、`prefers-reduced-motion` 降级。

## 4. 验证记录

以下命令均在本次改动后运行：

| 检查 | 命令 | 结果 |
|---|---|---|
| 前端类型检查与构建 | `cd frontend && bun run build` | 通过（`tsc --noEmit` + `vite build`，产物生成；仅有 Vite 的 chunk 体积提示） |
| 前端单元测试 | `cd frontend && bun test` | 通过：8 pass / 0 fail（3 个测试文件） |
| 后端测试 | `cd backend && go test ./...` | 通过：148 个测试，53 个包（含 architecture 与 doccheck 测试） |
| 文档检查 | `cd backend && go run ./cmd/doccheck` | 通过：23132 B / 60000 B 预算 |

## 5. 已知限制与后续建议

- 当前验证以类型检查、构建与现有自动化测试为主，未在真实移动浏览器/WebView 中做截图回归；后续可在 iOS Safari 与 Android Chrome 上复核日期输入、安全区与底部导航遮挡。
- 主题偏好仅保存在当前设备；跨设备同步需要后端持久化，目前有意保持本地存储。
- Vite 构建仍提示主 bundle 超过 500KB（升级前已存在），后续如需要可在不改业务的前提下按路由做代码分割。
- 信息/警告/危险色在深色主题下按 WCAG 对比度目标人工核对，但尚未加入自动化对比度测试；后续可在组件测试中补充。
- 未新增或更改任何后端 API、数据库 schema 与权限范围；如需服务端主题偏好或更多端侧设置，应另行评估。
