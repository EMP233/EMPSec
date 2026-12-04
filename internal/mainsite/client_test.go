package mainsite

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"empsec/internal/config"
)

func TestClientSignatureAndEnvelope(t *testing.T) {
	const secret = "test-secret-123"
	var gotCanonical string
	var gotAction string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 复算签名（服务端视角）
		buf := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(buf)
		var body map[string]interface{}
		_ = json.Unmarshal(buf, &body)
		action, _ := body["action"].(string)
		gotAction = action
		ts := r.Header.Get("X-EMPSec-Timestamp")
		nonce := r.Header.Get("X-EMPSec-Nonce")
		sum := sha256.Sum256(buf)
		canonical := "POST|/empsec_api.php|" + action + "|" + ts + "|" + nonce + "|" + hex.EncodeToString(sum[:])
		gotCanonical = canonical
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write([]byte(canonical))
		want := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(want), []byte(strings.ToLower(r.Header.Get("X-EMPSec-Signature")))) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"ok":false,"code":"BAD_SIGNATURE","error":"bad"}`))
			return
		}
		// 返回 login 信封
		_, _ = w.Write([]byte(`{"ok":true,"data":{"uid":5,"username":"tester","role":1,"ticket":"tk","ticket_expires_at":1700000000,"mcp_state":{"state":"none"},"self_token_enabled":true}}`))
	}))
	defer srv.Close()

	cfg := config.MainSiteConfig{
		Enabled:        true,
		BaseURL:        srv.URL,
		ClientID:       "empsec",
		SharedSecret:   secret,
		TimeoutSeconds: 5,
	}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Login(context.Background(), "tester", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if res.UID != 5 || res.Ticket != "tk" || res.MCPState.State != "none" {
		t.Fatalf("result = %+v", res)
	}
	if gotAction != "login" || !strings.Contains(gotCanonical, "|login|") {
		t.Fatalf("canonical = %q action=%q", gotCanonical, gotAction)
	}
}

func TestClientAPIErrorMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"ok":false,"code":"AUTH_FAILED","error":"用户名或密码错误"}`))
	}))
	defer srv.Close()
	c, _ := NewClient(config.MainSiteConfig{Enabled: true, BaseURL: srv.URL, ClientID: "empsec", SharedSecret: "s"})
	_, err := c.Login(context.Background(), "u", "p")
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Code != CodeAuthFailed || apiErr.HTTP != 401 {
		t.Fatalf("err = %v", err)
	}
}

func TestNewClientRequiresConfig(t *testing.T) {
	if _, err := NewClient(config.MainSiteConfig{}); err == nil {
		t.Fatal("disabled config should error")
	}
	if _, err := NewClient(config.MainSiteConfig{Enabled: true, BaseURL: "http://x"}); err == nil {
		t.Fatal("missing secret should error")
	}
}
