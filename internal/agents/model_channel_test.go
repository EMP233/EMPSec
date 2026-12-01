package agents

import (
	"strings"
	"testing"
)

const markdownAgentWithChannel = `---
id: demo
name: 示例子代理
description: 用于验证模型通道字段的子代理
tools: []
max_iterations: 0
model_channel: cheap-channel
---

你是示例子代理。
`

// 角色卡声明 model_channel 时必须能解析，并在写回文件时保留。
func TestModelChannelParsedAndPreserved(t *testing.T) {
	sub, err := ParseMarkdownSubAgent("demo.md", markdownAgentWithChannel)
	if err != nil {
		t.Fatal(err)
	}
	if sub.ModelChannel != "cheap-channel" {
		t.Fatalf("ModelChannel = %q, want cheap-channel", sub.ModelChannel)
	}
	built, err := BuildMarkdownFile(sub)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(built), "model_channel: cheap-channel") {
		t.Fatalf("BuildMarkdownFile dropped model_channel:\n%s", built)
	}
}

// 不声明该字段时必须为空，且不写入 front matter（向后兼容）。
func TestModelChannelOmittedWhenEmpty(t *testing.T) {
	raw := strings.Replace(markdownAgentWithChannel, "model_channel: cheap-channel\n", "", 1)
	sub, err := ParseMarkdownSubAgent("demo.md", raw)
	if err != nil {
		t.Fatal(err)
	}
	if sub.ModelChannel != "" {
		t.Fatalf("ModelChannel = %q, want empty", sub.ModelChannel)
	}
	built, err := BuildMarkdownFile(sub)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(built), "model_channel") {
		t.Fatalf("omitempty failed, empty field was written:\n%s", built)
	}
}
