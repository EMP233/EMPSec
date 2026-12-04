package security

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"empsec/internal/database"

	"github.com/google/uuid"
)

// Predefined errors for authentication operations.
var (
	ErrInvalidPassword = errors.New("invalid password")
)

// Session represents an authenticated user session.
type Session struct {
	Token            string
	ExpiresAt        time.Time
	UserID           string
	Username         string
	DisplayName      string
	Roles            []string
	Permissions      map[string]bool
	PermissionScopes map[string]string
	Scope            string

	// 主站联邦字段（仅内存，不落盘）。AuthSource 为 "local" 或 "mainsite"。
	AuthSource      string
	MainSiteUID     int
	MainSiteTicket  string
	TicketExpiresAt time.Time
	MCPToken        string // 用户 memory MCP token 明文，仅内存，禁止日志/审计/落盘
	MCPState        string // active/none/expired/revoked/self_disabled/unknown
	MCPMasked       string
	MCPBoundAt      time.Time
}

// MCPTokenBound 表示该会话是否已绑定可用的 MCP token。
func (s Session) MCPTokenBound() bool {
	return strings.TrimSpace(s.MCPToken) != "" && s.MCPState == "active"
}

// AuthManager manages password-based authentication and session lifecycle.
type AuthManager struct {
	sessionDuration time.Duration
	db              *database.DB

	// bootstrapPassword, when set, replaces the random initial admin password.
	bootstrapPassword string

	mu       sync.RWMutex
	sessions map[string]Session
}

// NewAuthManager creates a new AuthManager instance.
func NewAuthManager(sessionDurationHours int) *AuthManager {
	if sessionDurationHours <= 0 {
		sessionDurationHours = 12
	}

	return &AuthManager{
		sessionDuration: time.Duration(sessionDurationHours) * time.Hour,
		sessions:        make(map[string]Session),
	}
}

// SetBootstrapPassword pins the password used when the built-in admin account is
// first initialised. An empty value keeps the random one-time password behaviour.
// It has no effect once the admin already has a password.
func (a *AuthManager) SetBootstrapPassword(password string) {
	a.mu.Lock()
	a.bootstrapPassword = strings.TrimSpace(password)
	a.mu.Unlock()
}

// AttachRBACStore enables multi-user RBAC authentication. When no users exist yet,
// it bootstraps the built-in admin account and returns the generated initial password.
func (a *AuthManager) AttachRBACStore(db *database.DB) (generatedAdminPassword string, err error) {
	if db == nil {
		return "", errors.New("database is required for authentication")
	}

	needsAdminPassword, err := db.RBACNeedsAdminPassword()
	if err != nil {
		return "", err
	}

	adminPasswordHash := ""
	if needsAdminPassword {
		a.mu.RLock()
		bootstrapPassword := a.bootstrapPassword
		a.mu.RUnlock()
		if bootstrapPassword != "" {
			generatedAdminPassword = bootstrapPassword
		} else {
			generatedAdminPassword, err = GenerateStrongPassword(24)
			if err != nil {
				return "", err
			}
		}
		adminPasswordHash, err = HashPassword(generatedAdminPassword)
		if err != nil {
			return "", err
		}
	}

	if err := db.BootstrapRBAC(adminPasswordHash, PermissionCatalog); err != nil {
		return "", err
	}

	a.mu.Lock()
	a.db = db
	a.mu.Unlock()
	return generatedAdminPassword, nil
}

// Authenticate validates the password and creates a new session.
func (a *AuthManager) Authenticate(username, password string) (string, time.Time, error) {
	session, err := a.authenticateSession(username, password)
	if err != nil {
		return "", time.Time{}, err
	}
	a.mu.Lock()
	a.sessions[session.Token] = session
	a.mu.Unlock()
	return session.Token, session.ExpiresAt, nil
}

func (a *AuthManager) authenticateSession(username, password string) (Session, error) {
	token := uuid.NewString()
	expiresAt := time.Now().Add(a.sessionDuration)

	a.mu.RLock()
	db := a.db
	a.mu.RUnlock()
	if db == nil {
		return Session{}, errors.New("authentication store is not configured")
	}

	username = strings.TrimSpace(strings.ToLower(username))
	if username == "" {
		username = "empsec"
	}
	user, err := db.GetRBACUserByUsername(username)
	if err != nil {
		if err == sql.ErrNoRows {
			return Session{}, ErrInvalidPassword
		}
		return Session{}, err
	}
	if !user.Enabled || !VerifyPasswordHash(password, user.PasswordHash) {
		return Session{}, ErrInvalidPassword
	}
	access, err := db.ResolveRBACAccess(user.ID)
	if err != nil {
		return Session{}, err
	}
	roleIDs := make([]string, 0, len(access.Roles))
	for _, role := range access.Roles {
		roleIDs = append(roleIDs, role.ID)
	}
	return Session{
		Token:            token,
		ExpiresAt:        expiresAt,
		UserID:           user.ID,
		Username:         user.Username,
		DisplayName:      user.DisplayName,
		Roles:            roleIDs,
		Permissions:      access.Permissions,
		PermissionScopes: access.PermissionScopes,
		Scope:            access.Scope,
	}, nil
}

func (s Session) ScopeFor(permission string) string {
	if scope := strings.TrimSpace(s.PermissionScopes[strings.TrimSpace(permission)]); scope != "" {
		return scope
	}
	return strings.TrimSpace(s.Scope)
}

// ValidateToken checks whether the provided token is still valid.
func (a *AuthManager) ValidateToken(token string) (Session, bool) {
	if strings.TrimSpace(token) == "" {
		return Session{}, false
	}

	a.mu.RLock()
	session, ok := a.sessions[token]
	a.mu.RUnlock()
	if !ok {
		return Session{}, false
	}

	if time.Now().After(session.ExpiresAt) {
		a.mu.Lock()
		delete(a.sessions, token)
		a.mu.Unlock()
		return Session{}, false
	}

	return session, true
}

// CheckPassword verifies whether the provided password matches the current password.
func (a *AuthManager) CheckPassword(password string) bool {
	return a.CheckUserPassword("empsec", password)
}

// CheckUserPassword verifies whether the provided password matches a user.
func (a *AuthManager) CheckUserPassword(username, password string) bool {
	a.mu.RLock()
	db := a.db
	a.mu.RUnlock()
	if db == nil {
		return false
	}
	user, err := db.GetRBACUserByUsername(username)
	if err != nil {
		return false
	}
	return VerifyPasswordHash(password, user.PasswordHash)
}

func (a *AuthManager) UpdateUserPassword(userID, password string) error {
	password = strings.TrimSpace(password)
	if password == "" {
		return errors.New("auth password must be configured")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	a.mu.RLock()
	db := a.db
	a.mu.RUnlock()
	if db == nil {
		return errors.New("authentication store is not configured")
	}
	if err := db.UpdateRBACUserPassword(userID, hash); err != nil {
		return err
	}
	a.mu.Lock()
	for token, session := range a.sessions {
		if session.UserID == userID {
			delete(a.sessions, token)
		}
	}
	a.mu.Unlock()
	return nil
}

// RevokeToken invalidates the specified token.
func (a *AuthManager) RevokeToken(token string) {
	if strings.TrimSpace(token) == "" {
		return
	}

	a.mu.Lock()
	delete(a.sessions, token)
	a.mu.Unlock()
}

func (a *AuthManager) RevokeUserSessions(userID string) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return
	}
	a.mu.Lock()
	for token, session := range a.sessions {
		if session.UserID == userID {
			delete(a.sessions, token)
		}
	}
	a.mu.Unlock()
}

func (a *AuthManager) RevokeAllSessions() {
	a.mu.Lock()
	a.sessions = make(map[string]Session)
	a.mu.Unlock()
}

// SessionDurationHours returns the configured session duration in hours.
func (a *AuthManager) SessionDurationHours() int {
	return int(a.sessionDuration / time.Hour)
}

// MainSiteSessionParams 创建主站联邦会话所需的参数。
// 权限与角色由调用方（handler）根据本地影子用户解析后传入，AuthManager 只负责会话存储。
type MainSiteSessionParams struct {
	UserID           string
	Username         string
	DisplayName      string
	Roles            []string
	Permissions      map[string]bool
	PermissionScopes map[string]string
	Scope            string
	MainSiteUID      int
	Ticket           string
	TicketTTLSeconds int
	MCPState         string
	MCPMasked        string
}

// CreateMainSiteSession 为主站用户创建会话（token 随机，与本地会话同构）。
func (a *AuthManager) CreateMainSiteSession(p MainSiteSessionParams) (string, time.Time, error) {
	token := uuid.NewString()
	expiresAt := time.Now().Add(a.sessionDuration)
	ttl := p.TicketTTLSeconds
	if ttl <= 0 {
		ttl = 3600
	}
	session := Session{
		Token:            token,
		ExpiresAt:        expiresAt,
		UserID:           p.UserID,
		Username:         p.Username,
		DisplayName:      p.DisplayName,
		Roles:            p.Roles,
		Permissions:      p.Permissions,
		PermissionScopes: p.PermissionScopes,
		Scope:            p.Scope,
		AuthSource:       "mainsite",
		MainSiteUID:      p.MainSiteUID,
		MainSiteTicket:   p.Ticket,
		TicketExpiresAt:  time.Now().Add(time.Duration(ttl) * time.Second),
		MCPState:         p.MCPState,
		MCPMasked:        p.MCPMasked,
	}
	if session.MCPState == "" {
		session.MCPState = "none"
	}
	a.mu.Lock()
	a.sessions[token] = session
	a.mu.Unlock()
	return token, expiresAt, nil
}

// BindMCPToken 把用户的 memory MCP token 绑定到会话（仅内存）。
func (a *AuthManager) BindMCPToken(sessionToken, token, masked, state string) bool {
	if strings.TrimSpace(sessionToken) == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	session, ok := a.sessions[sessionToken]
	if !ok {
		return false
	}
	if strings.TrimSpace(state) == "" {
		state = "active"
	}
	session.MCPToken = token
	session.MCPMasked = masked
	session.MCPState = state
	if state == "active" {
		session.MCPBoundAt = time.Now()
	}
	a.sessions[sessionToken] = session
	return true
}

// SetTicket 更新会话里的主站 ticket（refresh 后）。
func (a *AuthManager) SetTicket(sessionToken, ticket string, expiresAt time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	session, ok := a.sessions[sessionToken]
	if !ok {
		return false
	}
	session.MainSiteTicket = ticket
	session.TicketExpiresAt = expiresAt
	a.sessions[sessionToken] = session
	return true
}

// UnbindMCPToken 清除会话的 token 绑定。
func (a *AuthManager) UnbindMCPToken(sessionToken string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	session, ok := a.sessions[sessionToken]
	if !ok {
		return false
	}
	session.MCPToken = ""
	session.MCPMasked = ""
	session.MCPState = "none"
	session.MCPBoundAt = time.Time{}
	a.sessions[sessionToken] = session
	return true
}

// EnsureShadowUser 为主站用户惰性创建/更新本地影子用户，返回本地权限解析结果。
// 影子用户名固定为 "mainsite:<uid>"，密码为不可登录的随机 hash；角色由 roleIDs 决定。
func (a *AuthManager) EnsureShadowUser(mainUID int, displayName string, roleIDs []string) (*database.RBACUser, error) {
	a.mu.RLock()
	db := a.db
	a.mu.RUnlock()
	if db == nil {
		return nil, errors.New("authentication store is not configured")
	}
	username := "mainsite:" + strconv.Itoa(mainUID)
	user, err := db.GetRBACUserByUsername(username)
	if err == nil {
		// 已存在：直接复用（角色在首次创建时确定；role_mapping 变更需管理员重建影子用户）
		return user, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	// 随机密码：影子用户只能通过主站联邦登录，本地密码不可知
	randPass, err := GenerateStrongPassword(32)
	if err != nil {
		return nil, err
	}
	hash, err := HashPassword(randPass)
	if err != nil {
		return nil, err
	}
	return db.CreateRBACUser(username, displayName, hash, true, roleIDs)
}

// ResolveAccessByUserID 解析用户的本地角色/权限/scope。
func (a *AuthManager) ResolveAccessByUserID(userID string) (*database.RBACAccess, error) {
	a.mu.RLock()
	db := a.db
	a.mu.RUnlock()
	if db == nil {
		return nil, errors.New("authentication store is not configured")
	}
	return db.ResolveRBACAccess(userID)
}

// InvalidateMCPToken 将会话 token 状态标记为失效（过期/撤销），清明文。
func (a *AuthManager) InvalidateMCPToken(sessionToken, state string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	session, ok := a.sessions[sessionToken]
	if !ok {
		return false
	}
	session.MCPToken = ""
	session.MCPState = state
	if state == "" {
		session.MCPState = "revoked"
	}
	session.MCPBoundAt = time.Time{}
	a.sessions[sessionToken] = session
	return true
}

func allPermissions() map[string]bool {
	out := make(map[string]bool, len(PermissionCatalog))
	for key := range PermissionCatalog {
		out[key] = true
	}
	return out
}
