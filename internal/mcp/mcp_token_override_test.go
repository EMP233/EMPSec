package mcp

import (
	"context"
	"net/http"
	"testing"
)

// captureTransport 记录 RoundTrip 收到的请求头，不发起真实网络请求。
type captureTransport struct {
	gotAuth string
	gotHost string
}

func (c *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.gotAuth = req.Header.Get("Authorization")
	c.gotHost = req.URL.Host
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}, nil
}

func TestHeaderRoundTripper_ContextOverride(t *testing.T) {
	static := map[string]string{"Authorization": "Bearer guest-token"}
	tests := []struct {
		name     string
		ctx      context.Context
		url      string
		wantAuth string
	}{
		{
			name:     "no override keeps static token",
			ctx:      context.Background(),
			url:      "http://resource.emp233.top:16666/mcp",
			wantAuth: "Bearer guest-token",
		},
		{
			name:     "host match overrides with user token",
			ctx:      WithMCPTokenOverride(context.Background(), "user-abc", "Resource.Emp233.TOP:16666"),
			url:      "http://resource.emp233.top:16666/mcp",
			wantAuth: "Bearer user-abc",
		},
		{
			name:     "host mismatch keeps static token (no leakage to other MCP)",
			ctx:      WithMCPTokenOverride(context.Background(), "user-abc", "resource.emp233.top:16666"),
			url:      "http://other.example.com:9999/mcp",
			wantAuth: "Bearer guest-token",
		},
		{
			name:     "empty token no override",
			ctx:      WithMCPTokenOverride(context.Background(), "", "resource.emp233.top:16666"),
			url:      "http://resource.emp233.top:16666/mcp",
			wantAuth: "Bearer guest-token",
		},
		{
			name:     "empty target host no override",
			ctx:      WithMCPTokenOverride(context.Background(), "user-abc", ""),
			url:      "http://resource.emp233.top:16666/mcp",
			wantAuth: "Bearer guest-token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			capture := &captureTransport{}
			rt := &headerRoundTripper{headers: static, base: capture}
			req, err := http.NewRequestWithContext(tt.ctx, http.MethodPost, tt.url, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := rt.RoundTrip(req); err != nil {
				t.Fatal(err)
			}
			if capture.gotAuth != tt.wantAuth {
				t.Fatalf("Authorization = %q, want %q", capture.gotAuth, tt.wantAuth)
			}
		})
	}
}

func TestMCPTokenOverrideFromContext(t *testing.T) {
	if ov := MCPTokenOverrideFromContext(context.Background()); ov != nil {
		t.Fatalf("empty ctx should return nil, got %+v", ov)
	}
	ctx := WithMCPTokenOverride(context.Background(), " tok ", " HOST:16666 ")
	ov := MCPTokenOverrideFromContext(ctx)
	if ov == nil || ov.Token != "tok" || ov.TargetHost != "host:16666" {
		t.Fatalf("override = %+v", ov)
	}
	// 覆盖函数不应修改原 ctx 的其它值：nil ctx 安全
	if WithMCPTokenOverride(nil, "x", "y") != nil {
		t.Fatal("nil ctx should stay nil")
	}
}
