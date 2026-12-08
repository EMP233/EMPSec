package agents

import (
	"testing"

	"empsec/internal/config"
)

func TestFilterAggressiveSemantics(t *testing.T) {
	on := true
	off := false
	subs := []config.MultiAgentSubConfig{
		{ID: "plain"},                          // 普通，总闸无关
		{ID: "agg", Aggressive: true},          // 高攻击性，跟随总闸
		{ID: "agg-forced", Aggressive: true, Enabled: &on},  // 显式启用，覆盖总闸
		{ID: "agg-off", Aggressive: true, Enabled: &off},    // 显式停用，永不调度
	}

	ids := func(s []config.MultiAgentSubConfig) []string {
		out := make([]string, 0, len(s))
		for _, x := range s {
			out = append(out, x.ID)
		}
		return out
	}

	gotOff := ids(FilterAggressive(subs, false))
	wantOff := []string{"plain", "agg-forced"}
	if len(gotOff) != len(wantOff) {
		t.Fatalf("总闸关闭: got %v want %v", gotOff, wantOff)
	}
	for i := range wantOff {
		if gotOff[i] != wantOff[i] {
			t.Fatalf("总闸关闭: got %v want %v", gotOff, wantOff)
		}
	}

	gotOn := ids(FilterAggressive(subs, true))
	wantOn := []string{"plain", "agg", "agg-forced"}
	if len(gotOn) != len(wantOn) {
		t.Fatalf("总闸开启: got %v want %v", gotOn, wantOn)
	}
	for i := range wantOn {
		if gotOn[i] != wantOn[i] {
			t.Fatalf("总闸开启: got %v want %v", gotOn, wantOn)
		}
	}
}

func TestArmorEffectiveTriState(t *testing.T) {
	on := true
	off := false
	if (config.AgentConfig{}).ArmorEffective() {
		t.Fatal("默认应关闭")
	}
	if !(config.AgentConfig{HighAggressionMode: true}).ArmorEffective() {
		t.Fatal("总闸开启且未显式设置时应生效")
	}
	if (config.AgentConfig{HighAggressionMode: true, ArmorEnabled: &off}).ArmorEffective() {
		t.Fatal("显式关闭应覆盖总闸")
	}
	if !(config.AgentConfig{ArmorEnabled: &on}).ArmorEffective() {
		t.Fatal("显式开启应单独生效")
	}
}
