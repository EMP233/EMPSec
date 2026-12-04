package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"empsec/internal/config"
	"empsec/internal/security"

	"github.com/gin-gonic/gin"
)

func newGateRouter(cfg config.Config, session security.Session, withSession bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// 模拟 AuthMiddleware 已设置 session
	r.Use(func(c *gin.Context) {
		if withSession {
			c.Set(security.ContextSessionKey, session)
			c.Set(security.ContextAuthTokenKey, session.Token)
		}
		c.Next()
	})
	r.GET("/api/chat", mcpTokenGate(nil, cfg), func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	r.GET("/api/mcp-token/status", mcpTokenGate(nil, cfg), func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	return r
}

func TestMCPTokenGate(t *testing.T) {
	cfg := config.Config{}
	cfg.MainSite.Enabled = true
	cfg.Auth.Mode = "hybrid"

	mainUnbound := security.Session{Token: "t1", AuthSource: "mainsite", MCPState: "none"}
	mainBound := security.Session{Token: "t2", AuthSource: "mainsite", MCPState: "active", MCPToken: "user-token"}
	localAdmin := security.Session{Token: "t3", AuthSource: "local", Username: "admin"}

	tests := []struct {
		name       string
		session    security.Session
		with       bool
		path       string
		wantStatus int
	}{
		{"mainsite unbound blocked", mainUnbound, true, "/api/chat", 428},
		{"mainsite bound allowed", mainBound, true, "/api/chat", 200},
		{"local admin bypass", localAdmin, true, "/api/chat", 200},
		{"mcp-token status exempt", mainUnbound, true, "/api/mcp-token/status", 200},
		{"no session passes to auth", security.Session{}, false, "/api/chat", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newGateRouter(cfg, tt.session, tt.with)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, tt.path, nil)
			router.ServeHTTP(w, req)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tt.wantStatus, w.Body.String())
			}
			if tt.wantStatus == 428 && !stringsContains(w.Body.String(), "MCP_TOKEN_REQUIRED") {
				t.Fatalf("428 body missing code: %s", w.Body.String())
			}
		})
	}
}

func TestMCPTokenGateDisabledWhenLocalMode(t *testing.T) {
	cfg := config.Config{}
	cfg.MainSite.Enabled = true
	cfg.Auth.Mode = "local" // local 模式不启用闸门
	router := newGateRouter(cfg, security.Session{AuthSource: "mainsite", MCPState: "none"}, true)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/chat", nil)
	router.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("local mode should not gate, got %d", w.Code)
	}
}

func stringsContains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
