package handler

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"empsec/internal/config"
	"empsec/internal/mainsite"
)

func TestLoginErrorResponse(t *testing.T) {
	t.Run("generic credential error unchanged", func(t *testing.T) {
		status, code, msg := loginErrorResponse(errors.New("用户名或密码错误"), false)
		if status != http.StatusUnauthorized || code != "AUTH_FAILED" || msg != "用户名或密码错误" {
			t.Fatalf("got %d/%s/%q", status, code, msg)
		}
	})

	t.Run("main-site structured error preserved", func(t *testing.T) {
		apiErr := &mainsite.APIError{Code: mainsite.CodeAuthFailed, Message: "账号被禁用", HTTP: http.StatusForbidden}
		status, code, msg := loginErrorResponse(apiErr, false)
		if status != http.StatusForbidden || code != "AUTH_FAILED" || msg != "账号被禁用" {
			t.Fatalf("got %d/%s/%q", status, code, msg)
		}
	})

	t.Run("main-site unreachable takes priority", func(t *testing.T) {
		status, code, msg := loginErrorResponse(mainsite.ErrUnavailable, true)
		if status != http.StatusBadGateway || code != "MAIN_SITE_UNAVAILABLE" {
			t.Fatalf("got %d/%s/%q", status, code, msg)
		}
	})

	t.Run("federation pending is explicit, not credential error", func(t *testing.T) {
		status, code, msg := loginErrorResponse(errors.New("用户名或密码错误"), true)
		if status != http.StatusServiceUnavailable || code != "MAIN_SITE_NOT_CONFIGURED" {
			t.Fatalf("got %d/%s/%q", status, code, msg)
		}
		if !strings.Contains(msg, "共享密钥") {
			t.Fatalf("message does not explain root cause: %q", msg)
		}
	})
}

func TestFederationLoginPending(t *testing.T) {
	newHandler := func() *AuthHandler {
		return &AuthHandler{config: &config.Config{}}
	}

	t.Run("nil config", func(t *testing.T) {
		h := &AuthHandler{}
		if h.federationLoginPending("someone", "") {
			t.Fatal("expected false when config is nil")
		}
	})

	t.Run("client already constructed", func(t *testing.T) {
		h := newHandler()
		h.config.MainSite.Enabled = true
		h.mainClient = &mainsite.Client{}
		if h.federationLoginPending("someone", "") {
			t.Fatal("expected false when federation client is present")
		}
	})

	t.Run("federation disabled", func(t *testing.T) {
		h := newHandler()
		if h.federationLoginPending("someone", "") {
			t.Fatal("expected false when main_site.enabled is false")
		}
	})

	t.Run("auth mode local", func(t *testing.T) {
		h := newHandler()
		h.config.MainSite.Enabled = true
		h.config.Auth.Mode = "local"
		if h.federationLoginPending("someone", "") {
			t.Fatal("expected false when auth.mode=local")
		}
	})

	t.Run("explicit local login request", func(t *testing.T) {
		h := newHandler()
		h.config.MainSite.Enabled = true
		if h.federationLoginPending("someone", "local") {
			t.Fatal("expected false when mode=local requested")
		}
	})

	t.Run("built-in reserved account", func(t *testing.T) {
		h := newHandler()
		h.config.MainSite.Enabled = true
		if h.federationLoginPending("empsec", "") {
			t.Fatal("expected false for local reserved account")
		}
	})

	t.Run("main-site user with missing secret", func(t *testing.T) {
		h := newHandler()
		h.config.MainSite.Enabled = true
		h.config.Auth.Mode = "hybrid"
		if !h.federationLoginPending("admin", "") {
			t.Fatal("expected true for main-site user when federation client is absent")
		}
	})
}
