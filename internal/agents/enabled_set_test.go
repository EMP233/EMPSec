package agents

import (
	"strings"
	"testing"
)

func TestSetMarkdownAgentEnabled(t *testing.T) {
	base := `---
id: avevasion
name: 免杀规避专员
description: optional
---

body text
`

	// 停用：写入 enabled: false
	off, err := SetMarkdownAgentEnabled(base, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(off), "enabled: false") {
		t.Fatalf("停用后应含 enabled: false:\n%s", off)
	}
	if !strings.Contains(string(off), "body text") || !strings.Contains(string(off), "id: avevasion") {
		t.Fatal("停用不应丢正文或其它 front matter")
	}

	// 重新启用：删除 enabled 行（回到缺省）
	on, err := SetMarkdownAgentEnabled(string(off), true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(on), "enabled:") {
		t.Fatalf("启用后应移除 enabled 行:\n%s", on)
	}
	if !strings.Contains(string(on), "body text") {
		t.Fatal("启用不应丢正文")
	}

	// 幂等：重复停用不应产生两行 enabled
	off2, _ := SetMarkdownAgentEnabled(string(off), false)
	if strings.Count(string(off2), "enabled: false") != 1 {
		t.Fatalf("重复停用应只保留一行 enabled:\n%s", off2)
	}
}
