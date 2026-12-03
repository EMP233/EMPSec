package database

import (
	"strings"
	"testing"
)

func TestEnrichTraceSummary(t *testing.T) {
	cases := []struct {
		name      string
		data      string
		wantAgent string
		wantRole  string
		wantTool  string
	}{
		{
			name:      "subagent tool_call with snake_case tool",
			data:      `{"einoAgent":"scanner","einoRole":"sub","tool_name":"nmap","args":{}}`,
			wantAgent: "scanner", wantRole: "sub", wantTool: "nmap",
		},
		{
			name:      "nested tool name",
			data:      `{"tool":{"name":"curl"},"einoAgent":"recon"}`,
			wantAgent: "recon", wantTool: "curl",
		},
		{
			name: "non-JSON data tolerated",
			data: `plain text`,
		},
		{
			name: "empty data tolerated",
			data: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sum := WorkerTraceSummary{}
			enrichTraceSummary(&sum, c.data)
			if sum.EinoAgent != c.wantAgent || sum.EinoRole != c.wantRole || sum.ToolName != c.wantTool {
				t.Fatalf("got agent=%q role=%q tool=%q, want %q %q %q",
					sum.EinoAgent, sum.EinoRole, sum.ToolName, c.wantAgent, c.wantRole, c.wantTool)
			}
		})
	}
}

func TestSimplifyPreview(t *testing.T) {
	got := simplifyPreview("  line one\nline two  ")
	if got != "line one line two" {
		t.Fatalf("preview = %q", got)
	}
	long := strings.Repeat("字", 300)
	preview := simplifyPreview(long)
	if len([]rune(preview)) > 161 {
		t.Fatalf("preview too long: %d", len([]rune(preview)))
	}
}
