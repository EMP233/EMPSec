package app

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newGzipStaticTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "css"), 0755); err != nil {
		t.Fatal(err)
	}
	css := strings.Repeat("body { color: #1a1a1a; padding: 0; }\n", 2000)
	if err := os.WriteFile(filepath.Join(root, "css", "style.css"), []byte(css), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "logo.png"), []byte("fake-png-bytes"), 0644); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	h := gzipStaticFileServer(root)
	r.GET("/static/*filepath", h)
	r.HEAD("/static/*filepath", h)
	return r
}

func TestGzipStatic_CompressesText(t *testing.T) {
	r := newGzipStaticTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body head=%q", w.Code, firstN(w.Body.String(), 120))
	}
	if got := w.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if got := w.Header().Get("Content-Length"); got != "" {
		t.Fatalf("Content-Length should be removed, got %q", got)
	}
	if !strings.Contains(w.Header().Get("Vary"), "Accept-Encoding") {
		t.Fatalf("Vary should include Accept-Encoding, got %q", w.Header().Get("Vary"))
	}
	zr, err := gzip.NewReader(strings.NewReader(w.Body.String()))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	plain, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	if len(plain) < 50000 {
		t.Fatalf("decompressed body too small: %d", len(plain))
	}
	if w.Body.Len() >= len(plain) {
		t.Fatalf("gzip did not shrink body: %d vs %d", w.Body.Len(), len(plain))
	}
}

func TestGzipStatic_PassthroughWithoutAcceptEncoding(t *testing.T) {
	r := newGzipStaticTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("Content-Encoding should be empty, got %q", got)
	}
	if !strings.Contains(w.Body.String(), "body { color: #1a1a1a") {
		t.Fatal("plain body missing")
	}
}

func TestGzipStatic_SkipsNonText(t *testing.T) {
	r := newGzipStaticTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/static/logo.png", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("binary should not be gzipped by middleware, got %q", got)
	}
	if w.Body.String() != "fake-png-bytes" {
		t.Fatalf("unexpected body: %q", w.Body.String())
	}
}

func TestGzipStatic_SkipsRangeRequests(t *testing.T) {
	r := newGzipStaticTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Range", "bytes=0-99")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206", w.Code)
	}
	if got := w.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("range request should not be gzipped, got %q", got)
	}
}

func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
