package projectprompt

import (
	"strings"
	"testing"
)

func TestSeverityGuidanceAnchors(t *testing.T) {
	mustContain := []string{
		"critical / high / medium / low / info",
		"对号入座",
		"命中多条取最高",
		"vulnerability-severity-standard",
		"不记漏洞",
		"upsert_project_fact",
		"才记 `info`",
		"缺哪一环",
	}
	for _, frag := range mustContain {
		if !strings.Contains(SeverityGuidance, frag) {
			t.Errorf("SeverityGuidance 缺少锚点: %q", frag)
		}
	}
}

func TestBlackboardSectionsCarrySeverityGuidance(t *testing.T) {
	for name, sec := range map[string]string{
		"builtin":  FactRecordingBlackboardSection(false),
		"markdown": FactRecordingBlackboardSectionMarkdown(false),
	} {
		if !strings.Contains(sec, SeverityGuidance) {
			t.Errorf("%s 黑板段落未注入 SeverityGuidance", name)
		}
		if !strings.Contains(sec, "vulnerability-severity-standard") {
			t.Errorf("%s 黑板段落未指向定级 skill", name)
		}
	}
}
