package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"empsec/internal/agent"
	"empsec/internal/database"
	"empsec/internal/mcp"
	"empsec/internal/mcp/builtin"

	"go.uber.org/zap"
)

// registerSubagentTraceTools exposes step-level process traces of the current
// conversation so sub-agents can reuse observations that have not yet been
// promoted to blackboard facts. Scope is always the current conversation.
func registerSubagentTraceTools(mcpServer *mcp.Server, db *database.DB, logger *zap.Logger) {
	if db == nil {
		return
	}

	searchTool := mcp.Tool{
		Name: builtin.ToolSearchSubagentTraces,
		Description: "搜索当前对话内各代理（含子代理）的执行过程轨迹：按关键字匹配工具调用/结果与过程消息，返回摘要 + stepId + 代理名。" +
			"用于复用别人尚未写成 Fact 的观察，避免重复探测。默认搜全部事件；传 event_type 可只看 tool_call/tool_result。" +
			"命中后如需原文再调 get_subagent_trace；确认为事实时用 upsert_project_fact 落库。" +
			"范围仅限当前对话，不会跨对话泄露。",
		ShortDescription: "搜索当前对话的子代理执行轨迹",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query":      map[string]interface{}{"type": "string", "description": "关键字（匹配消息与 data JSON）"},
				"event_type": map[string]interface{}{"type": "string", "description": "可选：tool_call | tool_result | eino_agent_reply 等", "enum": []string{"tool_call", "tool_result", "eino_agent_reply", "thinking", "progress", "error"}},
				"limit":      map[string]interface{}{"type": "integer", "description": "返回条数，默认 30，最大 100"},
			},
		},
	}
	mcpServer.RegisterTool(searchTool, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		convID := agent.ConversationIDFromContext(ctx)
		if strings.TrimSpace(convID) == "" {
			return textResult("错误: 当前工具调用未绑定对话，无法检索轨迹", true), nil
		}
		rows, err := db.SearchWorkerTraces(convID, strArg(args, "query"), strArg(args, "event_type"), intArg(args, "limit", 30))
		if err != nil {
			return textResult("错误: "+err.Error(), true), nil
		}
		return textResult(formatTraceSummaries(rows), false), nil
	})

	listTool := mcp.Tool{
		Name:             builtin.ToolListSubagentTraces,
		Description:      "按时间倒序列出当前对话内最近的执行过程轨迹（含子代理）。可按 eino_agent 过滤某个代理；先 here 浏览再 get_subagent_trace 取全文。范围仅限当前对话。",
		ShortDescription: "列出当前对话的子代理执行轨迹",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"eino_agent": map[string]interface{}{"type": "string", "description": "可选：只列某个代理（主代理或子代理 id）"},
				"limit":      map[string]interface{}{"type": "integer", "description": "返回条数，默认 30，最大 100"},
			},
		},
	}
	mcpServer.RegisterTool(listTool, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		convID := agent.ConversationIDFromContext(ctx)
		if strings.TrimSpace(convID) == "" {
			return textResult("错误: 当前工具调用未绑定对话，无法列出轨迹", true), nil
		}
		rows, err := db.ListWorkerTraces(convID, strArg(args, "eino_agent"), intArg(args, "limit", 30))
		if err != nil {
			return textResult("错误: "+err.Error(), true), nil
		}
		return textResult(formatTraceSummaries(rows), false), nil
	})

	getTool := mcp.Tool{
		Name:             builtin.ToolGetSubagentTrace,
		Description:      "按 stepId 读取一条执行过程轨迹的完整原文（message + data）。用于展开 search/list_subagent_traces 命中的步骤；确认后建议用 upsert_project_fact 升级为正式 Fact。范围仅限当前对话。",
		ShortDescription: "读取单条轨迹全文",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"step_id": map[string]interface{}{"type": "string", "description": "轨迹步骤 ID（来自 search/list 的 stepId）"},
			},
			"required": []string{"step_id"},
		},
	}
	mcpServer.RegisterTool(getTool, func(ctx context.Context, args map[string]interface{}) (*mcp.ToolResult, error) {
		convID := agent.ConversationIDFromContext(ctx)
		if strings.TrimSpace(convID) == "" {
			return textResult("错误: 当前工具调用未绑定对话，无法读取轨迹", true), nil
		}
		stepID := strArg(args, "step_id")
		if strings.TrimSpace(stepID) == "" {
			return textResult("错误: step_id 必填", true), nil
		}
		detail, err := db.GetWorkerTrace(convID, stepID)
		if err != nil {
			return textResult("错误: "+err.Error(), true), nil
		}
		if detail == nil {
			return textResult("未找到该轨迹步骤", false), nil
		}
		payload, _ := json.MarshalIndent(detail, "", "  ")
		return textResult(string(payload), false), nil
	})

	if logger != nil {
		logger.Debug("子代理轨迹检索 MCP 工具注册成功")
	}
}

func formatTraceSummaries(rows []database.WorkerTraceSummary) string {
	if len(rows) == 0 {
		return "未找到匹配的执行轨迹。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "共 %d 条（按时间倒序）：\n", len(rows))
	for _, r := range rows {
		agentName := r.EinoAgent
		if agentName == "" {
			agentName = "main"
		}
		fmt.Fprintf(&b, "- stepId=%s | 代理=%s | 事件=%s", r.ID, agentName, r.EventType)
		if r.ToolName != "" {
			fmt.Fprintf(&b, " | 工具=%s", r.ToolName)
		}
		fmt.Fprintf(&b, " | %s\n  %s\n", r.CreatedAt, r.Preview)
	}
	b.WriteString("需要原文时用 get_subagent_trace(step_id)。")
	return b.String()
}
