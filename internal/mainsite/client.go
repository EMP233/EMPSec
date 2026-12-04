// Package mainsite 实现与主站 empsec_api.php 的服务端联邦认证客户端。
// 只做 HTTP + HMAC 签名 + 错误码映射；会话/token 状态由 security.AuthManager 管理。
package mainsite

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"empsec/internal/config"
)

// Code 主站错误码（与 empsec_api.php 一致）。
type Code string

const (
	CodeAuthFailed       Code = "AUTH_FAILED"
	CodeAccountDisabled  Code = "ACCOUNT_DISABLED"
	CodeBadSignature     Code = "BAD_SIGNATURE"
	CodeReplay           Code = "REPLAY"
	CodeTicketExpired    Code = "TICKET_EXPIRED"
	CodeSelfSignDisabled Code = "SELF_SIGN_DISABLED"
	CodeTokenInvalid     Code = "TOKEN_INVALID"
	CodeUIDMismatch      Code = "UID_MISMATCH"
	CodeRateLimited      Code = "RATE_LIMITED"
	CodeBadRequest       Code = "BAD_REQUEST"
	CodeInternal         Code = "INTERNAL"
)

var (
	ErrUnavailable = errors.New("主站不可达")
	ErrConfigured  = errors.New("主站联邦未配置")
)

// APIError 携带主站结构化错误码。
type APIError struct {
	Code    Code
	Message string
	HTTP    int
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("主站返回 %s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("主站返回 %s", e.Code)
}

// LoginResult 是 login action 的业务数据。
type LoginResult struct {
	UID              int        `json:"uid"`
	Username         string     `json:"username"`
	Role             int        `json:"role"`
	Ticket           string     `json:"ticket"`
	TicketExpiresAt  int64      `json:"ticket_expires_at"`
	MCPState         TokenState `json:"mcp_state"`
	SelfTokenEnabled bool       `json:"self_token_enabled"`
}

// TokenState token 状态（含明文 token，仅服务端可见）。
type TokenState struct {
	State     string  `json:"state"`
	Token     string  `json:"token,omitempty"`
	Masked    *string `json:"masked,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
	ExpiresAt *string `json:"expires_at,omitempty"`
	Permanent bool    `json:"permanent,omitempty"`
}

// ApplyResult token_apply 的业务数据。
type ApplyResult struct {
	TokenState
	AlreadyExisted bool `json:"already_existed,omitempty"`
}

// RefreshResult ticket_refresh 的业务数据。
type RefreshResult struct {
	Ticket          string `json:"ticket"`
	TicketExpiresAt int64  `json:"ticket_expires_at"`
}

// Client 主站客户端。
type Client struct {
	cfg    config.MainSiteConfig
	base   string
	client *http.Client
}

// NewClient 构造主站客户端；未配置完整时返回错误。
func NewClient(cfg config.MainSiteConfig) (*Client, error) {
	if !cfg.Enabled {
		return nil, ErrConfigured
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" || strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.SharedSecret) == "" {
		return nil, ErrConfigured
	}
	if _, err := url.Parse(base); err != nil {
		return nil, fmt.Errorf("main_site.base_url 非法: %w", err)
	}
	timeout := cfg.TimeoutSeconds
	if timeout <= 0 {
		timeout = 8
	}
	return &Client{
		cfg:    cfg,
		base:   base,
		client: &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}, nil
}

// Configured 供外部判断是否启用主站联邦。
func Configured(cfg config.Config) bool {
	return cfg.MainSite.EnabledEffective() && strings.TrimSpace(cfg.MainSite.BaseURL) != ""
}

// Login 用主站账号密码登录，返回 ticket 与 token 状态。
func (c *Client) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	payload := map[string]interface{}{
		"username":  username,
		"password":  password,
		"client_id": c.cfg.ClientID,
	}
	var out LoginResult
	if err := c.call(ctx, "login", payload, &out); err != nil {
		return nil, err
	}
	if out.Ticket == "" {
		return nil, &APIError{Code: CodeInternal, Message: "主站未返回 ticket", HTTP: 500}
	}
	return &out, nil
}

// TokenStatus 查询 token 状态（含明文 token）。
func (c *Client) TokenStatus(ctx context.Context, ticket string) (*TokenState, error) {
	var out TokenState
	if err := c.call(ctx, "token_status", map[string]interface{}{"ticket": ticket}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TokenApply 幂等申请 token。
func (c *Client) TokenApply(ctx context.Context, ticket string) (*ApplyResult, error) {
	var out ApplyResult
	if err := c.call(ctx, "token_apply", map[string]interface{}{"ticket": ticket}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TokenValidate 校验手填 token 合法且归属该 ticket 的 uid。
func (c *Client) TokenValidate(ctx context.Context, ticket, token string) error {
	var out struct {
		UID      int    `json:"uid"`
		UIDMatch bool   `json:"uid_match"`
		State    string `json:"state"`
	}
	if err := c.call(ctx, "token_validate", map[string]interface{}{"ticket": ticket, "token": token}, &out); err != nil {
		return err
	}
	if !out.UIDMatch {
		return &APIError{Code: CodeUIDMismatch, Message: "token 归属校验失败", HTTP: 403}
	}
	return nil
}

// RefreshTicket 会话内续期。
func (c *Client) RefreshTicket(ctx context.Context, ticket string) (*RefreshResult, error) {
	var out RefreshResult
	if err := c.call(ctx, "ticket_refresh", map[string]interface{}{"ticket": ticket}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// call 统一签名、POST、解析信封与错误码映射。
func (c *Client) call(ctx context.Context, action string, payload map[string]interface{}, out interface{}) error {
	payload["action"] = action
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := newNonce()
	canonical := "POST|/empsec_api.php|" + action + "|" + ts + "|" + nonce + "|" + sha256Hex(raw)
	mac := hmacSHA256Hex(c.cfg.SharedSecret, canonical)

	endpoint := c.base + "/empsec_api.php"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-EMPSec-ClientID", c.cfg.ClientID)
	req.Header.Set("X-EMPSec-Timestamp", ts)
	req.Header.Set("X-EMPSec-Nonce", nonce)
	req.Header.Set("X-EMPSec-Signature", mac)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("读取主站响应失败: %w", err)
	}
	var envelope struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Code  string          `json:"code"`
		Error string          `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("主站响应不是合法 JSON: %w", err)
	}
	if !envelope.OK {
		code := Code(envelope.Code)
		if code == "" {
			code = CodeInternal
		}
		return &APIError{Code: code, Message: envelope.Error, HTTP: resp.StatusCode}
	}
	if out == nil || len(envelope.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return fmt.Errorf("解析主站 data 失败: %w", err)
	}
	return nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256Hex(secret, msg string) string {
	m := hmac.New(sha256.New, []byte(secret))
	_, _ = m.Write([]byte(msg))
	return hex.EncodeToString(m.Sum(nil))
}

func newNonce() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// 随机源异常时退化为时间戳，仍满足 nonce 格式（仅字母数字与连字符）
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return hex.EncodeToString(buf)
}
