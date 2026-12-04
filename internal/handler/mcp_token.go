package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"empsec/internal/audit"
	"empsec/internal/config"
	"empsec/internal/mainsite"
	"empsec/internal/security"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MCPTokenHandler 处理主站联邦的 token 绑定接口。
type MCPTokenHandler struct {
	manager *security.AuthManager
	client  *mainsite.Client
	cfg     config.Config
	logger  *zap.Logger
	audit   *audit.Service
}

func NewMCPTokenHandler(manager *security.AuthManager, client *mainsite.Client, cfg config.Config, logger *zap.Logger) *MCPTokenHandler {
	return &MCPTokenHandler{manager: manager, client: client, cfg: cfg, logger: logger}
}

func (h *MCPTokenHandler) SetAudit(s *audit.Service) { h.audit = s }

// requireSession 从 gin context 取得已认证会话与 token。
func (h *MCPTokenHandler) requireSession(c *gin.Context) (security.Session, string, bool) {
	token := c.GetString(security.ContextAuthTokenKey)
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "会话无效"})
		return security.Session{}, "", false
	}
	session, ok := h.manager.ValidateToken(token)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "会话已过期"})
		return security.Session{}, "", false
	}
	if session.AuthSource != "mainsite" || strings.TrimSpace(session.MainSiteTicket) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": "NOT_MAINSITE_SESSION", "error": "当前会话不是主站账号登录"})
		return security.Session{}, "", false
	}
	return session, token, true
}

// masked 生成展示用掩码，绝不返回明文给前端。
func masked(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 8 {
		return token[:2] + "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}

func (h *MCPTokenHandler) stateView(session security.Session) gin.H {
	return gin.H{
		"state":              session.MCPState,
		"masked":             session.MCPMasked,
		"bound":              session.MCPTokenBound(),
		"self_token_enabled": true, // 由 status 接口用主站实时值覆写；此处仅占位
	}
}

// Status 查询当前会话的 token 状态。不返回明文。
func (h *MCPTokenHandler) Status(c *gin.Context) {
	session, token, ok := h.requireSession(c)
	if !ok {
		return
	}
	// 尝试静默续期 ticket（失败不影响状态查询）
	result, err := h.client.TokenStatus(c.Request.Context(), session.MainSiteTicket)
	if err != nil {
		if isTicketExpired(err) {
			h.refreshTicket(c, session, token)
		} else {
			// 主站不可达：标记 unknown，但保留已绑定 token 供离线使用
			if session.MCPState != "active" {
				h.manager.InvalidateMCPToken(token, "unknown")
				session.MCPState = "unknown"
			}
		}
	} else {
		view := h.stateView(session)
		view["state"] = result.State
		view["masked"] = maskedFromState(result)
		view["created_at"] = result.CreatedAt
		view["expires_at"] = result.ExpiresAt
		view["permanent"] = result.Permanent
		// 主站有 token 但会话未绑定 → 自动注入（已申请自动获取）
		if result.State == "active" && result.Token != "" && !session.MCPTokenBound() {
			h.manager.BindMCPToken(token, result.Token, masked(result.Token), "active")
			view["bound"] = true
			view["state"] = "active"
		}
		c.JSON(http.StatusOK, view)
		return
	}
	updated, _ := h.manager.ValidateToken(token)
	c.JSON(http.StatusOK, h.stateView(updated))
}

func maskedFromState(s *mainsite.TokenState) string {
	if s.Masked != nil {
		return *s.Masked
	}
	return masked(s.Token)
}

// Apply 一键申请 token（幂等），绑定进当前会话。
func (h *MCPTokenHandler) Apply(c *gin.Context) {
	session, token, ok := h.requireSession(c)
	if !ok {
		return
	}
	result, err := h.client.TokenApply(c.Request.Context(), session.MainSiteTicket)
	if err != nil {
		h.writeMainSiteError(c, err)
		return
	}
	if result.State == "active" && result.Token != "" {
		h.manager.BindMCPToken(token, result.Token, masked(result.Token), "active")
	} else {
		h.manager.BindMCPToken(token, "", "", result.State)
	}
	if h.audit != nil {
		h.audit.Record(c, audit.Entry{Category: "auth", Action: "mcp_token_apply", Result: "success", Message: "申请经验库 Token"})
	}
	c.JSON(http.StatusOK, gin.H{
		"state":           "active",
		"masked":          masked(result.Token),
		"already_existed": result.AlreadyExisted,
	})
}

// Bind 手填 token：先向主站校验合法性与 uid 归属，再绑定。
type bindRequest struct {
	Token string `json:"token" binding:"required"`
}

func (h *MCPTokenHandler) Bind(c *gin.Context) {
	session, token, ok := h.requireSession(c)
	if !ok {
		return
	}
	var req bindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token 不能为空"})
		return
	}
	if err := h.client.TokenValidate(c.Request.Context(), session.MainSiteTicket, strings.TrimSpace(req.Token)); err != nil {
		h.writeMainSiteError(c, err)
		return
	}
	h.manager.BindMCPToken(token, strings.TrimSpace(req.Token), masked(req.Token), "active")
	if h.audit != nil {
		h.audit.Record(c, audit.Entry{Category: "auth", Action: "mcp_token_bind", Result: "success", Message: "绑定已有经验库 Token"})
	}
	c.JSON(http.StatusOK, gin.H{"state": "active", "masked": masked(req.Token)})
}

// Unbind 解绑当前会话 token（用于测试/切换账号场景）。
func (h *MCPTokenHandler) Unbind(c *gin.Context) {
	_, token, ok := h.requireSession(c)
	if !ok {
		return
	}
	h.manager.UnbindMCPToken(token)
	c.JSON(http.StatusOK, gin.H{"state": "none"})
}

// refreshTicket 会话内静默续期。
func (h *MCPTokenHandler) refreshTicket(c *gin.Context, session security.Session, token string) {
	result, err := h.client.RefreshTicket(c.Request.Context(), session.MainSiteTicket)
	if err != nil {
		return
	}
	exp := time.Unix(result.TicketExpiresAt, 0)
	h.manager.SetTicket(token, result.Ticket, exp)
}

func isTicketExpired(err error) bool {
	var apiErr *mainsite.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == mainsite.CodeTicketExpired
	}
	return false
}

// writeMainSiteError 把主站错误码映射为 HTTP 状态与结构化 code。
func (h *MCPTokenHandler) writeMainSiteError(c *gin.Context, err error) {
	var apiErr *mainsite.APIError
	if errors.As(err, &apiErr) {
		status := apiErr.HTTP
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		c.JSON(status, gin.H{"code": string(apiErr.Code), "error": apiErr.Message})
		return
	}
	if errors.Is(err, mainsite.ErrUnavailable) {
		c.JSON(http.StatusBadGateway, gin.H{"code": "MAIN_SITE_UNAVAILABLE", "error": "主站暂不可用"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "error": "处理失败"})
}
