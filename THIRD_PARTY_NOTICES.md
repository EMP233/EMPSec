# 第三方依赖声明

本文件汇总 EMPSec 发行版所含第三方组件的归属信息。**依赖的权威清单是 `go.mod` 与 `go.sum`**（含版本与完整依赖树）；各组件的许可证原文与版权声明以其源码仓库中的 `LICENSE` / `NOTICE` 文件为准。分发本发行版时应一并保留 `LICENSE`、`NOTICE`、`MODIFICATIONS.md` 与本文件。

## 1. Go 直接依赖（`go.mod` 第一个 `require` 段，共 38 项）

Agent / LLM 编排：

- `github.com/cloudwego/eino v0.9.14`
- `github.com/cloudwego/eino-ext/adk/backend/local v0.2.6`
- `github.com/cloudwego/eino-ext/components/document/loader/file v0.0.0-20260427010451-749e3706378b`
- `github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown v0.0.0-20260427010451-749e3706378b`
- `github.com/cloudwego/eino-ext/components/document/transformer/splitter/recursive v0.0.0-20260427010451-749e3706378b`
- `github.com/cloudwego/eino-ext/components/embedding/openai v0.0.0-20260427010451-749e3706378b`
- `github.com/cloudwego/eino-ext/components/model/agenticclaude v0.1.3`
- `github.com/cloudwego/eino-ext/components/model/agenticopenai v0.2.1`
- `github.com/cloudwego/eino-ext/components/model/openai v0.1.13`
- `github.com/eino-contrib/jsonschema v1.0.3`
- `github.com/modelcontextprotocol/go-sdk v1.3.1`
- `github.com/pkoukk/tiktoken-go v0.1.8`

Web / 网络 / 存储：

- `github.com/gin-gonic/gin v1.9.1`
- `github.com/gorilla/websocket v1.5.3`
- `github.com/mattn/go-sqlite3 v1.14.18`（需要 CGO，故编译使用 MinGW-w64 GCC）
- `github.com/bytedance/sonic v1.15.0`
- `gopkg.in/yaml.v3 v3.0.1`

可观测性与日志：

- `go.opentelemetry.io/otel v1.39.0`、`otel/trace v1.39.0`、`otel/sdk v1.39.0`
- `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.34.0`
- `go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.34.0`
- `go.uber.org/zap v1.26.0`

机器人 / IM 集成：

- `github.com/bwmarrin/discordgo v0.29.0`
- `github.com/larksuite/oapi-sdk-go/v3 v3.4.22`
- `github.com/open-dingtalk/dingtalk-stream-sdk-go v0.9.1`
- `github.com/slack-go/slack v0.27.0`
- `github.com/tencent-connect/botgo v0.2.1`

工具库与 Go 扩展：

- `github.com/creack/pty v1.1.24`、`github.com/disintegration/imaging v1.6.2`
- `github.com/google/uuid v1.6.0`、`github.com/robfig/cron/v3 v3.0.1`
- `github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e`
- `golang.org/x/crypto v0.50.0`、`golang.org/x/net v0.53.0`、`golang.org/x/term v0.42.0`、`golang.org/x/text v0.37.0`、`golang.org/x/time v0.14.0`

> `go.mod` 第二个 `require` 段为 `// indirect` 传递依赖，`go.sum` 记录完整依赖树与校验和，两者均随本发行版保留。

## 2. 前端 vendor 组件（许可证可直接从文件头注释读到）

| 文件 | 组件 | 版本 / 版权 | 许可证 |
|---|---|---|---|
| `web/static/vendor/marked.min.js` | marked | v11.1.1，Copyright (c) 2011-2023 Christopher Jeffrey | MIT |
| `web/static/vendor/purify.min.js` | DOMPurify | 3.0.8，(c) Cure53 and other contributors | Apache-2.0 或 MPL-2.0（文件头注明） |
| `web/static/vendor/xterm.css` | xterm.js / term.js | Copyright (c) 2014 The xterm.js authors；2012-2013 Christopher Jeffrey | MIT |

## 3. 构建工具链（不随二进制分发）

- WinLibs GCC 14.2.0 UCRT/POSIX x86_64（MinGW-w64），仅用于 `CGO_ENABLED=1` 编译 `github.com/mattn/go-sqlite3`。
- 编译产物 `empsec.exe` 为自包含二进制，运行时仅依赖 `KERNEL32.dll` 与 Windows UCRT 系统 DLL；**不需要**随包分发 Go 工具链、MinGW 运行库或 Go module 缓存。`toolchain/` 目录可在分发前整体移除。

## 4. 常见许可证归类（非逐项核验）

Go 生态依赖以 Apache-2.0、MIT、BSD-2/3-Clause 为主：

- Apache-2.0：CloudWeGo Eino 系列、`go.opentelemetry.io/*`、`github.com/bytedance/sonic`（常见公开标注）
- MIT：`github.com/gin-gonic/gin`、`github.com/mattn/go-sqlite3`、`go.uber.org/zap`、`gopkg.in/yaml.v3` 等（常见公开标注）
- BSD：`github.com/gorilla/websocket`、`github.com/google/uuid`、`golang.org/x/*` 等（常见公开标注）

> 以上归类为常见公开标注，**不构成逐项核验结果**。正式对外分发或商用前，请以各上游仓库的 LICENSE 文件逐项复核，必要时补全逐依赖的版权声明。本文件为工程记录，不构成正式法律意见。
