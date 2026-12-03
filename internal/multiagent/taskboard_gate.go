package multiagent

import (
	"fmt"
	"regexp"
	"strings"

	"empsec/internal/config"
	"empsec/internal/database"
)

// taskFactRefPattern matches the lightweight fact dependency convention embedded
// in a plantask description, e.g. "需要 fact:admin_credential 才能继续".
var taskFactRefPattern = regexp.MustCompile(`(?i)\bfact:\s*([A-Za-z0-9_.:-]+)`)

// TaskboardGateEnabled reports whether the ready-list prompt injection is on.
// Anything other than an explicit "off" enables it (prompt is the default).
func TaskboardGateEnabled(ma *config.MultiAgentConfig) bool {
	if ma == nil {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(ma.TaskboardGateControls), "off")
}

// buildTaskboardReadyLines splits tasks into ready/waiting lists. Pure logic with
// no DB access so it can be unit-tested without CGO.
//
// hasProject tells whether a project blackboard is bound:
//   - bound: even an empty confirmed set means every fact:<key> dependency is
//     unresolved, so those tasks must stay waiting (otherwise an empty
//     blackboard would make every gated task look ready).
//   - unbound: there is no blackboard to verify against, so fact refs are
//     skipped (guidance, never a hard gate).
func buildTaskboardReadyLines(tasks []database.ConversationPlanTask, confirmed map[string]bool, hasProject bool) (ready, waiting []string) {
	byID := make(map[string]database.ConversationPlanTask, len(tasks))
	for _, t := range tasks {
		byID[strings.TrimSpace(t.ID)] = t
	}
	statusOf := func(id string) string {
		if t, ok := byID[strings.TrimSpace(id)]; ok {
			return strings.ToLower(strings.TrimSpace(t.Status))
		}
		return ""
	}

	ready = make([]string, 0, len(tasks))
	waiting = make([]string, 0, len(tasks))
	for _, t := range tasks {
		status := strings.ToLower(strings.TrimSpace(t.Status))
		if status == "completed" || status == "deleted" || status == "cancelled" {
			continue
		}
		reasons := make([]string, 0, 2)
		for _, dep := range t.BlockedBy {
			s := statusOf(dep)
			if s != "completed" && s != "done" {
				reasons = append(reasons, fmt.Sprintf("前置任务 %s 未完成", strings.TrimSpace(dep)))
			}
		}
		if hasProject {
			for _, m := range taskFactRefPattern.FindAllStringSubmatch(t.Description, -1) {
				key := strings.TrimSpace(m[1])
				if !confirmed[key] {
					reasons = append(reasons, fmt.Sprintf("依赖事实 fact:%s 未确认", key))
				}
			}
		}
		line := fmt.Sprintf("- %s（%s）", strings.TrimSpace(t.Subject), strings.TrimSpace(t.ID))
		if len(reasons) == 0 {
			ready = append(ready, line)
		} else {
			waiting = append(waiting, line+"："+strings.Join(reasons, "；"))
		}
	}
	return ready, waiting
}

// BuildTaskboardReadyBlock builds a short prompt block listing tasks that are
// ready to delegate. A task is ready when its status is pending/in_progress and
// all blockedBy predecessors are completed and all fact:<key> references point
// to confirmed project facts (when a project is configured).
//
// This is guidance only: it never mutates the Eino plantask board.
func BuildTaskboardReadyBlock(db *database.DB, conversationID, projectID string) (string, error) {
	if db == nil || strings.TrimSpace(conversationID) == "" {
		return "", nil
	}
	tasks, err := db.ListConversationPlanTasks(conversationID)
	if err != nil || len(tasks) == 0 {
		return "", err
	}

	confirmed := make(map[string]bool)
	hasProject := strings.TrimSpace(projectID) != ""
	if hasProject {
		if facts, ferr := db.ListProjectFactsForIndex(projectID, false); ferr == nil {
			for _, f := range facts {
				if strings.EqualFold(strings.TrimSpace(f.Confidence), "confirmed") {
					confirmed[strings.TrimSpace(f.FactKey)] = true
				}
			}
		}
	}

	ready, waiting := buildTaskboardReadyLines(tasks, confirmed, hasProject)
	if len(ready) == 0 && len(waiting) == 0 {
		return "", nil
	}

	var b strings.Builder
	b.WriteString("\n\n## 任务板就绪状态（引导，非强制）\n")
	if len(ready) > 0 {
		b.WriteString("当前可委派（ready）：\n")
		b.WriteString(strings.Join(ready, "\n"))
		b.WriteString("\n")
	}
	if len(waiting) > 0 {
		b.WriteString("尚未就绪（不要现在派发）：\n")
		b.WriteString(strings.Join(waiting, "\n"))
		b.WriteString("\n")
	}
	b.WriteString("只委派 ready 步骤。完成一步后先用 TaskUpdate 标记完成，并在有结论时用 upsert_project_fact 落事实，让后续步骤自动就绪。\n")
	b.WriteString("协作复用：派单前可用 search_subagent_traces 搜索当前对话内其他代理的执行过程（含未写成 Fact 的观察），命中后用 get_subagent_trace 取原文；确认的结论用 upsert_project_fact 升级为事实，避免重复探测。")
	return b.String(), nil
}
