package app

import (
	"compress/gzip"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

// gzipStaticExtensions 列出适合 gzip 的静态文本资源扩展名。
// 图片/字体/压缩包本身已压缩，跳过以免浪费 CPU。
var gzipStaticExtensions = map[string]struct{}{
	".css": {}, ".js": {}, ".mjs": {}, ".json": {}, ".svg": {},
	".html": {}, ".txt": {}, ".map": {}, ".xml": {},
}

// gzipStaticFileServer 返回一个替代 router.Static 的 handler：
// 对支持 gzip 的浏览器按需压缩文本静态资源，其余请求原样交给 http.FileServer。
// 不动源文件、不改前端引用，浏览器通过标准 Accept-Encoding 协商。
func gzipStaticFileServer(root string) gin.HandlerFunc {
	fileServer := http.StripPrefix("/static/", http.FileServer(http.Dir(root)))
	return func(c *gin.Context) {
		req := c.Request
		if req.Method == http.MethodHead || req.Header.Get("Range") != "" ||
			!strings.Contains(strings.ToLower(req.Header.Get("Accept-Encoding")), "gzip") ||
			func() bool {
				_, ok := gzipStaticExtensions[strings.ToLower(path.Ext(req.URL.Path))]
				return !ok
			}() {
			fileServer.ServeHTTP(c.Writer, req)
			return
		}

		gz := gzip.NewWriter(c.Writer)
		c.Writer.Header().Set("Content-Encoding", "gzip")
		c.Writer.Header().Add("Vary", "Accept-Encoding")
		c.Writer.Header().Del("Content-Length") // http.FileServer 会按原大小设置
		fileServer.ServeHTTP(&staticGzipResponseWriter{ResponseWriter: c.Writer, gz: gz}, req)
		_ = gz.Close()
	}
}

// staticGzipResponseWriter 让 http.FileServer 的输出经过 gzip。
// 嵌入 http.ResponseWriter 即可满足 FileServer 的接口需求（它只写 Header/Write/WriteHeader）。
type staticGzipResponseWriter struct {
	http.ResponseWriter
	gz *gzip.Writer
}

func (w *staticGzipResponseWriter) Write(p []byte) (int, error) {
	return w.gz.Write(p)
}

func (w *staticGzipResponseWriter) WriteHeader(code int) {
	// FileServer 设置的 Content-Length 对应原始字节，gzip 后必须移除；
	// 状态码原样透传（200/404/206 等）。
	if code == http.StatusOK {
		w.Header().Del("Content-Length")
	}
	w.ResponseWriter.WriteHeader(code)
}
