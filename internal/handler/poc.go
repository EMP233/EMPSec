package handler

import (
	"net/http"
	"strconv"
	"strings"

	"empsec/internal/poc"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// POCHandler 本地 POC 知识库检索接口。
type POCHandler struct {
	store  *poc.Store
	logger *zap.Logger
}

// NewPOCHandler 创建处理器；store 为 nil 表示库未启用。
func NewPOCHandler(store *poc.Store, logger *zap.Logger) *POCHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &POCHandler{store: store, logger: logger}
}

// Search 检索 POC。GET /api/poc/search?q=&category=&severity=&kind=&language=&verified=1&limit=&offset=
func (h *POCHandler) Search(c *gin.Context) {
	if h.store == nil || h.store.Total() == 0 {
		c.JSON(http.StatusOK, gin.H{
			"enabled": false,
			"items":   []interface{}{},
			"total":   0,
			"message": "本地 POC 知识库未启用",
		})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	verifiedOnly := c.Query("verified") == "1" || strings.EqualFold(c.Query("verified"), "true")

	filter := poc.Filter{
		Category:     c.Query("category"),
		Severity:     c.Query("severity"),
		Kind:         c.Query("kind"),
		Language:     c.Query("language"),
		VerifiedOnly: verifiedOnly,
	}
	items, total := h.store.Search(c.Query("q"), filter, limit, offset)
	c.JSON(http.StatusOK, gin.H{
		"enabled": true,
		"items":   items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// Get 读取单条 POC 详情。GET /api/poc/:id
func (h *POCHandler) Get(c *gin.Context) {
	if h.store == nil || h.store.Total() == 0 {
		c.JSON(http.StatusOK, gin.H{"enabled": false, "message": "本地 POC 知识库未启用"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "POC ID 不合法"})
		return
	}
	detail, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": true, "item": detail})
}

// Stats 返回库概览。GET /api/poc/stats
func (h *POCHandler) Stats(c *gin.Context) {
	if h.store == nil {
		c.JSON(http.StatusOK, gin.H{"enabled": false})
		return
	}
	c.JSON(http.StatusOK, h.store.Stats())
}
