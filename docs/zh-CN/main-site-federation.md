# EMPSec ↔ 主站联邦登录与 memory MCP Token 绑定契约 v1

> 状态：已拍板（2026-12-04）。本文件是 P1–P4 实施的唯一契约来源，字段/错误码/签名/状态机以本文为准。
> 范围：EMPSec 用主站账号密码登录；登录后自动取得并注入该用户的 memory MCP token；未申请则强制引导，完成前限制使用。

---

## 0. 已拍板决策

| # | 决策点 | 结论 |
|---|---|---|
| 1 | 新接口部署位置 | memory 站点目录新增独立入口 `empsec_api.php`（16666），不碰 `api.php` 的 console 通道 |
| 2 | `auth.mode` | `hybrid`：主站认证为主 + 本地 empsec 应急兜底 |
| 3 | 「凭证」定义 | 登录响应签发短期 `ticket`（身份凭证），**不返回 MCP token 明文**；token 由服务端后续接口取回 |
| 4 | 影子用户映射 | 默认所有主站用户（`role=1` 普通用户 / `role=2` 管理员）均映射本地 `admin`，即主站账号登录即管理员，可由 `role_mapping` 覆盖；设为 `{}` 则不提权 |
| 5 | 主站不可达 | 拒绝主站账号登录并明确提示；本地 empsec 可兜底；不绕过 token 闸门 |
| 6 | 阻断响应 | `HTTP 428` + `{code:"MCP_TOKEN_REQUIRED"}` |
| 7 | 传输加密 | **本次不做**（现网 http 保持），改为限来源 IP + HMAC 签名 + nonce 防重放 |

---

## 1. 三层凭证模型（互不混用）

| 链路 | 凭证 | 签发方 | 存储 | TTL |
|---|---|---|---|---|
| 浏览器 ↔ EMPSec | 现有 Bearer session token | EMPSec `AuthManager` | 前端 `localStorage['empsec-auth']` + 服务端内存 sessions | `session_duration_hours`（默认 12h） |
| EMPSec ↔ 主站 | HMAC 签名 + 短期 `ticket` | 主站 `empsec_api.php` | 服务端内存 Session，不落盘 | ticket 默认 3600s |
| EMPSec ↔ memory MCP | 用户自己的 Bearer MCP token | 主站 `tokens` 表 | 服务端内存 Session（ctx 注入），前端只见掩码 | 一号一 token，永久（`expires_at=NULL`） |

**红线**：用户 MCP token 明文只存在于 EMPSec 进程内存；不写 DB、不写 config.yaml、不进日志/审计、不进前端 localStorage。前端接口只回 `masked`。静态游客 token 仅保留给系统级后台任务；绑定后的会话内所有 `memory-mcp` 调用必须走用户 token，防止反哺/credibility 记到游客名下。

---

## 2. 主站接口契约（`empsec_api.php`）

### 2.1 通用信封

- Method：`POST`，`Content-Type: application/json`
- 成功：`{"ok":true,"data":{...}}`
- 失败：`{"ok":false,"code":"<CODE>","error":"<中文说明>"}`，HTTP 状态码见 §2.5
- 所有响应 `Content-Type: application/json; charset=utf-8` + `X-Content-Type-Options: nosniff`

### 2.2 HMAC 签名规范

签名头（四个）：

| Header | 含义 |
|---|---|
| `X-EMPSec-ClientID` | 客户端标识，须在 `allowed_client_ids` 中 |
| `X-EMPSec-Timestamp` | Unix 秒（10 位） |
| `X-EMPSec-Nonce` | 一次性随机串（UUID 或 16 字节 hex），`replay_window` 内不得重复 |
| `X-EMPSec-Signature` | `hex(HMAC_SHA256(shared_secret, canonical))` |

canonical 串（用 `|` 连接，均无前后空格）：

```
POST|<path>|<action>|<timestamp>|<nonce>|<sha256hex(raw_body)>
```

- `<path>` 固定 `/empsec_api.php`
- `<action>` 取 body 里的 `action` 值
- `<sha256hex(raw_body)>` 是对**实际发送的 JSON 原始字节**取 SHA-256 的十六进制（PHP 端读 `php://input`，Go 端用 `bytes.NewReader` 的同一份字节，确保两端一致）
- 校验：`abs(now - timestamp) <= 300`；nonce 在 300s 内重复即 `REPLAY`（用 `sys_settings` 或独立 `empsec_nonces` 表实现，优先独立表避免污染既有设置）

### 2.3 接口字段表

#### `action=login`

| 字段 | 方向 | 说明 |
|---|---|---|
| `username`, `password` | 入 | 主站账号密码 |
| `client_id` | 入 | 与 header 一致（双校验） |
| `ticket` | 出 | 短期身份凭证（§2.4） |
| `ticket_expires_at` | 出 | Unix 秒 |
| `uid`, `username`, `role` | 出 | 主站用户信息 |
| `mcp_state` | 出 | `{state, masked, created_at, expires_at, permanent}`（§5） |
| `self_token_enabled` | 出 | bool，来自 `sys_settings.self_token_enabled` |

主站校验：`password_verify` + `status=1` + 写 `login_logs` + 签发 ticket。失败统一 `usleep(300000)` 防时序枚举。

#### `action=token_status`

| 字段 | 方向 | 说明 |
|---|---|---|
| `ticket` | 入 | 有效 ticket |
| `state` | 出 | §5 状态之一 |
| `token` | 出 | **明文 token，仅服务端可见**（前端接口会脱敏） |
| `masked`, `created_at`, `expires_at`, `permanent` | 出 | 展示信息 |

#### `action=token_apply`

| 字段 | 方向 | 说明 |
|---|---|---|
| `ticket` | 入 | 有效 ticket |
| `state`, `token`, `already_existed`, `created_at` | 出 | 幂等：已有则不轮换，`already_existed=true` |

受 `self_token_enabled` 约束：为 `0` 时返回 `SELF_SIGN_DISABLED`。

#### `action=token_validate`

| 字段 | 方向 | 说明 |
|---|---|---|
| `ticket`, `token` | 入 | 用户手填的 token |
| `ok`, `uid_match`, `state`, `reason` | 出 | 校验 token 合法且归属该 ticket 的 uid；防越权用他人身份 |

#### `action=ticket_refresh`（可选但实现）

| 字段 | 方向 | 说明 |
|---|---|---|
| `ticket` | 入 | 未过期 ticket |
| `ticket`, `ticket_expires_at` | 出 | 续签，避免会话内重复输密码 |

### 2.4 ticket 格式

自包含 HMAC（免建表、短 TTL，登出不主动吊销可接受）：

```
ticket = base64url("<uid>|<exp>|<nonce>") + "." + base64url(HMAC_SHA256(shared_secret, "<uid>|<exp>|<nonce>|empsec-ticket-v1"))
```

- `uid` 整数，`exp` Unix 秒，`nonce` 16 字节 hex
- 校验：base64url 解码 → 重算 HMAC 恒定时间比较 → `exp > now`
- 失败一律 `TICKET_EXPIRED`（不区分签名错/过期，避免信息泄露）

### 2.5 错误码表

| CODE | HTTP | 场景 |
|---|---|---|
| `AUTH_FAILED` | 401 | 用户名或密码错误 |
| `ACCOUNT_DISABLED` | 403 | `status != 1` |
| `BAD_SIGNATURE` | 401 | HMAC 不匹配 / client_id 不在白名单 |
| `REPLAY` | 401 | timestamp 超窗或 nonce 重复 |
| `TICKET_EXPIRED` | 401 | ticket 无效/过期/签名错 |
| `SELF_SIGN_DISABLED` | 403 | 自助签发关闭 |
| `TOKEN_INVALID` | 400 | 手填 token 在 tokens 表不存在 |
| `UID_MISMATCH` | 403 | token 属于其他 uid |
| `RATE_LIMITED` | 429 | 按 IP+uid 限流 |
| `BAD_REQUEST` | 400 | 参数缺失/格式错误 |
| `INTERNAL` | 500 | 服务端异常 |

---

## 3. EMPSec 侧接口契约

### 3.1 `POST /api/auth/login`（改造）

请求增加可选字段 `mode`（`"local"` 强制本地登录，缺省走 `auth.mode`）。响应在现有字段上增加：

```
"mcp_state": {"state":"active|none|...", "masked":"mcp_****abcd"},
"auth_source": "mainsite|local"
```

`hybrid` 逻辑：
1. `mode=local` 或用户名命中本地保留账号（默认 `empsec`）→ 走本地 RBAC 认证；
2. 否则走主站 `login`，成功则惰性创建影子用户 `mainsite:<uid>`（普通角色），本地会话字段回填；
3. 主站不可达 → 主站账号登录失败并提示；本地 empsec 仍可登。

### 3.2 `GET /api/mcp-token/status`

响应：`{state, masked, created_at, expires_at, permanent, self_token_enabled}`。不返回明文。

### 3.3 `POST /api/mcp-token/apply`

调主站 `token_apply` → 绑定进当前 Session → 返回 `{state, masked, already_existed}`。

### 3.4 `POST /api/mcp-token/bind`

请求 `{token}` → 调主站 `token_validate` → 合法且 `uid_match` 则绑定 → 返回 `{state, masked}`。

### 3.5 `POST /api/mcp-token/unbind`

清当前 Session 的 token 绑定（用于测试/切换），返回 `{state:"none"}`。

### 3.6 服务端闸门 `MCPTokenGate`

- 挂载：protected 组 `AuthMiddleware` 之后、`RBACMiddleware` 之前
- 白名单放行：`/api/auth/*`、`/api/mcp-token/*`、`/api/config`、`/api/health`、`/static/*`
- 未绑定：`HTTP 428` + `{"code":"MCP_TOKEN_REQUIRED","state":"none","apply_url":"/mcp-token"}`
- `auth.mode=local` 时闸门不启用（本地部署不强制）

---

## 4. 自动注入机制

- `internal/mcp/run_context.go`（或等价 ctx 工具）新增 `WithMCPToken(ctx, token) context.Context`
- `AuthMiddleware` / `MCPTokenGate` 从 Session 取 token 注入 request context
- `headerRoundTripper.RoundTrip` 优先读 ctx 中的 token 覆盖 `Authorization`，否则回退静态配置
- 仅对 `memory-mcp` server 生效（按 server name 判定；通过 ctx flag `WithPerRequestAuth`）
- **ctx 透传已验证（2026-12-04）**：官方 `modelcontextprotocol/go-sdk@v1.3.1` 的 streamable transport 用 `http.NewRequestWithContext(ctx, ...)`；`ExternalMCPManager` 的执行 ctx 用 `context.WithoutCancel(ctx)` 派生（保留全部 value）。因此 HTTP 中间件注入的 token 可一路透传到 `headerRoundTripper.RoundTrip`。
- 注入方式：在 `mcp.WithMCPTokenOverride(ctx, token, targetHost)` 中同时带目标 host，`RoundTrip` 仅在 `req.URL.Host` 与 targetHost 一致时才覆盖 `Authorization`，防止把用户 token 打到其它外部 MCP。单测 `TestHeaderRoundTripper_ContextOverride` 覆盖 host 匹配/不匹配/空值。
- 禁止方案：`AddOrUpdateExternalMCP` + `saveConfig()`（全局串号 + 明文写回 config.yaml + 违反打包红线）

---

## 5. Token 状态机

| state | 判定 | 动作 |
|---|---|---|
| `active` | tokens 表有记录、未过期、uid 匹配 | 静默注入 |
| `none` | 无记录 | 弹窗引导「一键申请」 |
| `expired` | `expires_at` 非空且已过 | 重新申请/换绑 |
| `revoked` | 被 destroy 或管理员代销 | 重新申请/换绑 |
| `self_disabled` | `self_token_enabled='0'` | 只给代签引导 + 手填，不显示自助申请 |
| `invalid` / `uid_mismatch` | validate 失败 | 拒绝绑定，保留弹窗 |
| `unknown` | 主站不可达 / MCP 401 | 见 §6 |

判断时点：登录响应、`/api/auth/validate` 刷新、MCP 调用 401 反标记、前端收到 428。

---

## 6. 异常与边界

| 场景 | 处理 |
|---|---|
| 主站不可达/超时/5xx | 主站账号登录失败并明确提示；`hybrid` 下本地 empsec 可兜底；不绕过 gate |
| 密码错/账号禁用 | 统一文案不泄露账号枚举；沿用 `usleep(300000)` + `login_logs` |
| 签名错/重放 | 401 + 审计，不计入登录成功 |
| ticket 过期 | 静默 `ticket_refresh`；失败则要求重新登录 |
| MCP token 过期/被销毁 | MCP 401 或 validate 反标记 → 清绑定 → 重新弹窗 |
| 重复申请 | `token_apply` 幂等，`already_existed=true`，不轮换 |
| 自助签发关闭 | `self_disabled`，只给代签引导 + 手填 |
| 手填非法/他人 token | `invalid`/`uid_mismatch`，拒绝绑定 |
| 多端同账号登录 | 一号一 token，多会话共享（经验库按 uid 治理，可接受） |
| 会话过期/登出/进程重启 | sessions 内存清理，绑定随之消失，重新登录再绑定 |
| 明文泄露 | 打包前扫描源码/config/data/log/审计/前端 storage 无明文用户 token |

---

## 7. 配置契约（`config.example.yaml` 新增段）

```yaml
auth:
  mode: hybrid                  # hybrid | local | mainsite；缺省 hybrid
  role_mapping:                 # 主站 role → 本地角色 ID；默认所有主站用户（1/2）均为 admin
    "1": ["admin"]              # 如需区分权限，把 "1" 改为 operator 或删除该行
    "2": ["admin"]              # 如需不提权改为 {}（已有影子用户需另外处理，见下）

main_site:
  enabled: true                 # 默认开启；设 false 时完全退回本地认证（等同于 auth.mode=local）
  base_url: http://resource.emp233.top:16666
  client_id: empsec
  shared_secret: ${EMPSec_MAIN_SITE_SECRET}   # 必填；走环境变量，不写明文
  ticket_ttl_seconds: 3600
  timeout_seconds: 8
  memory_mcp_server: memory-mcp  # 需要会话级 token 覆盖的 external MCP server 名
```

> **新部署必做**：`shared_secret` 是占位符 `${EMPSec_MAIN_SITE_SECRET}`，必须通过环境变量提供。`install.sh` 会在部署目录生成带注释的 `empsec.env` 模板；填写与主站一致的密钥并重启后才能用主站账号登录：
>
> ```bash
> sed -i 's|^EMPSec_MAIN_SITE_SECRET=.*|EMPSec_MAIN_SITE_SECRET=<主站密钥>|' /opt/empsec/empsec.env
> chmod 600 /opt/empsec/empsec.env && systemctl restart empsec
> ```
>
> 密钥缺失时，联邦客户端会被静默禁用，主站账号登录返回 `MAIN_SITE_NOT_CONFIGURED / 主站联邦认证未就绪`，本地 `empsec` 账号仍可登录。`install.sh` 在安装结束时会检查该值并明确告警。

> **升级提示**：影子用户角色在**首次登录创建时**确定，修改 `role_mapping` 不会自动改变已有影子用户的角色。升级后如果主站管理员登录后仍只有普通权限（例如对话模式只剩一种、`/api/config` 返回 403），需在 RBAC 中把对应用户 `mainsite:<uid>` 的角色改为 `admin`；或删除该影子用户后用主站账号重新登录（注意：删除会丢失其资源绑定，优先改角色）。

主站侧 `memory_config.json` 新增 `empsec` 段：

```json
"empsec": {
  "shared_secret": "<与 EMPSec 一致>",
  "allowed_client_ids": ["empsec"],
  "ticket_ttl": 3600,
  "replay_window": 300
}
```

---

## 8. 分阶段验证点

- **P1**：`php -l`；curl 覆盖签名错/重放/禁用账号/重复申请（`tokens` 行数不变 + `already_existed=true`）/`self_token_enabled=0`/`uid_mismatch`；无签名 401；`login_logs` 有记录。
- **P2**：`TestHeaderRoundTripper_ContextOverride`（含 SDK ctx 透传验证）、100 并发会话不串号、`TestMCPTokenGate`（未绑定 428/绑定放行/白名单放行/登出清理）、影子用户只建一次、`go build`/`go vet` 全绿。
- **P3**：四条端到端路径（无 token→申请→放行；已有 token→静默注入；`self_disabled`→手填；token 被销毁→重绑）；弹窗不可关闭、刷新仍阻断。
- **P4**：CI 四 job 全绿；Kali active + HTTP 200 + gzip 仍生效；MCP 调用日志中 Authorization 归属该用户 uid（不落游客 token）；打包前明文扫描 + Kali 无残留。
