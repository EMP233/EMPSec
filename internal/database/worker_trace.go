package database

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// WorkerTraceSummary is a lightweight summary of one recorded process_detail
// step. Full message/data are only returned by GetWorkerTrace.
type WorkerTraceSummary struct {
	ID             string `json:"id"`
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId"`
	EventType      string `json:"eventType"`
	EinoAgent      string `json:"einoAgent,omitempty"`
	EinoRole       string `json:"einoRole,omitempty"`
	ToolName       string `json:"toolName,omitempty"`
	Preview        string `json:"preview"`
	CreatedAt      string `json:"createdAt"`
}

// WorkerTraceDetail is the full record returned by GetWorkerTrace.
type WorkerTraceDetail struct {
	WorkerTraceSummary
	Message string `json:"message"`
	Data    string `json:"data"`
}

const workerTracePreviewRunes = 160

// SearchWorkerTraces searches process_details within one conversation by
// keyword over message + data. It deliberately avoids FTS and JSON1: a bounded
// LIKE scan over the composite (conversation_id, event_type, created_at) index
// plus a hard limit is enough for step-level reuse.
func (db *DB) SearchWorkerTraces(conversationID, query string, eventType string, limit int) ([]WorkerTraceSummary, error) {
	if db == nil {
		return []WorkerTraceSummary{}, nil
	}
	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return nil, fmt.Errorf("conversation id is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	query = strings.TrimSpace(query)
	eventType = strings.ToLower(strings.TrimSpace(eventType))

	sqlText := `
SELECT id, message_id, event_type, message, data, created_at
FROM process_details
WHERE conversation_id = ?`
	args := []interface{}{conversationID}
	if eventType != "" {
		sqlText += ` AND event_type = ?`
		args = append(args, eventType)
	}
	if query != "" {
		like := "%" + query + "%"
		sqlText += ` AND (message LIKE ? OR data LIKE ?)`
		args = append(args, like, like)
	}
	// Fetch a bounded superset so post-filtering by parsed fields still has data.
	sqlText += ` ORDER BY created_at DESC, rowid DESC LIMIT ?`
	args = append(args, limit*4)

	rows, err := db.Query(sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]WorkerTraceSummary, 0, limit)
	for rows.Next() {
		var id, messageID, ev, message, data, createdAt string
		if err := rows.Scan(&id, &messageID, &ev, &message, &data, &createdAt); err != nil {
			continue
		}
		sum := WorkerTraceSummary{
			ID:        id,
			MessageID: messageID,
			EventType: ev,
			Preview:   simplifyPreview(message),
			CreatedAt: createdAt,
		}
		enrichTraceSummary(&sum, data)
		out = append(out, sum)
		if len(out) >= limit {
			break
		}
	}
	return out, rows.Err()
}

// ListWorkerTraces returns the most recent steps in a conversation, optionally
// filtered by agent name. Used when the model wants to browse before searching.
func (db *DB) ListWorkerTraces(conversationID, einoAgent string, limit int) ([]WorkerTraceSummary, error) {
	if db == nil {
		return []WorkerTraceSummary{}, nil
	}
	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return nil, fmt.Errorf("conversation id is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	einoAgent = strings.TrimSpace(einoAgent)

	rows, err := db.Query(`
SELECT id, message_id, event_type, message, data, created_at
FROM process_details
WHERE conversation_id = ?
ORDER BY created_at DESC, rowid DESC
LIMIT ?`, conversationID, limit*4)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]WorkerTraceSummary, 0, limit)
	for rows.Next() {
		var id, messageID, ev, message, data, createdAt string
		if err := rows.Scan(&id, &messageID, &ev, &message, &data, &createdAt); err != nil {
			continue
		}
		sum := WorkerTraceSummary{
			ID:        id,
			MessageID: messageID,
			EventType: ev,
			Preview:   simplifyPreview(message),
			CreatedAt: createdAt,
		}
		enrichTraceSummary(&sum, data)
		if einoAgent != "" && !strings.EqualFold(sum.EinoAgent, einoAgent) {
			continue
		}
		out = append(out, sum)
		if len(out) >= limit {
			break
		}
	}
	return out, rows.Err()
}

// GetWorkerTrace returns the full message/data for a single step.
func (db *DB) GetWorkerTrace(conversationID, stepID string) (*WorkerTraceDetail, error) {
	if db == nil {
		return nil, nil
	}
	conversationID = strings.TrimSpace(conversationID)
	stepID = strings.TrimSpace(stepID)
	if conversationID == "" || stepID == "" {
		return nil, fmt.Errorf("conversation id and step id are required")
	}
	var id, messageID, ev, message, data, createdAt string
	err := db.QueryRow(`
SELECT id, message_id, event_type, message, data, created_at
FROM process_details
WHERE conversation_id = ? AND id = ?`, conversationID, stepID).
		Scan(&id, &messageID, &ev, &message, &data, &createdAt)
	if err != nil {
		return nil, err
	}
	sum := WorkerTraceSummary{
		ID: id, MessageID: messageID, EventType: ev,
		Preview: simplifyPreview(message), CreatedAt: createdAt,
	}
	enrichTraceSummary(&sum, data)
	return &WorkerTraceDetail{WorkerTraceSummary: sum, Message: message, Data: data}, nil
}

// enrichTraceSummary extracts agent/tool identity from the data JSON without
// assuming a fixed schema (different event types store different shapes).
func enrichTraceSummary(sum *WorkerTraceSummary, data string) {
	data = strings.TrimSpace(data)
	if data == "" {
		return
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		return
	}
	if v, ok := obj["einoAgent"].(string); ok {
		sum.EinoAgent = strings.TrimSpace(v)
	}
	if v, ok := obj["einoRole"].(string); ok {
		sum.EinoRole = strings.TrimSpace(v)
	}
	if v, ok := obj["toolName"].(string); ok {
		sum.ToolName = strings.TrimSpace(v)
	} else if v, ok := obj["tool_name"].(string); ok {
		sum.ToolName = strings.TrimSpace(v)
	}
	if sum.ToolName == "" {
		if name, ok := firstNestedString(obj, "tool", "name"); ok {
			sum.ToolName = name
		}
	}
}

func firstNestedString(obj map[string]interface{}, keys ...string) (string, bool) {
	cur := interface{}(obj)
	for _, k := range keys {
		m, ok := cur.(map[string]interface{})
		if !ok {
			return "", false
		}
		cur, ok = m[k]
		if !ok {
			return "", false
		}
	}
	if s, ok := cur.(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s), true
	}
	return "", false
}

func simplifyPreview(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	runes := []rune(s)
	if len(runes) > workerTracePreviewRunes {
		return string(runes[:workerTracePreviewRunes]) + "…"
	}
	return s
}

// SortWorkerTracesAscending returns summaries in chronological order for prompt
// rendering. Search intentionally returns newest-first; callers that want a
// timeline should sort before formatting.
func SortWorkerTracesAscending(rows []WorkerTraceSummary) {
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].CreatedAt == rows[j].CreatedAt {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].CreatedAt < rows[j].CreatedAt
	})
}
