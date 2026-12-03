package multiagent

import (
	"strings"
	"testing"

	"empsec/internal/config"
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
