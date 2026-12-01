package multiagent

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

func newGracefulShutdownTestState() *adk.TypedChatModelAgentState[*schema.AgenticMessage] {
	return &adk.TypedChatModelAgentState[*schema.AgenticMessage]{
		Messages: []*schema.AgenticMessage{
			{
				Role: schema.AgenticRoleTypeUser,
				ContentBlocks: []*schema.ContentBlock{
					schema.NewContentBlock(&schema.UserInputText{Text: "start"}),
				},
			},
		},
		ToolInfos: []*schema.ToolInfo{{Name: "execute"}},
	}
}

func gracefulWrapupText(msg *schema.AgenticMessage) string {
	if msg == nil {
		return ""
	}
	var b strings.Builder
	for _, block := range msg.ContentBlocks {
		if block != nil && block.UserInputText != nil {
			b.WriteString(block.UserInputText.Text)
		}
	}
	return b.String()
}

// leadN=0 时中间件必须完全不介入：不计数、不改 messages、不动工具列表。
func TestAgenticGracefulShutdown_DisabledByZeroLead(t *testing.T) {
	m := newAgenticGracefulShutdownMiddleware(nil, "test", 10, 0)
	if _, _, err := m.BeforeAgent(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	state := newGracefulShutdownTestState()
	_, got, err := m.BeforeModelRewriteState(context.Background(), state, &adk.TypedModelContext[*schema.AgenticMessage]{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("disabled middleware changed messages: %d", len(got.Messages))
	}
	if len(got.ToolInfos) != 1 {
		t.Fatalf("disabled middleware changed tool infos: %d", len(got.ToolInfos))
	}
}

// 阈值到达时只注入一次，附带收尾引导且隐藏工具；之后不再重复注入。
func TestAgenticGracefulShutdown_InjectsOnceAtThreshold(t *testing.T) {
	m := newAgenticGracefulShutdownMiddleware(nil, "test", 10, 3)
	if _, _, err := m.BeforeAgent(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	mc := &adk.TypedModelContext[*schema.AgenticMessage]{}
	state := newGracefulShutdownTestState()
	for i := 1; i <= 8; i++ {
		var err error
		_, state, err = m.BeforeModelRewriteState(context.Background(), state, mc)
		if err != nil {
			t.Fatal(err)
		}
		if i <= 6 && len(state.Messages) != 1 {
			t.Fatalf("call %d injected too early", i)
		}
	}
	if len(state.Messages) != 2 {
		t.Fatalf("expected exactly one wrapup message, got %d", len(state.Messages))
	}
	last := state.Messages[1]
	if last.Role != schema.AgenticRoleTypeUser {
		t.Fatalf("wrapup message role = %s", last.Role)
	}
	text := gracefulWrapupText(last)
	for _, want := range []string{"已确认事实", "阶段性结论", "未完成清单", "建议下一步"} {
		if !strings.Contains(text, want) {
			t.Fatalf("wrapup instruction missing section %q", want)
		}
	}
	if len(state.ToolInfos) != 0 || len(state.DeferredToolInfos) != 0 {
		t.Fatalf("tools should be hidden after wrapup")
	}
}

// BeforeAgent 必须按 run 重置计数，新一轮仍从阈值之后才注入。
func TestAgenticGracefulShutdown_ResetsPerRun(t *testing.T) {
	m := newAgenticGracefulShutdownMiddleware(nil, "test", 10, 2)
	mc := &adk.TypedModelContext[*schema.AgenticMessage]{}

	if _, _, err := m.BeforeAgent(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	state := newGracefulShutdownTestState()
	for i := 1; i <= 9; i++ {
		_, state, _ = m.BeforeModelRewriteState(context.Background(), state, mc)
	}
	if len(state.Messages) != 2 {
		t.Fatalf("first run should inject once, got %d", len(state.Messages))
	}

	if _, _, err := m.BeforeAgent(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	state2 := newGracefulShutdownTestState()
	for i := 1; i <= 7; i++ {
		_, state2, _ = m.BeforeModelRewriteState(context.Background(), state2, mc)
	}
	if len(state2.Messages) != 1 {
		t.Fatalf("second run injected too early: %d", len(state2.Messages))
	}
	_, state2, _ = m.BeforeModelRewriteState(context.Background(), state2, mc)
	if len(state2.Messages) != 2 {
		t.Fatalf("second run should inject at call 8, got %d", len(state2.Messages))
	}
}
