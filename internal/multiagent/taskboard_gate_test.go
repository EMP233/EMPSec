package multiagent

import (
	"strings"
	"testing"

	"empsec/internal/config"
	"empsec/internal/database"
)

func TestTaskboardGateEnabled(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"", true},
		{"prompt", true},
		{"PROMPT", true},
		{"off", false},
		{"OFF", false},
	}
	for _, c := range cases {
		ma := &config.MultiAgentConfig{TaskboardGateControls: c.value}
		if got := TaskboardGateEnabled(ma); got != c.want {
			t.Fatalf("value=%q: got %v, want %v", c.value, got, c.want)
		}
	}
	if TaskboardGateEnabled(nil) {
		t.Fatal("nil config should disable the gate")
	}
}

func TestBuildTaskboardReadyLines(t *testing.T) {
	tasks := []database.ConversationPlanTask{
		{ID: "t1", Subject: "扫端口", Status: "pending"},
		{ID: "t2", Subject: "横向", Status: "pending", BlockedBy: []string{"t1"}, Description: "依赖 fact:admin_credential"},
		{ID: "t3", Subject: "拿 shell", Status: "pending", Description: "需要 fact:host.list"},
		{ID: "t4", Subject: "已完", Status: "completed"},
	}

	// 项目已绑定但黑板为空：fact 依赖必须判为未就绪（原 len(confirmed)>0 会误判 ready）。
	ready, waiting := buildTaskboardReadyLines(tasks, map[string]bool{}, true)
	if len(ready) != 1 || !strings.Contains(ready[0], "t1") {
		t.Fatalf("bound+empty board: ready=%v, want only t1", ready)
	}
	if len(waiting) != 2 {
		t.Fatalf("bound+empty board: waiting=%v, want 2", waiting)
	}

	// 事实确认后，只解除对应依赖；t2 仍被前置任务 t1 阻塞。
	ready, waiting = buildTaskboardReadyLines(tasks, map[string]bool{"host.list": true, "admin_credential": true}, true)
	if len(ready) != 2 {
		t.Fatalf("facts confirmed: ready=%v, want t1+t3", ready)
	}
	if len(waiting) != 1 || !strings.Contains(waiting[0], "t2") {
		t.Fatalf("facts confirmed: waiting=%v, want only t2 blocked by t1", waiting)
	}

	// 未绑定项目：无法校验 fact，跳过该检查（引导而非强制）；t3 直接 ready。
	ready, waiting = buildTaskboardReadyLines(tasks, nil, false)
	if len(ready) != 2 || !strings.Contains(ready[0], "t1") || !strings.Contains(ready[1], "t3") {
		t.Fatalf("unbound: ready=%v, want t1+t3", ready)
	}
	if len(waiting) != 1 || !strings.Contains(waiting[0], "t2") {
		t.Fatalf("unbound: waiting=%v, want only t2 blocked by t1", waiting)
	}
}

func TestTaskFactRefPattern(t *testing.T) {
	desc := "先拿 admin_credential，需要 fact: admin_credential 才能横向；另见 fact:host.list"
	matches := taskFactRefPattern.FindAllStringSubmatch(desc, -1)
	if len(matches) != 2 {
		t.Fatalf("matches = %d, want 2", len(matches))
	}
	if strings.TrimSpace(matches[0][1]) != "admin_credential" {
		t.Fatalf("first key = %q", matches[0][1])
	}
	if strings.TrimSpace(matches[1][1]) != "host.list" {
		t.Fatalf("second key = %q", matches[1][1])
	}
}
