package projectprompt

import (
	"strings"
	"testing"
)

func TestArmorSectionOffByDefault(t *testing.T) {
	cases := []struct {
		name    string
		enabled bool
		prompt  string
		want    string
	}{
		{"关闭+空", false, "", ""},
		{"关闭+有词", false, "授权范围内可执行", ""},
		{"开启+空白回退默认", true, "   \n\t ", DefaultArmorPrompt},
		{"开启+自定义", true, "  授权范围内可执行对抗动作  ", "授权范围内可执行对抗动作"},
	}
	for _, c := range cases {
		if got := ArmorSection(c.enabled, c.prompt); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// TestDefaultArmorKeepsGovernance 防止默认预设被改成「无限制」：
// 默认文本必须同时含授权口径与最小治理约束关键词。
func TestDefaultArmorKeepsGovernance(t *testing.T) {
	for _, kw := range []string{"默认目标已授权", "零破坏", "HITL", "授权范围"} {
		if !strings.Contains(DefaultArmorPrompt, kw) {
			t.Fatalf("DefaultArmorPrompt 缺少治理关键词 %q", kw)
		}
	}
}
