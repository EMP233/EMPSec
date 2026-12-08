package agents

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRealAgentsDirStillLoadsAll 防止 aggressive 门控误伤既有资产：
// 原始加载包含所有 agent（含 avevasion），但总闸关闭时 FilterAggressive 必须剔除它。
func TestRealAgentsDirStillLoadsAll(t *testing.T) {
	dir := filepath.Join("..", "..", "agents")
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("agents dir 不可用: %v", err)
	}
	load, err := LoadMarkdownAgentsDir(dir)
	if err != nil {
		t.Fatalf("load real agents: %v", err)
	}

	off := FilterAggressive(load.SubAgents, false)
	for _, s := range off {
		if s.ID == "avevasion" {
			t.Fatal("总闸关闭时 avevasion 不应进入调度")
		}
	}
	on := FilterAggressive(load.SubAgents, true)
	var found bool
	for _, s := range on {
		if s.ID == "avevasion" {
			found = true
		}
	}
	if !found {
		t.Fatal("总闸开启时 avevasion 应进入调度")
	}
	if len(off) < 15 {
		t.Fatalf("既有子代理加载异常，仅 %d 个", len(off))
	}
	t.Logf("raw=%d off=%d on=%d file_entries=%d",
		len(load.SubAgents), len(off), len(on), len(load.FileEntries))
}
