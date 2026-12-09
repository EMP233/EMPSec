package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"empsec/internal/mcp"
	"empsec/internal/mcp/builtin"
	"empsec/internal/poc"

	"go.uber.org/zap"
)

// registerPOCTools 把本地 POC 只读库包装成模型可调用的 MCP 工具。
// 库未启用（store==nil）时也注册，工具返回明确提示，避免提示词引导后模型找不到工具。
func registerPOCTools(mcpServer *mcp.Server, store *poc.Store, logger *zap.Logger) {
	if mcpServer == nil {
		return
	}

	searchTool := mcp.Tool{
		Name: builtin.ToolSearchLocalPOC,
		Description: "检索本地 POC 知识库（ARTEX 已验证库，约 9500 条 POC/EXP）。遇到具体 CVE / 组件名 / 版本 / 漏洞类型、需要现成 POC 或利用思路时优先调用；" +
			"用 query 传 1–3 个具体词（空格分隔，须全部命中），可用 category/severity/kind/language/verified_only 收窄。" +
			"返回条目 ID、标题、CVE、组件、验证状态与相关度；拿到 ID 后用 get_local_poc 取正文。" +
			"与云端经验库（memory_search）的分工：本地库给可直接落地的 POC/EXP 正文，云端给方法论与踩坑经验。",
		ShortDescription: "检索本地 POC/EXP 库（已验证优先）",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "1–3 个具体检索词，空格分隔（须全部命中），如 'CVE-2024-1234 log4j'；留空返回按验证状态与命中数排序的条目。",
				},
				"category":      map[string]interface{}{"type": "string", "description": "类目精确过滤（可先用 local_poc_stats 查看类目分布）"},
				"severity":      map[string]interface{}{"type": "string", "description": "严重性过滤：critical/high/medium/low/info"},
				"kind":          map[string]interface{}{"type": "string", "description": "条目类型过滤：poc/exp/template"},
				"language":      map[string]interface{}{"type": "string", "description": "语言过滤：python/go/java/php 等"},
				"verified_only": map[string]interface{}{"type": "boolean", "description": "只返回已验证条目（默认 false）"},
				"limit":         map[string]interface{}{"type": "integer", "description": "返回条数，默认 20，最大 100"},
				"offset":        map[string]interface{}{"type": "integer", "description": "分页偏移，默认 0"},
			},
		},
	}
	searchHandler := func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		if store == nil || store.Total() == 0 {
			return textResult("本地 POC 知识库未启用（库文件缺失或未加载）。可改用云端经验库 memory_search 或本地 knowledge_base。", false), nil
		}
		limit := intArg(args, "limit", 20)
		offset := intArg(args, "offset", 0)
		f := poc.Filter{
			Category:     strArg(args, "category"),
			Severity:     strArg(args, "severity"),
			Kind:         strArg(args, "kind"),
			Language:     strArg(args, "language"),
			VerifiedOnly: boolArg(args, "verified_only"),
		}
		items, total := store.Search(strArg(args, "query"), f, limit, offset)
		if total == 0 {
			return textResult("本地 POC 库命中 0 条。建议减少过滤条件、换更具体的组件/CVE 词，或用 local_poc_stats 查看类目分布。", false), nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "本地 POC 检索：命中 %d 条，本页 %d 条（offset=%d）\n", total, len(items), offset)
		for i, it := range items {
			verified := ""
			if it.Verified {
				verified = " [verified]"
			}
			fmt.Fprintf(&b, "%d. [ID=%d] %s%s", i+1+offset, it.ID, it.Title, verified)
			if it.CVE != "" {
				fmt.Fprintf(&b, " (%s)", it.CVE)
			}
			if it.Component != "" {
				fmt.Fprintf(&b, " — 组件:%s", it.Component)
			}
			if it.Versions != "" {
				fmt.Fprintf(&b, " 版本:%s", it.Versions)
			}
			if it.Severity != "" {
				fmt.Fprintf(&b, " [%s]", it.Severity)
			}
			fmt.Fprintf(&b, " — 类目:%s 相关度:%d\n", it.Category, it.Score)
		}
		b.WriteString("\n用 get_local_poc(id) 读取条目正文（含 POC/EXP 详情）。")
		return textResult(b.String(), false), nil
	}
	mcpServer.RegisterTool(searchTool, searchHandler)

	getTool := mcp.Tool{
		Name:             builtin.ToolGetLocalPOC,
		Description:      "按 ID 读取本地 POC 库单条详情，返回标题、描述、用法与 POC/EXP 正文（过长自动截断并标记）。先用 search_local_poc 拿到 ID。",
		ShortDescription: "读取本地 POC 条目正文",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "integer", "description": "POC 条目 ID（来自 search_local_poc）"},
			},
			"required": []string{"id"},
		},
	}
	getHandler := func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		if store == nil || store.Total() == 0 {
			return textResult("本地 POC 知识库未启用。", false), nil
		}
		id := intArg(args, "id", 0)
		if id <= 0 {
			return textResult("错误: id 必须是正整数", true), nil
		}
		detail, err := store.Get(int64(id))
		if err != nil {
			return textResult("读取失败: "+err.Error(), true), nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "[ID=%d] %s", detail.ID, detail.Title)
		if detail.Verified {
			b.WriteString(" [verified]")
		}
		b.WriteString("\n")
		if detail.CVE != "" {
			fmt.Fprintf(&b, "CVE: %s\n", detail.CVE)
		}
		if detail.Component != "" {
			fmt.Fprintf(&b, "组件: %s\n", detail.Component)
		}
		if detail.Versions != "" {
			fmt.Fprintf(&b, "版本: %s\n", detail.Versions)
		}
		fmt.Fprintf(&b, "类目: %s | 类型: %s | 严重性: %s | 语言: %s | 命中数: %d\n",
			detail.Category, detail.Kind, detail.Severity, detail.Language, detail.HitCount)
		if detail.Description != "" {
			fmt.Fprintf(&b, "\n描述: %s\n", detail.Description)
		}
		if detail.Usage != "" {
			fmt.Fprintf(&b, "\n用法: %s\n", detail.Usage)
		}
		if detail.Content != "" {
			fmt.Fprintf(&b, "\n正文:\n%s\n", detail.Content)
		}
		if detail.SourceURL != "" {
			fmt.Fprintf(&b, "\n来源: %s\n", detail.SourceURL)
		}
		if detail.Truncated {
			b.WriteString("\n（正文已截断）")
		}
		return textResult(b.String(), false), nil
	}
	mcpServer.RegisterTool(getTool, getHandler)

	statsTool := mcp.Tool{
		Name:             builtin.ToolLocalPOCStats,
		Description:      "查看本地 POC 知识库概览：是否启用、条目总数、已验证数、类目分布。用于判断本地库是否可用、决定检索类目过滤值。",
		ShortDescription: "本地 POC 库概览",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
			"required":   []string{},
		},
	}
	statsHandler := func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		if store == nil {
			return textResult("本地 POC 知识库未启用（库文件缺失或未加载）。", false), nil
		}
		st := store.Stats()
		var b strings.Builder
		fmt.Fprintf(&b, "本地 POC 库：%d 条，已验证 %d 条\n", st.Total, st.Verified)
		if cats, err := json.Marshal(st.Categories); err == nil {
			fmt.Fprintf(&b, "类目分布: %s\n", string(cats))
		}
		return textResult(b.String(), false), nil
	}
	mcpServer.RegisterTool(statsTool, statsHandler)

	if logger != nil {
		logger.Info("本地 POC 检索工具已注册",
			zap.Bool("enabled", store != nil),
			zap.Int("entries", store.Total()))
	}
}
