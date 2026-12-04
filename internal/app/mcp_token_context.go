package app

import (
	"net/http"
	"strings"

	"empsec/internal/config"
	"empsec/internal/mcp"
	"empsec/internal/security"

	"github.com/gin-gonic/gin"
)

// mcpTokenContextMiddleware 在已认证的会话上，把用户绑定的 memory MCP token
// 注入 request context，供 headerRoundTripper 按目标 host 精确覆盖 Authorization。
// 会话未绑定时不注入，回退到配置里的静态 token。
func mcpTokenContextMiddleware(manager *security.AuthManager, cfg config.Config) gin.HandlerFunc {
	targetHost := cfg.MainSite.TargetHost()
	return func(c *gin.Context) {
		if targetHost == "" {
			c.Next()
			return
		}
		if session, ok := security.CurrentSession(c); ok && session.MCPTokenBound() {
			ctx := mcp.WithMCPTokenOverride(c.Request.Context(), session.MCPToken, targetHost)
			c.Request = c.Request.WithContext(ctx)
		}
		c.Next()
	}
}

// mcpTokenGate 未绑定 memory MCP token 时阻断业务请求（HTTP 428）。
// 白名单：认证、mcp-token 接口、配置读取、健康检查、静态资源、i18n。
func mcpTokenGate(manager *security.AuthManager, cfg config.Config) gin.HandlerFunc {
	// auth.mode=local 时不启用闸门；其余模式在 main_site.enabled 时启用。
	enabled := cfg.MainSite.EnabledEffective() && cfg.MainSite.EffectiveMode(cfg.Auth.Mode) != "local"
	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}
		path := strings.TrimSpace(c.FullPath())
		if path == "" {
			path = c.Request.URL.Path
		}
		if isMCPTokenGateExempt(path) {
			c.Next()
			return
		}
		session, ok := security.CurrentSession(c)
		if !ok {
			c.Next() // AuthMiddleware 已处理未认证
			return
		}
		// 本地 admin 会话不受闸门约束（应急兜底）
		if session.AuthSource != "mainsite" {
			c.Next()
			return
		}
		if !session.MCPTokenBound() {
			// 同步响应头：前端 apiFetch 无需消费 body 即可识别 428 并弹窗（body 仍需供调用方读取）
			c.Header("X-EMPSec-Code", "MCP_TOKEN_REQUIRED")
			c.Header("X-EMPSec-Token-State", session.MCPState)
			c.Header("X-EMPSec-Token-Masked", session.MCPMasked)
			c.AbortWithStatusJSON(http.StatusPreconditionRequired, gin.H{
				"code":      "MCP_TOKEN_REQUIRED",
				"state":     session.MCPState,
				"error":     "需要先绑定经验库 Token 才能使用本功能",
				"apply_url": "/mcp-token",
				"masked":    session.MCPMasked,
			})
			return
		}
		c.Next()
	}
}

func isMCPTokenGateExempt(path string) bool {
	prefixes := []string{
		"/api/auth/", "/api/mcp-token/", "/api/config", "/api/health", "/static/", "/api/i18n", "/i18n/",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) || path == strings.TrimSuffix(p, "/") {
			return true
		}
	}
	return false
}
