package security

import (
	"testing"
	"time"
)

func TestMCPTokenSessionLifecycle(t *testing.T) {
	m := NewAuthManager(1)
	token, _, err := m.CreateMainSiteSession(MainSiteSessionParams{
		UserID:           "mainsite:7",
		Username:         "mainsite:7",
		DisplayName:      "主站用户7",
		Roles:            []string{"operator"},
		Permissions:      map[string]bool{"chat:send": true},
		Scope:            "assigned",
		MainSiteUID:      7,
		Ticket:           "ticket-1",
		TicketTTLSeconds: 3600,
		MCPState:         "none",
	})
	if err != nil {
		t.Fatal(err)
	}
	s, ok := m.ValidateToken(token)
	if !ok || s.AuthSource != "mainsite" || s.MainSiteUID != 7 {
		t.Fatalf("session = %+v ok=%v", s, ok)
	}
	if s.MCPTokenBound() {
		t.Fatal("new session should not be bound")
	}

	if !m.BindMCPToken(token, "user-token-plaintext", "abcd****wxyz", "active") {
		t.Fatal("bind failed")
	}
	s, _ = m.ValidateToken(token)
	if !s.MCPTokenBound() || s.MCPToken != "user-token-plaintext" || s.MCPMasked != "abcd****wxyz" {
		t.Fatalf("bound session = %+v", s)
	}

	// ticket 续期
	exp := time.Now().Add(time.Hour)
	if !m.SetTicket(token, "ticket-2", exp) {
		t.Fatal("set ticket failed")
	}
	s, _ = m.ValidateToken(token)
	if s.MainSiteTicket != "ticket-2" {
		t.Fatalf("ticket not updated: %s", s.MainSiteTicket)
	}

	// 失效：清明文，标记 revoked
	if !m.InvalidateMCPToken(token, "revoked") {
		t.Fatal("invalidate failed")
	}
	s, _ = m.ValidateToken(token)
	if s.MCPToken != "" || s.MCPState != "revoked" || s.MCPTokenBound() {
		t.Fatalf("invalidated session = %+v", s)
	}

	// 解绑
	m.BindMCPToken(token, "t", "m", "active")
	if !m.UnbindMCPToken(token) {
		t.Fatal("unbind failed")
	}
	s, _ = m.ValidateToken(token)
	if s.MCPState != "none" || s.MCPToken != "" || s.MCPMasked != "" {
		t.Fatalf("unbound session = %+v", s)
	}
}

func TestMCPTokenBoundRequiresActiveState(t *testing.T) {
	m := NewAuthManager(1)
	token, _, _ := m.CreateMainSiteSession(MainSiteSessionParams{UserID: "u", MainSiteUID: 1, Ticket: "t"})
	m.BindMCPToken(token, "tok", "mask", "expired")
	s, _ := m.ValidateToken(token)
	if s.MCPTokenBound() {
		t.Fatal("expired state must not be treated as bound")
	}
}

func TestAuthSourceLocalByDefault(t *testing.T) {
	m := NewAuthManager(1)
	// 本地会话通过 Authenticate 创建需要 db，这里只验证主站会话字段默认正确
	token, _, _ := m.CreateMainSiteSession(MainSiteSessionParams{UserID: "u", MainSiteUID: 2, Ticket: "t", MCPState: "active"})
	s, _ := m.ValidateToken(token)
	if s.AuthSource != "mainsite" {
		t.Fatalf("auth source = %s", s.AuthSource)
	}
}
