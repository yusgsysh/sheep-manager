# 牧记 Design System — Field Ledger（牧场手账）

本文档是牧记前端可执行的设计规范，与 `frontend/src/styles/index.css`、`frontend/src/components/ui.tsx` 保持一致。所有页面和组件改动都以此为准。

## 1. 设计理念与识别

- **气质**：温暖纸张底色 + 深松绿主色，像一本克制的纸质牧场手账。信息优先、数字清晰、动作可达。
- **参考来源**：[awesome-design-md](https://github.com/VoltAgent/awesome-design-md) 中 Linear 的排版克制、Vercel 的层级与留白、Notion 的暖色表面、Stripe 的财务数据层级、Tailwind 的工程化清晰度。
- **使用场景**：单人管理、移动端优先、栏舍现场操作；表单要稳、列表要快、状态要一眼可读。
- **避免**：模板化的紫色渐变、玻璃拟态、泛滥阴影、发光按钮、装饰性图标、营销式文案、仅靠颜色表达状态。
- **语言**：界面文案使用简洁中文，状态标签复用 `frontend/src/lib/format.ts`。说明只保留必要规则或约束。

## 2. 颜色系统

颜色全部通过 CSS 变量在 `:root`（浅色）与 `.dark`（深色）间切换，Tailwind 工具类只引用语义 token，不写 `dark:` 覆盖。主题由 `frontend/src/lib/theme.ts` 和 `frontend/public/theme-init.js` 在首帧前应用。

### 2.1 语义 token

| Token | 用途 | 浅色 | 深色 |
|---|---|---|---|
| `canvas` | 页面背景 | `#f4f1e8` | `#0f1511` |
| `surface` | 卡片、输入、浮层 | `#fffdf8` | `#17201a` |
| `subtle` | 次级表面、悬停 | `#f1ede2` | `#1c2720` |
| `sunken` | 凹陷轨道、禁用底 | `#e9e4d7` | `#222f26` |
| `line` | 默认边框 | `#e1dbcc` | `#2b392f` |
| `line-subtle` | 分隔线 | `#ebe6da` | `#233027` |
| `line-strong` | 强调边框、虚线空态 | `#cdc5b2` | `#3e5344` |
| `ink` | 主文字 | `#1b221b` | `#eef3e9` |
| `ink-soft` | 次主文字、标签 | `#374137` | `#d0dac9` |
| `muted` | 辅助文字 | `#586155` | `#9aa898` |
| `faint` | 占位、弱提示 | `#6f776b` | `#7e8c7d` |
| `primary` / `hover` / `active` | 主操作、选中态 | `#285742` / `#214a38` / `#1b3e2f` | `#3c7a5b` / `#438566` / `#33684e` |
| `on-primary` | 主色上的文字 | `#ffffff` | `#ffffff` |
| `hero` | 登录/注册侧栏深底 | `#163126` | `#0c1f17` |
| `overlay` | 模态遮罩 | `rgb(15 22 17 / .52)` | `rgb(3 8 5 / .66)` |
| `focus` | 全局焦点环 | `#2b5341` | `#7bb596` |

### 2.2 品牌与状态色

- 品牌色阶 `brand-50` 至 `brand-950` 支持深浅反相，深色下 `brand-50` 为深底、`brand-700/800` 为浅字，确保 `bg-brand-50 text-brand-700` 这类组合在两套主题都有对比度。
- 状态色均分为 `-soft`、`-line`、`-ink`、`-solid`（警告含 `-soft-strong`）：
  - 成功/正常使用 `brand-*`；警告使用 `warn-*`（浅 `#7c530e` on `#fbf4e3`）；危险使用 `danger-*`（浅 `#9a2b2b` on `#fbeeed`）；信息使用 `info-*`（浅 `#1c5b88` on `#ebf4fa`）；紫/分类辅助使用 `violet-*`。
- **状态永不只靠颜色**：状态徽章同时带中文文本，必要时带图标或点；图表带图例、数值文本与 `aria-label`。
- 主按钮必须搭配 `text-on-primary`；实心危险按钮 `bg-danger-solid text-white`；禁止在浅色背景用 `text-white`。
- 原生日期/数字输入设置 `color-scheme: inherit`；Safari 日期字段由外层 `span` 画边框与焦点环。

## 3. 字体与数字

- 字体栈：`"Noto Sans SC", "PingFang SC", "Microsoft YaHei", system-ui, sans-serif`；等宽/编码使用 `"JetBrains Mono", ui-monospace`。
- 字号层级：
  - 页面标题：24px 移动 / 28px 桌面，`font-bold`、`tracking-[-0.02em]`、行高 tight。
  - 眉标（eyebrow）：10px，大写，`tracking-[0.18em]`，前导 16px 细线。
  - 卡片标题：15px `font-semibold`；正文 14px/行高 1.5–1.6；说明与错误 12px；徽章 11px；页脚式提示 11px。
  - 输入字号 16px（移动端避免 iOS 自动缩放）。
- 数字：金额、数量、日期使用 `tabular-nums` 或 `.tnum`；数字与标签基线对齐，避免窄列换行截断。

## 4. 间距、布局与响应式

- 断点沿用 Tailwind：`sm 640px`、`md 768px`、`lg 1024px`。移动端单列，`sm` 以上双列/多列，`md` 以上显示顶部主导航。
- 页面最大宽度 `max-w-6xl`，水平内边距 `px-4 sm:px-6 lg:px-8`；主内容顶部 `pt-5 sm:pt-7`；底部预留 `page-bottom-space`（含安全区）避免被移动导航遮挡。
- 头部高度 `h-16`（桌面 `sm:h-[72px]`），粘性定位、`bg-canvas/85 backdrop-blur-md`、底部分隔线；移动端底部四栏导航 `min-h-14`，带 `env(safe-area-inset-bottom)`。
- 垂直节奏以 `space-y-4` / `space-y-5` 为主；卡片内边距 `p-4 sm:p-5`；表单字段间距 `space-y-1.5`（标签到控件）与 `space-y-4`（字段到字段）。
- 表单在窄屏可堆叠；数字/日期成对输入可使用 `grid gap-3 sm:grid-cols-2`，筛选条用 `flex-wrap` 不挤压核心标签。
- 空态、错误态与加载态占位与真实内容保持相同宽度，避免布局跳动；卡片骨架使用 `.skeleton`。
- 登录/设置引导页使用双栏 AuthShell：桌面左侧深色 `bg-hero` 品牌区 + 右侧表单，移动端仅表单，右上角提供主题切换。

## 5. 组件规范

核心组件全部来自 `frontend/src/components/ui.tsx`，页面不重复造轮子。

### 按钮与链接

- `Button`：`primary`（主色实底）、`secondary`（surface + line 边框）、`danger`（`danger-solid`）、`ghost`（文字悬停）。
- 尺寸：`sm` 高 36px（`h-9 rounded-lg px-3 text-[13px]`）；`md` 高 44px（`h-11 rounded-xl px-4 text-[15px]`）。移动端主操作使用 `md`。
- 加载中显示 `Spinner` 并设置 `aria-busy`；`disabled` 时降低透明度并禁止指针。
- `LinkButton` 与按钮同外观用于路由跳转；`IconButton` 强制传入中文 `label` 作为 `aria-label`/`title`，提供 36/44px 两档。
- 图标按钮必须有可访问名称；密集操作区（删除、编辑、清除）使用 `h-8 w-8` 或 `h-9 w-9` 并加 `aria-label`。

### 表单

- `Input` 高 44px（`h-11 rounded-xl border-line bg-surface px-3`），支持 `leadingIcon` 与 `trailing`；带图标的搜索框左侧留 `pl-10`，右侧清空留 `pr-11`。
- `Field` 为标签、提示、错误提供统一布局：自动把 `id`、`aria-invalid`、`aria-describedby` 克隆到唯一子控件；错误使用 `role="alert"` 与 `text-danger-ink`，提示用 `text-muted`。`required` 显示星号并带 `aria-hidden`。
- `Textarea` 最小高度 96px；`Select` 使用原生下拉并保留右内边距。
- 所有可交互控件焦点可见：全局 `:focus-visible` 使用 2px `--tk-focus` 外描边，偏移 2px；表单聚焦另有 `ring-4 ring-primary/15` 与边框变色。
- 无效控件边框变 `danger-solid`，日期包装层同样响应内部 `aria-invalid`。
- 表单失败保留已填数据并展示 `ErrorNotice`；未保存状态明确提示，不能把未保存渲染成已保存。

### 卡片、徽章与反馈

- `Card`：`rounded-2xl border-line bg-surface p-4 sm:p-5 shadow-card`；不叠多层阴影，不做悬浮上移动画（仅颜色/边框过渡）。
- `CardTitle`：15px 半粗体，可放右侧操作，标题与操作 `justify-between`。
- `Badge`：胶囊形 `rounded-full px-2.5 py-1 text-[11px]`，使用 `tone` 语义色；`dot` 仅作辅助，不可替代文字。
- `EmptyState`：虚线 `border-line-strong` + 图标底 `bg-brand-50 text-brand-700`，标题 + 可选说明 + 单一主动作；空态文案简洁陈述，例如「还没有养殖批次」+ 新建按钮。
- `ErrorState` = `EmptyState` + `CircleAlert` + 重试按钮；`ErrorNotice` 内联错误条，`role="alert"`。
- 加载：整页用 `PageLoading`；卡片内局部加载用 `Skeleton` 行，不把整页加载器塞进卡片；状态区域带 `role="status"` / `aria-label`。
- `PageHeader`：眉标 + 标题 + 可选副标题 + 右侧主操作/返回按钮；返回按钮 `BackButton` 固定 40px 触控尺寸。
- `Modal`：移动端底部抽屉 `rounded-t-[24px]`，桌面居中 `sm:max-w-md rounded-2xl`；打开时锁定滚动、聚焦首个输入框（否则关闭按钮）、Tab 焦点陷阱、Esc/遮罩关闭（可配置 `dismissible`）、关闭后恢复原焦点；关闭按钮 36px。

## 6. 圆角、阴影与图标

- 圆角：大容器/卡片/模态 `rounded-2xl`（移动底部弹层顶部 24px）；按钮/输入/列表项 `rounded-xl`；小按钮/小图标 `rounded-lg`；徽章/分段胶囊 `rounded-full`。
- 阴影：`shadow-card`（极轻纸面阴影）与 `shadow-float`（模态）；只用于表面分离，不用于强调颜色。
- 图标库：`lucide-react`，线条图标。按钮/导航一般 16–18px；空态 20px；页面不留纯装饰大图。图标颜色随文本 token，不单独使用高饱和色。
- 图表：柱状/进度条使用语义色（品牌绿=收入/正向，警告色=成本），必须提供文本数值、图例与 `role="img"` / `aria-label` 或 `role="progressbar"` + `aria-valuenow/min/max`。

## 7. 交互与动效

- 过渡以 `transition-colors` 为主（150ms），避免 `transition-all` 与位移炫技；仅进入页面使用 220ms `page-enter`，骨架使用 1.6s shimmer。
- 悬停只改变颜色/边框/轻微阴影；按下使用 `primary-active` 或透明度变化。
- 触控目标最小 36px，主要用于移动端导航、输入、按钮与图标按钮达到 40–44px；行内链接式操作用 `min-h-8` 并保留内边距。
- 键盘可达：跳过链接直达 `#main-content`；所有原生按钮/链接可 Tab 聚焦；需键盘操作的隐藏文件输入通过真实按钮触发。
- 搜索输入做 300ms 防抖并同步 URL 状态；清除按钮可一键清空关键词与查询参数。
- 主题：`system` / `light` / `dark` 三态，偏好仅存本机 `localStorage`（键 `sheep-manager.theme`），默认跟随系统；Header 与 AuthShell 提供快捷切换，设置页「外观」提供三选一（`aria-pressed`）。
- 减少动效：`prefers-reduced-motion: reduce` 下关闭平滑滚动并压缩所有动画/过渡时长。

## 8. 无障碍清单

- 状态均可通过文本/图标识别，颜色仅作强化；对比度以浅色 `ink/canvas`、`primary/on-primary` 与深色变量为基准逐页检查。
- 语义地标：`header`、`nav`（带 `aria-label`）、`main#main-content`、`footer` 式底部导航；页面标题用 `h1`，卡片标题 `h2`。
- 表单：每个控件有关联 `label` 或 `aria-label`；错误通过 `aria-describedby` 关联并即时播报；日期预览等动态结果使用 `aria-live="polite"`。
- 模态与确认框：`role="dialog"`、`aria-modal="true"`、`aria-labelledby`，焦点陷阱与恢复；不可逆操作使用 `ConfirmDialog` 二次确认。
- 图片：羊只照片提供清晰 `alt`（如羊只编号），缺失时显示图形占位；装饰性 SVG 加 `aria-hidden="true"`。
- 分割按钮/切换组使用 `role="group"` + `aria-pressed`，不仅靠底色区分。
- 动态加载状态不隐藏焦点；操作完成后保留或恢复焦点到触发位置。
- 触控与安全区：底部导航与固定操作栏适配 `env(safe-area-inset-bottom)`；重要操作不贴近屏幕边缘。

## 9. Do / Don't

**Do**
- 新页面先用 `PageHeader`、`Card`、`Field`、`EmptyState`、`PageLoading` 等既有组件。
- 使用语义 token（`bg-surface`、`text-muted`、`border-line`、`text-danger-ink`）；需要新色时先扩展 `:root` 与 `.dark` 变量。
- 用中文短句表达状态与下一步动作；空态给一个主要动作。
- 移动端优先检查：360px 宽度无横向溢出、触控目标够大、键盘可完成表单与弹窗操作。
- 修改后运行 `cd frontend && bun test && bun run build` 与 `cd backend && go test ./...`。

**Don't**
- 不写硬编码十六进制颜色、Tailwind 默认色（`stone-*`、`rose-*`、`sky-*` 等）或 `text-white` 于浅色表面。
- 不用 `dark:` 为单个页面打补丁；主题由 token 切换。
- 不添加渐变背景、玻璃卡片、悬浮位移动画或多余阴影。
- 不用颜色单独表示状态，不用截断核心标签来塞更多内容。
- 不引入大型 UI 库或新依赖；不改变既有业务逻辑、API 契约与数据模型。
- 不把未保存表单渲染成已保存；不删除历史记录或绕过确认流程。
