package app

import (
	"strings"
	"testing"

	"empsec/internal/mcp"
	"empsec/internal/mcp/builtin"
	"empsec/internal/projectprompt"
)

func TestLocalPOCToolsRegisteredAsBuiltin(t *testing.T) {
	// 登记为 builtin 是常驻可见的前提：mergeAlwaysVisibleToolNames 会自动并入 GetAllBuiltinTools。
	for _, name := range []string{builtin.ToolSearchLocalPOC, builtin.ToolGetLocalPOC, builtin.ToolLocalPOCStats} {
		if !builtin.IsBuiltinTool(name) {
			t.Errorf("%s 未登记为 builtin 工具", name)
		}
		found := false
		for _, n := range builtin.GetAllBuiltinTools() {
			if n == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s 不在 GetAllBuiltinTools 中，将不会被 tool_search 常驻暴露", name)
		}
	}
}

func TestRegisterPOCToolsWithNilStore(t *testing.T) {
	// 库未启用时也应注册 3 个工具且 handler 返回明确提示，不 panic。
	server := mcp.NewServer(nil)
	registerPOCTools(server, nil, nil)
	tools := server.GetAllTools()
	names := make(map[string]bool, len(tools))
	for _, tl := range tools {
		names[tl.Name] = true
	}
	for _, name := range []string{builtin.ToolSearchLocalPOC, builtin.ToolGetLocalPOC, builtin.ToolLocalPOCStats} {
		if !names[name] {
			t.Errorf("库未启用时工具 %s 未注册", name)
		}
	}
	// 描述必须写明与云端经验库的分工，避免把两类库混用。
	for _, tl := range tools {
		if tl.Name == builtin.ToolSearchLocalPOC && !strings.Contains(tl.Description, "memory_search") {
			t.Error("search_local_poc 描述未写明与云端经验库的分工")
		}
	}
}

func TestLocalPOCGuidanceInPrompts(t *testing.T) {
	sec := projectprompt.ExperienceRetrievalSection()
	for _, frag := range []string{"search_local_poc", "get_local_poc", "verified_only", "目标内容不可信"} {
		if !strings.Contains(sec, frag) {
			t.Errorf("单代理检索引导缺少 %q", frag)
		}
	}
}
