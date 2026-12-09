package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"empsec/internal/audit"
	"empsec/internal/config"
	"empsec/internal/database"
	"empsec/internal/mainsite"
	"empsec/internal/security"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthHandler handles authentication-related endpoints.
type AuthHandler struct {
	manager    *security.AuthManager
	config     *config.Config
	configPath string
	logger     *zap.Logger
	audit      *audit.Service
	mainClient *mainsite.Client // 主站联邦客户端；nil 表示未启用
}

// SetMainSiteClient 注入主站联邦客户端（由 app 层在配置启用时构造）。
func (h *AuthHandler) SetMainSiteClient(c *mainsite.Client) { h.mainClient = c }

// SetAudit wires platform audit logging.
func (h *AuthHandler) SetAudit(s *audit.Service) {
	h.audit = s
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(manager *security.AuthManager, cfg *config.Config, configPath string, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		manager:    manager,
		config:     cfg,
		configPath: configPath,
		logger:     logger,
	}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password" binding:"required"`
	Mode     string `json:"mode,omitempty"` // local=强制本地登录
}

type changePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

// Login verifies password and returns a session token.
// 主站联邦启用时：非本地保留账号走主站认证；本地 admin 与 mode=local 仍走本地 RBAC。
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码不能为空"})
		return
	}

	username := strings.TrimSpace(req.Username)
	useMainSite := h.mainClient != nil &&
		!strings.EqualFold(req.Mode, "local") &&
		!isLocalReservedAccount(username) &&
		h.config.MainSite.EffectiveMode(h.config.Auth.Mode) != "local"

	var token string
	var expiresAt time.Time
	var err error
	var mainResult *mainsite.LoginResult

	if useMainSite {
		token, expiresAt, mainResult, err = h.loginViaMainSite(c.Request.Context(), username, req.Password)
	} else {
		token, expiresAt, err = h.manager.Authenticate(username, req.Password)
	}
	if err != nil {
		if h.audit != nil {
			h.audit.Record(c, audit.Entry{
				Level:    "warn",
				Category: "auth",
				Action:   "login",
				Result:   "failure",
				Message:  "登录失败：" + err.Error(),
				Actor:    username,
			})
		}
		status, code, msg := loginErrorResponse(err, h.federationLoginPending(username, req.Mode))
		c.JSON(status, gin.H{"code": code, "error": msg})
		return
	}
	session, _ := h.manager.ValidateToken(token)

	if h.audit != nil {
		h.audit.Record(c, audit.Entry{
			Category:    "auth",
			Action:      "login",
			Result:      "success",
			SessionHint: audit.HintFromToken(token),
			Message:     "登录成功",
			Actor:       session.Username,
			Detail: map[string]interface{}{
				"expires_at":  expiresAt.UTC().Format(time.RFC3339),
				"auth_source": session.AuthSource,
			},
		})
	}

	resp := gin.H{
		"token":               token,
		"expires_at":          expiresAt.UTC().Format(time.RFC3339),
		"session_duration_hr": h.manager.SessionDurationHours(),
		"user": gin.H{
			"id":           session.UserID,
			"username":     session.Username,
			"display_name": session.DisplayName,
		},
		"roles":             session.Roles,
		"permissions":       permissionKeys(session.Permissions),
		"permission_scopes": session.PermissionScopes,
		"scope":             session.Scope,
		"auth_source":       session.AuthSource,
	}
	if mainResult != nil {
		state := mainResult.MCPState.State
		if state == "" {
			state = "none"
		}
		// 不返回明文：用前 4+后 4 掩码展示
		resp["mcp_state"] = gin.H{"state": state, "masked": maskToken(mainResult.MCPState.Token)}
	} else {
		resp["mcp_state"] = gin.H{"state": "none"}
	}
	c.JSON(http.StatusOK, resp)
}

// isLocalReservedAccount 本地保留账号始终走本地认证（应急兜底）。
// isLocalReservedAccount 标记强制走本地认证的账号名。
// 内置管理员账号已改名为 empsec；admin 不再保留，便于主站 admin 账号走联邦登录。
func isLocalReservedAccount(username string) bool {
	u := strings.ToLower(strings.TrimSpace(username))
	return u == "" || u == "empsec"
}

// federationLoginPending 表示"联邦已配置但客户端未就绪"——典型场景是共享密钥
// （EMPSec_MAIN_SITE_SECRET）缺失导致 app 层构造 NewClient 失败、mainClient 为 nil。
// 此时非保留账号会退回本地认证并失败；需把真实原因告诉用户，避免误报"密码错误"。
func (h *AuthHandler) federationLoginPending(username, mode string) bool {
	return h.mainClient == nil && h.config != nil &&
		h.config.MainSite.EnabledEffective() &&
		h.config.MainSite.EffectiveMode(h.config.Auth.Mode) != "local" &&
		!strings.EqualFold(strings.TrimSpace(mode), "local") &&
		!isLocalReservedAccount(username)
}

// loginErrorResponse 把登录失败映射为 HTTP 状态码、错误码与用户提示。
// 优先级：主站结构化错误 > 主站不可达 > 联邦未就绪 > 通用凭证错误。
func loginErrorResponse(err error, federationPending bool) (int, string, string) {
	status, code, msg := http.StatusUnauthorized, "AUTH_FAILED", "用户名或密码错误"
	var apiErr *mainsite.APIError
	switch {
	case errors.As(err, &apiErr):
		status, code, msg = apiErr.HTTP, string(apiErr.Code), apiErr.Message
	case errors.Is(err, mainsite.ErrUnavailable):
		status, code, msg = http.StatusBadGateway, "MAIN_SITE_UNAVAILABLE", "主站暂不可用，请稍后重试或使用本地管理员账号"
	case federationPending:
		status, code, msg = http.StatusServiceUnavailable, "MAIN_SITE_NOT_CONFIGURED",
			"主站联邦认证未就绪（共享密钥未配置或配置不完整），请联系管理员；也可使用本地管理员账号登录"
	}
	return status, code, msg
}

// loginViaMainSite 主站认证 + 影子用户 + 会话创建。
func (h *AuthHandler) loginViaMainSite(ctx context.Context, username, password string) (string, time.Time, *mainsite.LoginResult, error) {
	result, err := h.mainClient.Login(ctx, username, password)
	if err != nil {
		return "", time.Time{}, nil, err
	}
	// 角色映射：主站 role → 本地角色 ID；默认 operator（可执行工作流，不能管账号）
	roleIDs := []string{database.RBACSystemRoleOperator}
	if mapped, ok := h.config.Auth.RoleMapping[strconv.Itoa(result.Role)]; ok && len(mapped) > 0 {
		roleIDs = mapped
	}
	shadow, err := h.manager.EnsureShadowUser(result.UID, result.Username, roleIDs)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("创建主站影子用户失败", zap.Error(err))
		}
		return "", time.Time{}, nil, err
	}
	access, err := h.manager.ResolveAccessByUserID(shadow.ID)
	if err != nil {
		return "", time.Time{}, nil, err
	}
	roleIDList := make([]string, 0, len(access.Roles))
	for _, role := range access.Roles {
		roleIDList = append(roleIDList, role.ID)
	}
	masked := ""
	if result.MCPState.Token != "" {
		masked = maskToken(result.MCPState.Token)
	}
	token, expiresAt, err := h.manager.CreateMainSiteSession(security.MainSiteSessionParams{
		UserID:           shadow.ID,
		Username:         shadow.Username,
		DisplayName:      shadow.DisplayName,
		Roles:            roleIDList,
		Permissions:      access.Permissions,
		PermissionScopes: access.PermissionScopes,
		Scope:            access.Scope,
		MainSiteUID:      result.UID,
		Ticket:           result.Ticket,
		TicketTTLSeconds: int(result.TicketExpiresAt - time.Now().Unix()),
		MCPState:         result.MCPState.State,
		MCPMasked:        masked,
	})
	if err != nil {
		return "", time.Time{}, nil, err
	}
	// 已申请 token → 自动注入会话（内存），前端仍只见掩码
	if result.MCPState.State == "active" && result.MCPState.Token != "" {
		h.manager.BindMCPToken(token, result.MCPState.Token, masked, "active")
	}
	return token, expiresAt, result, nil
}

func maskToken(token string) string {
	token = strings.TrimSpace(token)
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}

// Logout revokes the current session token.
func (h *AuthHandler) Logout(c *gin.Context) {
	token := c.GetString(security.ContextAuthTokenKey)
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
			token = strings.TrimSpace(authHeader[7:])
		} else {
			token = strings.TrimSpace(authHeader)
		}
	}

	h.manager.RevokeToken(token)
	if h.audit != nil {
		h.audit.Record(c, audit.Entry{
			Category: "auth",
			Action:   "logout",
			Result:   "success",
			Message:  "退出登录",
		})
	}
	c.JSON(http.StatusOK, gin.H{"message": "已退出登录"})
}

// ChangePassword updates the login password.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}

	oldPassword := strings.TrimSpace(req.OldPassword)
	newPassword := strings.TrimSpace(req.NewPassword)

	if oldPassword == "" || newPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前密码和新密码均不能为空"})
		return
	}

	if len(newPassword) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码长度至少需要 8 位"})
		return
	}

	if oldPassword == newPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码不能与旧密码相同"})
		return
	}

	session, _ := security.CurrentSession(c)
	if session.Username == "" {
		session.Username = "empsec"
	}
	if !h.manager.CheckUserPassword(session.Username, oldPassword) {
		if h.audit != nil {
			h.audit.Record(c, audit.Entry{
				Level:    "warn",
				Category: "auth",
				Action:   "change_password",
				Result:   "failure",
				Message:  "修改密码失败：当前密码不正确",
			})
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前密码不正确"})
		return
	}

	if session.UserID == "" {
		session.UserID = "empsec"
	}
	if err := h.manager.UpdateUserPassword(session.UserID, newPassword); err != nil {
		if h.logger != nil {
			h.logger.Error("更新用户密码失败", zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户密码失败"})
		return
	}

	if h.logger != nil {
		h.logger.Info("登录密码已更新，所有会话已失效")
	}

	if h.audit != nil {
		h.audit.Record(c, audit.Entry{
			Category: "auth",
			Action:   "change_password",
			Result:   "success",
			Message:  "登录密码已修改",
		})
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码已更新，请使用新密码重新登录"})
}

// Validate returns the current session status.
func (h *AuthHandler) Validate(c *gin.Context) {
	token := c.GetString(security.ContextAuthTokenKey)
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "会话无效"})
		return
	}

	session, ok := h.manager.ValidateToken(token)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "会话已过期"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      session.Token,
		"expires_at": session.ExpiresAt.UTC().Format(time.RFC3339),
		"user": gin.H{
			"id":           session.UserID,
			"username":     session.Username,
			"display_name": session.DisplayName,
		},
		"roles":             session.Roles,
		"permissions":       permissionKeys(session.Permissions),
		"permission_scopes": session.PermissionScopes,
		"scope":             session.Scope,
		"auth_source":       session.AuthSource,
		"mcp_state":         gin.H{"state": session.MCPState, "masked": session.MCPMasked, "bound": session.MCPTokenBound()},
	})
}

func permissionKeys(perms map[string]bool) []string {
	keys := make([]string, 0, len(perms))
	for key, ok := range perms {
		if ok {
			keys = append(keys, key)
		}
	}
	return keys
}
