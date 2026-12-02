# 改动声明（Apache-2.0 §4(b)）

本文件列出 EMPSec 相对上游开源基线版本 1.7.18 的全部改动。按 Apache License 2.0 第 4(b) 条，所有被修改的文件在此显著标注为已修改。

## 基线与核对方法

- 基线：本地留存的上游 1.7.18 未改动源码副本（其中的 `exe` / `config.yaml` / `data` 是本机对比时生成的，不作为基线源码）。
- 方法：`diff -rq` 逐目录比对 `internal/`、`agents/`、`skills/`、`web/`，并对 `config.example.yaml`、`README.md`、`README_CN.md`、`run.sh`、`go.mod` 单文件比对。
- 核对时间：2026-11-29。结果：`run.sh`、`go.mod`、`go.sum` 与基线一致（未改动）；`LICENSE` 原样保留。

## 一、11-28 期：多智能体协作增强（T2 / T3）

**新增文件**

- `internal/agents/model_channel_test.go`
- `internal/multiagent/agentic_graceful_shutdown_middleware.go`
- `internal/multiagent/agentic_graceful_shutdown_middleware_test.go`
- `agents/adviser.md`、`agents/enricher.md`、`agents/memorist.md`、`agents/reflector.md`、`agents/summarizer.md`、`agents/tool-call-fixer.md` —— 6 张协作型子代理卡（相对基线均为新增文件，全部 `tools: []`）

**修改文件**

- `internal/agents/markdown.go`、`internal/handler/markdown_agents.go` —— 角色卡 `model_channel`（per-agent 模型通道，T2）
- `internal/multiagent/eino_orchestration.go`、`eino_single_runner.go`、`eino_agentic_chat_model_tail_middleware.go`、`eino_chat_model_tail_middleware.go` —— 优雅关停中间件接线（T3）与 T2 传递
- `agents/orchestrator.md` —— Deep 主代理检索顺序（①思路检索 → ②本地打法 → ③工具探测）

## 二、云端经验库对接（L0 / L1 / L2）

**新增文件**

- `skills/memory-kb-contract/SKILL.md` —— 契约 Skill，以具体词/多词组合 `query` 为检索主路径
- `config.memory-mcp.fragment.yaml`、`config.yaml` —— L0 外部 MCP 挂载片段与运行配置（`memory-mcp`；12 工具中 4 个只读工具启用、8 个禁用）
- `run_with_token.py` —— 本地启动脚本，Token 仅经环境变量注入，不落盘、不回显
- `start.bat` —— Windows 启动入口（本机走 `run_with_token.py`；分发场景若会话已设 `MEMORY_MCP_TOKEN` 则直接启动 exe，无需 Python / CherryStudio）。支持 `start.bat` / `--http` / `--check`；输出纯 ASCII、文件 CRLF 无 BOM，规避中文代码页乱码。Token 不落盘、不回显

**修改文件**

- `agents/orchestrator.md`，以及新增卡中的 `memorist.md`、`reflector.md`、`enricher.md` —— 检索口径改为具体词 `query`、云端不可用时降级为本地打法（后三者相对基线仍属新增文件）

> 云端经验库服务端为独立系统，本仓库及本发行版对其零改动。

## 三、11-29 期：定名 EMPSec + 去掉 GitHub 指向 + 来源声明

**品牌替换**（显示名 → `EMPSec`，OTel `service_name` → `empsec`）

- Web：`web/templates/index.html`（标题、2 处字标、logo alt、机器人文案、placeholder；删除右上角 GitHub 按钮；新增登录页来源声明）、`web/templates/api-docs.html`、`web/static/i18n/zh-CN.json`、`en-US.json`、`web/static/js/chat.js`、`monitor.js`、`hitl-approval-ui.test.cjs`、`web/static/css/c2.css`、`style.css`
- Go 源码：`internal/termout/startup.go` + `startup_test.go`、`internal/agent/default_single_system_prompt.go`、`internal/config/config.go`、`internal/workflow/draft_generator.go`、`internal/mcp/client_sdk.go`、`internal/mcp/server.go`、`internal/app/main_server_tls.go`（自签证书 CN）、`internal/handler/openapi.go`、`internal/handler/robot.go`、`internal/robot/ilink/client.go`、`internal/multiagent/orchestrator_instruction.go`、`runner.go`、`eino_summarize_transcript.go` + `eino_summarize_test.go`、`internal/c2/types.go`
  - 注：`eino_summarize_transcript.go` 的 `transcriptPersonaStartMarker` 与系统提示词强耦合，已同步修改并保持测试断言一致，定向 `go test` 通过。
- 配置与文档：`config.yaml`、`config.example.yaml`、`config.memory-mcp.fragment.yaml`、`run_with_token.py`、`agents/orchestrator*.md`、`README.md`、`README_CN.md`

**去掉的 GitHub 指向**：界面 GitHub 按钮、i18n `header.github`、README 中的 `git clone` 上游仓库命令与 404 星链链接。全项目已无任何指向上游仓库的可点击链接。来源声明中**不**含任何回指上游仓库的链接。

**来源声明**：`web/templates/index.html` 登录卡片底部 + i18n `login.originNote`（中英双语）、README 中英「来源与许可 / Origin and License」小节；同时修正全文替换造成的一处上游荣誉虚假归属（原 README 把上游入选 404 星链计划误写成本衍生版的归属，该段已删除，上游荣誉不由本衍生版继承）。

**新增本批合规件**：`NOTICE`、`MODIFICATIONS.md`（本文件）、`THIRD_PARTY_NOTICES.md`

## 四、11-29 期（续）：去掉 `/static/logo.png`

**删除文件**：`web/static/logo.png`（86,862 B，上游图形 logo）—— 运行时不再提供该图片；删除前已备份到工作区 `D:/tmp/workbuddy/2026-11-28-13-39-40/_removed_assets/logo.png` 供回滚。

**修改文件**

- `web/templates/index.html` —— 删除 header 中的 `<img src="/static/logo.png" class="brand-logo">`，保留纯文字 `EMPSec` 字标、`.logo` 容器与版本徽章
- `web/templates/api-docs.html` —— favicon 引用由 `/static/logo.png` 改为仍保留的 `/static/favicon.ico`（避免 404 / 无图标）
- `web/static/css/style.css` —— 删除仅服务于该图片的 `.brand-logo` 定义、`.header-logo-link:hover .brand-logo` 规则及响应式媒体查询中的同名定义；`.logo` / `.brand-wordmark` / `.header-logo-link` 布局样式保留
- `docs/zh-CN/troubleshooting.md`、`docs/en-US/troubleshooting.md` —— 静态资源连通性探测示例的 URL 改用 `/static/favicon.ico`

**范围外保留**：`web/static/favicon.ico`；`images/logo.png` 及 README 顶部引用；`plugins/browser-extension/.../panel.css` 中同名的 `.brand-logo` 类（属浏览器扩展自身图标，使用 `icon48.png`）；`web/static/js/chat.js` 报告封面 canvas 绘制的图形；i18n 与 Go 源码零改动，二进制无需重编。

## 五、11-29 期（续二）：per-agent 模型通道可在界面配置

**背景**：T2（见第一节）已在运行时支持角色卡 `model_channel -> ai.channels` 的 per-agent 模型通道，但 Web 界面完全没有该字段，且界面保存会把手工填写的值抹掉。本批为纯前端补齐 + 配置示范，Go 源码零改动。

**修改文件**

- `web/templates/index.html` —— Agent 编辑弹窗新增「模型通道」输入（`<input list>` + `<datalist>`，可输入亦可下拉选择），附中英双语说明
- `web/static/js/agents.js` —— 新增 `loadAIChannelOptions()`：从 `/api/config` 读 `ai.channels` 的 ID 与显示名，**不把 api_key 写入 DOM**；无 `config:read` 权限或请求失败时静默降级为手动输入。列表并发取详情以显示每个 Agent 当前通道（列表 API 不返回该字段）。`showAdd` 重置、`edit` 回填、`save` 提交三处均带 `model_channel` —— **修复界面保存会抹掉该字段的缺陷**
- `web/static/i18n/zh-CN.json`、`en-US.json` —— 新增 `fieldModelChannel` / `fieldModelChannelPlaceholder` / `fieldModelChannelHint` / `channelLabel` / `channelDefault` 五个键
- `web/static/css/style.css` —— 追加 `.agent-channel-hint` 列表徽章样式
- `config.yaml`、`config.example.yaml` —— `ai.channels` 下新增 2 个示例通道 `qwen-plus` / `deepseek-chat`（各自独立 `api_key` / `base_url` / `model`；api_key 为 `sk-REPLACE_ME` 占位，非真实凭据）
- `agents/memorist.md`、`agents/reflector.md`、`agents/adviser.md` —— front matter 显式示范 `model_channel: qwen-max`

**范围与已知边界**

- 采用「引用通道」形态：角色卡只存通道 ID，凭据集中在 `ai.channels`，不把 api_key 散落到 22 个 `.md` 文件。
- `model_channel` 仅对子代理生效；主代理（orchestrator / plan-execute / supervisor）仍走会话默认通道。
- `ai.channels.api_key` 目前**不支持** `${VAR}` 环境变量展开（该机制仅作用于 `external_mcp.servers`），后台保存配置会把明文写回 `config.yaml` + `.backup`；示例通道的占位 key 一旦被选中会导致请求失败（通道存在即不回退默认通道）。这两项留待后续处理。
- 纯前端 + 配置 + 角色卡改动，Go 源码未改，`empsec.exe` 无需重编。

**验证**：`go test ./internal/agents -run TestModelChannel` 通过；8094 隔离实例（独立 `agents_dir` 副本 + 独立 data）端到端验证：`/api/config` 返回 3 个通道、GET 详情返回 `model_channel`、PUT 写回磁盘保留、页面含新字段与 datalist；验证后临时产物全部清理，项目 `agents/` 资产未被 PUT 污染。

## 六、11-29 期（续三）：固定内置 admin 默认密码

**背景**：上游在全新数据库首次启动时用 `GenerateStrongPassword(24)` 随机生成 admin 密码，只在启动横幅打印一次，数据库仅存 bcrypt 哈希。本衍生版改为可配置的固定初始密码，便于本地与分发场景直接使用已知凭据。

**修改文件**

- `internal/config/config.go` —— `AuthConfig` 新增 `DefaultAdminPassword string`，yaml 键 `default_admin_password`，`omitempty`；**`json:"-"` 确保不通过 `GET /api/config` 泄露明文**。留空即完全恢复上游随机生成行为。
- `internal/security/auth_manager.go` —— `AuthManager` 新增 `bootstrapPassword` 字段与 `SetBootstrapPassword()`；`AttachRBACStore` 在 `RBACNeedsAdminPassword()` 为真时优先采用配置值，否则仍走随机生成。**函数签名保持不变**，因此另外 3 处既有调用（`app.go` 与 2 个测试）无需改动；密码仍经 `HashPassword`(bcrypt) 写入，校验仍走 `VerifyPasswordHash`，会话与权限解析未改。
- `internal/app/app.go` —— 创建 AuthManager 后按 `cfg.Auth.DefaultAdminPassword` 接线。
- `internal/security/auth_manager_bootstrap_test.go` —— 新增 `TestAttachRBACStoreUsesConfiguredBootstrapPassword`：固定密码生效、错误密码被拒、**已存在密码不被新配置覆盖**。
- `config.yaml`、`config.example.yaml` —— `auth:` 段新增 `default_admin_password`（示例配置留空） 及中文风险注释（明文、仅初始化生效、分发前应删除）。

**运行时数据变更（非源码）**：当前 `data/conversations.db` 中 admin 的 `password_hash` 用平台自身 `security.HashPassword` + `database.UpdateRBACAdminPassword` 一次性重置为同一固定值；未删库、未改动会话或其他数据。`--reset-admin-password` 交互式重置能力保留。

**范围与已知边界**

- 仅在 **admin 尚无密码**（全新数据库）时生效；用户在「设置 → 修改密码」里改过的值不会被覆盖，重启也不会重复打印初始化横幅。
- 明文存于 `config.yaml` / `config.example.yaml`，后台保存设置生成的 `config.yaml.backup` 也会包含它 → **任何拿到分发包的人都能以 admin 登录，分发前务必删除该行**（删掉即恢复上游随机生成）。`GET /api/config` 不返回该字段（已实测）。
- `handler/config.go` 的 `saveConfig()` 基于 YAML Node 局部更新且没有 `updateAuthConfig`，后台「保存设置」不会抹掉 `auth` 段该行。
- 启动横幅仍沿用上游「只显示一次 / 请立即修改」文案，与固定密码略有出入，本批未改文案。
- 本批改动 Go 源码，`empsec.exe` 已用便携 MinGW（`CGO_ENABLED=1`）重编。

**验证**：`go build ./...` 通过；`go test -run TestAttachRBACStore ./internal/security ./internal/config ./internal/app` 通过；8096 隔离实例（全新空库）验证横幅打印固定密码、登录 200、错误密码 401、`/api/config` 无明文/字段名；同库重启验证不重复引导且固定密码仍可用；运行中的 8080 现有库实测固定初始密码登录 200、错误密码 401。验证后临时配置/日志/数据库全部清理。

## 七、11-29 期（续四）：模型配置命名统一（方案 A）

**目的**：把界面上偏运维口吻的「AI 通道 / 模型通道 / 通道名称」改为一眼能看懂「这是选模型」的说法。采用**方案 A：只改显示文案、注释与 i18n 值**，不改 i18n key、配置键名、HTML id/class、JS 函数/变量名、Go 代码与数据结构；因此**无需重编 exe**。

**命名口径**（用户拍板词族）：

| 位置 | 旧 | 新 |
| --- | --- | --- |
| 集合 / 设置页区块 | AI 通道配置 | 模型配置 |
| 单条显示名字段 | 通道名称 | 配置名称 |
| 默认项 | 默认通道 | 默认模型 / 默认模型配置 |
| 角色卡引用字段 | 模型通道 | **绑定模型** |
| 聊天页会话选择 | AI 通道 | **使用模型** |
| 设置页说明 | 未指定通道的任务 | 为 Agent **指定模型** / 未指定模型的任务 |
| 角色卡说明 | 通道 ID | 配置 ID、**模型来源** |
| 故障切换 | 备用通道 | 备用模型 / 备用模型配置 |

**涉及文件**：`web/static/i18n/zh-CN.json`（38 条值）、`en-US.json`（38 条值）、`web/templates/index.html`（23 处硬编码中文/aria/placeholder）、`web/static/js/chat.js` 与 `settings.js`（i18n 未加载时的中文兜底文案）、`agents.js`（注释）、`config.yaml` 与 `config.example.yaml`（注释）、`docs/zh-CN/configuration.md`（正文）、`hitl-approval-ui.test.cjs` 与 `settings-eino-resilience.test.cjs`（测试断言/用例名）。

**兼容性处理**：`settings.js:2672` 的 `displayAIChannelName()` 原按显示名等于 `'新通道' / 'New Channel'` 判断是否为未命名新建项；i18n 值改为「新模型配置 / New model config」后，判断改为同时接受新旧四种名称，避免旧配置里已存过旧名时显示异常。此外把新建通道输入框的示例占位 `Qwen Max` 改为 `Kimi K3`。

**刻意保留的「通道」**：`web/static/js/monitor.js` 的「主通道」指模型流式输出阶段、`'通道：'` 指通知渠道字段，与 AI 模型配置是不同概念，未改；`settings.js:2672` 兼容数组中的旧词为兼容旧数据而保留。

**明确未改**：i18n key 名（仍为 `aiChannel*` 等）、配置键名（`ai.channels` / `default_channel` / `model_channel` / `model_failover_channels`）、角色卡 front matter 键名、所有 HTML id/class、JS 函数与变量名、Go 源码、API 契约、`config.yaml.backup`（运行时备份，下次保存自动重生成）、`empsec.exe`。

**验证**：两份 i18n JSON `json.loads` 合法（各 58 个顶层 key）；`node --check` 对 `chat.js` / `settings.js` / `agents.js` / 两个测试文件 5/5 通过；`node --test` 两个测试文件共 31 例、30 通过。唯一失败为 `hitl-approval-ui.test.cjs` 的「刷新恢复会话时先完成权威审批配置同步再允许发送」——其断言要求 `hitl.js` 含 `window.csaiHitlDefaultReviewerReady = initHitlDefaultReviewerFromServer()`，而该文件第 1869 行实际为 `= window.csaiHitlDefaultConfigReady`，属上游代码演进后测试未同步的**既有失败**，本批未改动 `hitl.js`，与本改动无关。

**生效方式**：`web/templates/index.html` 由 `LoadHTMLGlob` 在启动时缓存，需**重启服务**；i18n JSON 为静态文件，浏览器建议强刷一次。

## 八、11-29 期（续五）：配置模型名称 + 绑定模型可见下拉

- 用户要求：「配置名称」改为「配置模型名称」；智能体管理里的「绑定模型」增加包含已存在模型的下拉菜单。仍属方案 A（纯前端文案 + DOM/JS，不动键名、Go 代码与数据结构）。
- 文案：`settingsBasic.aiChannelName` 中文 `配置名称 → 配置模型名称`、英文 `Config name → Model config name`，`index.html:3661` 硬编码 fallback 同步。**外部 MCP 配置模块的 4 处「配置名称」刻意保留**（`configMustBeObject` / `configNameEmpty` / `configEditMustContainName` / `externalMcpModal.formatDesc`），与模型配置无关。
- 新增可见下拉：`index.html:3550` 在 `datalist` 之后、hint 之前新增 `<select id="agent-md-channel-select">`，置于同一 `.form-group` 内以继承 `.form-group select` 既有样式（未改 CSS）。
- `agents.js`：`loadAIChannelOptions()` 由「只填 datalist 的 ID + 显示名」升级为**同时填 datalist 与 select**，选项文本改为 `模型名 · 配置名 · 配置 ID [· 默认]`，数据仍来自 `GET /api/config` 的 `ai.channels`，**不把 api_key 写入 DOM**；新增 `onAgentChannelSelectChange()`（选中即回填 input）与 `syncAgentChannelSelect()`（反映当前值、自定义 ID 补项、切换时清理）；新建弹窗与编辑载入详情两处补同步调用。输入框仍是唯一数据源，`saveMarkdownAgent()` 读取逻辑未改。
- i18n 新增 3 个 key（`agentsPage.channelSelectPlaceholder` / `channelSelectAria` / `channelCustomOption`），中英各一份；`fieldModelChannelHint` 两份 + `index.html` 同步补「也可从下方下拉直接选择已配置模型」。
- 兼容保护：`escapeHtml` 定义在 `api-docs.js`，新代码在 `try` 外也会调用 → 加局部 `esc` 降级（沿用 `audit.js` 风格）；跨 section 复用 `settingsBasic.aiChannelDefaultBadge` 做「默认」标记，并防 `window.t` 未就绪时回显 key 原文。
- 验证：`node --check` 通过；模拟 DOM 跑通 `loadAIChannelOptions` **15/15**（下拉含真实模型名 / ID / 默认标记、无 api_key、选中回填、自定义 ID 不丢且可清理、datalist 与 select 选项数一致）；`node --test` 两文件 31 例 30 pass / 1 fail，失败项为既有 `hitl.js` 断言问题，未触碰。
- 生效：纯前端 + HTML 模板，**无需重编 exe**；`index.html` 由 `LoadHTMLGlob` 启动时缓存 → 需重启服务；i18n JSON / `agents.js` 为静态文件 → 浏览器强刷。

## 九、11-29 期（续六）：绑定模型下拉修复（单控件 + 破缓存）

- 用户反馈上一版「下拉菜单里啥也没有」「由一个输入框变成了两个」。两个现象同源，**第八节的双控件方案已整体作废**。
- 根因：① `web/templates/index.html:6797` 的 `<script src="/static/js/agents.js">` 是**唯一不带 `?v=` 版本号**的脚本，浏览器缓存旧 JS —— 旧代码只填 `datalist`、完全不碰新加的 `<select>`，故下拉为空；② 上一版保留原 `<input>` 又另加 `<select>`，视觉上成了两个控件。
- 实测确认后端正常：登录 `admin` 后 `GET /api/config` 返回 `ai.channels` 3 条（`default` / `default-2` / `qwen-plus`，各有 `name` 与 `model`）、`default_channel: default-2`；`GetConfig` 直接返回 `h.config.AI`（`handler/config.go:375`），`AIConfig.Channels` 的 json tag 为 `channels`（`config.go:843`）。故问题纯在前端。
- 修复：**合并为单个 `<select id="agent-md-model-channel">`**，删除原 `<input>`、`<datalist>` 与第二个 `<select>`。沿用原字段 id，`saveMarkdownAgent()` 的 `document.getElementById('agent-md-model-channel').value.trim()` **零改动**；`<label for>` 与 `.form-group select` 既有样式自动继承，未改 CSS。
- `agents.js`：新增模块级 `markdownAgentChannelValue` 作 pending 值，解决「详情接口」与 `/api/config` 返回顺序不固定的竞态（两处均调 `syncAgentChannelSelect()`）；`loadAIChannelOptions()` 改为只填这一个 select，先放占位项保证接口慢/失败时下拉也不空，成功后再重建为 `留空 = 跟随默认模型` + 各模型；删除 `onAgentChannelSelectChange()`。旧模板下若刷新到新 JS，`sel.tagName !== 'SELECT'` 时直接跳过以免报错。下拉项文本为 `模型名 · 配置名 · 配置 ID [· 默认]`，**不把 api_key 写入 DOM**；绑定了已删除通道（如 `qwen-max`）的旧卡会补「自定义 / 未匹配」项，避免保存时被静默抹掉。
- **破缓存**：`agents.js` 的 script src 改为 `/static/js/agents.js?v=20261129-2`（与项目其它脚本的版本号惯例一致）。
- i18n：删除不再使用的 `channelSelectPlaceholder` / `channelSelectAria`（中英各 2），保留 `channelCustomOption`；`fieldModelChannelHint` 中英 + `index.html` 改为「从下拉选择已配置的模型…留空 = 跟随默认模型」。
- 验证：`node --check` 通过；模拟 DOM **17/17**（含竞态 A 详情先到 / 竞态 B 旧卡 `qwen-max` 不丢值 / 接口失败降级 / 无 api_key / 默认标记）；`node --test` 两文件 31 例 30 pass / 1 fail（既有 `hitl.js` 断言问题）；两份 i18n JSON 合法。
- **重启服务并端到端验证**：停旧进程（exe PID 48136 + wrapper）后按原链路 `python run_with_token.py`（默认 `--https`，Token 仅内存注入）重启。实测 `GET /` 返回单 select（旧 input / 旧第二 select 均为 0、带 `?v=20261129-2`）、带版本号的 JS 为新版、`/api/config` 仍返回 3 通道、`admin` 登录 200。浏览器仍需**强刷一次**以丢弃旧 JS 缓存。

## 十、11-30 期：绑定模型下拉「保存后回显」加固

**现象**：在智能体管理里选好模型并保存，再次打开编辑时下拉仍显示「留空 = 跟随默认模型」，看不到已选的模型。

**排查结论**：
- 后端无问题：实测 `POST/PUT/GET` 全链路，`model_channel` 正确写入 `agents/*.md` front matter 并由详情接口返回（如 `adviser.md` = `default-2`）；`internal/handler/markdown_agents.go:135/151/268`、`internal/agents/markdown.go:35/286/508` 读写键名一致。
- 服务返回的模板与 JS 均为最新版（单 `<select>`、`?v=20261129-2`）。
- 根因在前端：`editMarkdownAgent()` 原先**只在 `deferModalContent()` 的双 rAF 回调里**赋值 `markdownAgentChannelValue` 并调用 `syncAgentChannelSelect()`。双 rAF 在后台标签页会被节流，回调内任何异常还会被同函数的 `catch` 静默吞掉——只要这一步没执行，pending 值就是空，下拉回到第一项「留空」。6 组网络时序矩阵证明，只要回调正常执行，原有竞态处理本身是健壮的。

**改动**（纯前端，未动 Go / 配置 / 数据结构）：
- `web/static/js/agents.js`：详情返回后**立即**（双 rAF 之前）赋值 `markdownAgentChannelValue` 并 `syncAgentChannelSelect()`；defer 回调里保留一次 `syncAgentChannelSelect()` 兜底，覆盖 defer 期间 `loadAIChannelOptions()` 重建 options 的情况；`catch` 增加 `console.error('editMarkdownAgent:', e)`，避免静默失败。
- `web/templates/index.html`：`agents.js?v=20261129-2` → `?v=20261129-3` 破浏览器缓存。

**验证**：模拟 DOM 14/14 通过，含 5 组正常时序、**3 组「defer 回调被跳过」**（旧实现必失败、新实现仍回显）、「选 `qwen-plus` 保存后再次打开回显 `qwen-plus`」、绑定已删除通道的自定义项。`node --check` 通过；前端测试 31 例 30 pass / 1 fail（`not ok 3` 为既有 `hitl.js` 断言问题，未触碰）。已按原链路重启服务，端到端实测：登录 200、`GET /` 返回单 select + `?v=20261129-3`、版本化 JS 含三处新代码、`/api/config` 3 通道、`adviser.md` 详情 `default-2`。

**生效**：`index.html` 由 `LoadHTMLGlob` 启动时缓存 → 已重启；浏览器需**强刷一次**（`Ctrl+F5`）丢弃旧 `agents.js` 缓存。

## 十一、11-30 期（续）：主代理「绑定模型」字段隐藏与正确入口指引（方案 A）

**现象**：在智能体管理里编辑**主代理卡**（`orchestrator*.md`），选模型保存后再次打开仍显示「留空 = 跟随默认模型」；进而用户问「主代理只能使用默认模型吗」。

**排查结论（实测，后端 bug + 设计限制叠加）**：
- 主代理卡详情 GET 走 `internal/agents/markdown.go:405-425` 的 `ParseMarkdownSubAgent` → orchestrator 分支 `orchestratorFromParsed` → `orchestratorConfigFromOrchestrator`（`:236/:255`），这两个结构**完全没有 `ModelChannel` 字段**；只有普通子代理走 `subAgentFromFrontMatter`（`:286`）才读 `model_channel`。故 `GetMarkdownAgent` 对主代理恒返回 `model_channel: ''`。
- 但写入侧 `BuildMarkdownFile`（`:508`）与 PUT（`markdown_agents.go:268`）**会**写该字段——实测三张主代理卡磁盘 front matter 均有 `model_channel`（`default-2` / `default` / `default-2`），详情 GET 却全空，即「写得进、读不出」。这与第十节修的子代理前端时序是两码事。
- 更关键：`runner.go` 主代理用 `appCfg.OpenAI`（会话选择 / `ai.default_channel`），**运行时不读角色卡的 `model_channel`**。故该字段对主代理是三重无效：能选 → 存盘 → 读不回 → 运行时也不认。
- **主代理换模型的有效入口**：聊天页「会话设置 → 使用模型」下拉（`chat.js` `aiChannelId` → 后端 `configForAIChannel()` → `cfgCopy.OpenAI`），作用于 4 种对话模式，全局 localStorage 偏好；机器人 / 批量任务走 `ai.default_channel`。主代理**不是只能用默认模型**。

**方案 A（用户拍板）：诚实、不误导、零重编、不碰 runner**——不再让用户看到一个选了没用的字段，改指到正确入口；同时保证编辑保存不抹掉磁盘已有值。

**改动**（纯前端，未动 Go / 配置 / 数据结构，**无需重编 exe**）：
- `web/templates/index.html`：「绑定模型」form-group 给 label/select/hint 加 id，新增 `agent-md-orchestrator-channel-notice` 提示块（默认 `display:none`），文案明确「主代理请在聊天页『会话设置 → 使用模型』切换；此字段仅对子代理有效，已隐藏」；修掉误导性的「主代理暂不生效」为「主代理请在聊天页『会话设置 → 使用模型』中切换」；`agents.js?v=20261129-3` → `?v=20261130-1`。
- `web/static/i18n/zh-CN.json`、`en-US.json`：`agentsPage.fieldModelChannelHint` 同步改句，新增 `orchestratorChannelNotice` 文案键（中英各一），key 对齐 45 个。
- `web/static/js/agents.js`：新增 `applyAgentChannelVisibility(forceOrch)`（主代理隐藏字段三元素 + 显示 notice，子代理反之）、`bindAgentRoleVisibility()`（role 下拉 change 时动态显隐、单次绑定）、`markdownAgentOrchRawChannel`（从详情 `raw` 用正则还原磁盘原 `model_channel`）。`editMarkdownAgent()` 详情到手即按 `is_orchestrator` 立即显隐（不依赖双 rAF）并用 raw 兜底选中值；`showAddMarkdownAgentModal()` 重置为显示；defer 里 role 赋值后再同步一次；`saveMarkdownAgent()` 主代理保存时若控件值为空则用 raw 原值回填，**防止「打开→保存」把磁盘已有 `model_channel` 抹成空**。

**验证**：模拟 DOM **24/24 通过**（主代理隐藏三元素 + notice 显示、raw 解析 `default-2`（含带引号 / 无字段边界）、保存兜底不抹空、子代理正常回显、新建 role 切换显隐、监听不重复）；`node --check` 通过；前端测试 31 例 30 pass / 1 fail（`not ok 3` 为既有 `hitl.js` 断言问题）。已按原链路重启服务，端到端实测：登录 200、`GET /` 含三个新 id + 新文案 + `?v=20261130-1`、误导句消失、版本化 JS 含三处新逻辑、`/api/config` 3 通道、三张主代理卡详情 `raw` 均含 `model_channel` 行。

**生效**：`index.html` 由 `LoadHTMLGlob` 启动时缓存 → 已重启；浏览器需**强刷一次**（`Ctrl+F5`）。

**明确未做（方案 B，未拍板）**：让主代理卡的 `model_channel` 真正生效需改 `ParseMarkdownSubAgent` orchestrator 分支补字段 + `runner.go` 主代理按卡解析通道 + 定「会话下拉 vs 卡」优先级 + 重编 exe + 多代理回归。工作量大且与会话级下拉语义冲突，本次不做。后端 GET 对主代理不返回 `model_channel` 的解析行为**保持原样**（字段已隐藏、值由 raw 兜底，不再影响用户）。

## 十二、编译产物与运行时目录（非源码改动）

- `empsec.exe` —— `CGO_ENABLED=1` 重编产物（149,705,935 B，含第六节固定默认密码改动）；历史备份 `empsec.exe.pre-emsec.bak`（EMPSec 改名版）、`empsec.exe.pre-fixedpwd.bak`（本批之前版本）
- `toolchain/mingw64/` —— WinLibs GCC 14.2.0 便携构建工具链，仅构建期使用，不随二进制分发
- `data/`、`internal/workflow/data`、`config.yaml.backup` —— 运行时数据或历史备份，不属于源码改动

## 十三、明确未改动

- `go.sum` / `LICENSE` 原文（`go.mod` 与 `run.sh` 已在去品牌化批次中变更）
- 治理五件套（HITL 审批、调用拦截、审计、RBAC、工具结果兜底）的**认证 / 授权 / 审计行为逻辑**（第六节仅改动 RBAC 初始化阶段的初始密码来源；密码校验、会话、权限解析均未改）
- `internal/handler/fofa.go`、`webshell.go`、`webshell_probe.go` 的 HTTP User-Agent 字符串，以及 `fofa_test.go` 的测试数据
- `knowledge_base/`、`skills/specialized-attack-playbooks/`、`skills/component-vuln-intel/` 等技术内容与其中的外部参考链接
- 去品牌化批次之前的内部标识符；本轮已统一改为 `empsec-*` 前缀
- 去品牌化批次之前的 Go module 路径与二进制文件名；本轮已改为 `empsec`

## 合规边界说明

本文件与 `NOTICE` 一起构成 Apache-2.0 §4(b) 的「显著变更声明」，采用集中式清单做法。若分发对象的法务要求**每个被修改文件头部逐一带变更注释**，需另行逐文件加注。本声明为工程与合规记录，不构成正式法律意见；公开分发或商用前建议由法务复核 §4 / §6 与商标状况。

## 十四、去品牌化（2026-12-01）

本轮对源码树执行统一去品牌化改写，不再出现上游项目名称：

- Go `module` 路径统一改为 `empsec`，全部 `internal/`、`cmd/`、`web/` 等
  源码中的 import、字符串常量与注释同步替换；`go.mod` 同步更新。
- 工具与内部标识符统一改为 `empsec-*`：工具错误前缀、MCP 默认服务名、
  OTel tracer / span / 属性名、工作流注册名、主代理 ID、环境变量、localStorage 键、
  前端 MCP 配置示例键名等。
- 前端 UI 与 i18n：移除主页「基于上游二次开发」副标题；登录页归属说明改为
  中性合规表述；其余品牌文字统一为 EMPSec。
- 二进制文件名统一为 `empsec` / `empsec.exe`，
  systemd ExecStart、Description、全局启动器引用同步更新；两端均以 `-trimpath`
  重编，消除编译机绝对路径。
- 文档品牌与来源说明改为中性表述；`LICENSE` 原文按 Apache-2.0 要求原样保留，
  `NOTICE` 以本轮中性版本替换并保留版权与归属信息。
- 按本次范围**未改动**：`plugins/` 下插件目录名、Java 类名与构建产物，
  示例 skill 目录名，以及上述文档中指向这些目录的路径引用。

## 十五、恢复上游署名字样（2026-12-02）

应要求恢复**来源署名**，仅涉及归属文字，不回滚工具名与内部标识符的去品牌化结果：

- Web 主页品牌字标下重新显示「基于 CyberStrikeAI 二次开发」，登录页归属说明改为
  「本产品基于 CyberStrikeAI 二次开发，详见 NOTICE。」；`zh-CN.json` / `en-US.json`
  的 `header.originNote`、`login.originNote` 同步更新。
- `README.md` / `README_CN.md` 的来源与许可段落、`NOTICE` 中英文署名明确点名
  CyberStrikeAI；同时保留非官方衍生版、上游停止分发、无背书等合规声明。
- 工具错误前缀、MCP 服务名、OTel、工作流注册名、主代理 ID、环境变量、
  localStorage 键、二进制名、Go module 路径等仍为 EMPSec；`plugins/` 目录与
  类名维持原状。
