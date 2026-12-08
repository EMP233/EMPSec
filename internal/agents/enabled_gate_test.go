package agents

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSubAgentEnabledGate 锁定可选 agent 的默认关闭语义：
//   - enabled: false → 只进管理列表 FileEntries，不参与调度 SubAgents；
//   - 省略 enabled    → 视为启用，保持既有 22 个 agent 的行为不变。
func TestSubAgentEnabledGate(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}

	write("avevasion.md", `---
id: avevasion
name: 免杀规避专员
description: optional
enabled: false
---

disabled body
`)
	write("worker.md", `---
id: worker
name: Worker
description: baseline
---

enabled by default
`)

	load, err := LoadMarkdownAgentsDir(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	var subIDs []string
	for _, s := range load.SubAgents {
		subIDs = append(subIDs, s.ID)
	}
	if len(subIDs) != 1 || subIDs[0] != "worker" {
		t.Fatalf("SubAgents 应只含 worker，实际 %v", subIDs)
	}

	var fileIDs []string
	for _, f := range load.FileEntries {
		fileIDs = append(fileIDs, f.Config.ID)
	}
	if len(fileIDs) != 2 {
		t.Fatalf("FileEntries 应保留 2 个（含 disabled），实际 %v", fileIDs)
	}

	// 缺省 enabled 必须解析为启用
	for _, s := range load.SubAgents {
		if s.Enabled != nil && !*s.Enabled {
			t.Fatalf("缺省 enabled 不应为 false: %+v", s)
		}
	}
}
