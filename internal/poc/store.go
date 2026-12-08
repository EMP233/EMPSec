// Package poc 提供本地 POC 知识库的只读检索。
// 数据源为 ARTEX 0.4.8 的 knowledge.db（poc 表），启动时把元数据加载进内存做中文子串匹配，
// 正文按需从库中读取。库缺失时视为未启用，接口返回 enabled=false，不影响主流程。
package poc

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// ErrDisabled 表示本地 POC 库未启用或文件不存在。
var ErrDisabled = errors.New("本地 POC 知识库未启用")

// Filter 检索过滤条件。
type Filter struct {
	Category     string
	Severity     string
	Kind         string
	Language     string
	VerifiedOnly bool
}

// Meta 内存索引条目（不含正文）。
type Meta struct {
	ID        int64
	Code      string
	Title     string
	Kind      string
	Category  string
	CVE       string
	Component string
	Versions  string
	Severity  string
	Language  string
	Verified  bool
	HitCount  int
	haystack  string
}

// Summary 检索结果条目。
type Summary struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	Category  string `json:"category"`
	CVE       string `json:"cve,omitempty"`
	Component string `json:"component,omitempty"`
	Versions  string `json:"versions,omitempty"`
	Severity  string `json:"severity,omitempty"`
	Language  string `json:"language,omitempty"`
	Verified  bool   `json:"verified"`
	HitCount  int    `json:"hit_count"`
	Score     int    `json:"score"`
}

// Detail 单条详情（含正文）。
type Detail struct {
	Summary
	Description  string `json:"description,omitempty"`
	Usage        string `json:"usage,omitempty"`
	Content      string `json:"content,omitempty"`
	Path         string `json:"path,omitempty"`
	SourceURL    string `json:"source_url,omitempty"`
	VerifiedNote string `json:"verified_note,omitempty"`
	Tags         string `json:"tags,omitempty"`
	Truncated    bool   `json:"content_truncated,omitempty"`
}

// CategoryCount 类目统计。
type CategoryCount struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// Stats 库概览。
type Stats struct {
	Enabled        bool            `json:"enabled"`
	Total          int             `json:"total"`
	Verified       int             `json:"verified"`
	Categories     []CategoryCount `json:"categories"`
	HasContent     int             `json:"has_content"`
	SourcePath     string          `json:"source_path,omitempty"`
	IndexLoadError string          `json:"index_error,omitempty"`
}

const detailContentMaxRunes = 24000

// Store 是本地 POC 库的只读句柄。
type Store struct {
	db    *sql.DB
	metas []Meta
	path  string
}

// Open 只读打开 POC 库并把元数据载入内存。path 不存在时返回 ErrDisabled。
func Open(path string) (*Store, error) {
	p := strings.TrimSpace(path)
	if p == "" {
		return nil, ErrDisabled
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	dsn := "file:" + filepath.ToSlash(abs) + "?mode=ro"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 POC 库失败: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)

	metas, err := loadMetas(db)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, metas: metas, path: abs}, nil
}

// Close 释放句柄。
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path 返回库路径。
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// Total 返回条目数。
func (s *Store) Total() int {
	if s == nil {
		return 0
	}
	return len(s.metas)
}

func loadMetas(db *sql.DB) ([]Meta, error) {
	rows, err := db.Query(`
		SELECT id, COALESCE(code,''), COALESCE(title,''), COALESCE(kind,''), COALESCE(category,''),
		       COALESCE(cve,''), COALESCE(component,''), COALESCE(versions,''), COALESCE(severity,''),
		       COALESCE(language,''), COALESCE(verified,0), COALESCE(hit_count,0)
		FROM poc`)
	if err != nil {
		return nil, fmt.Errorf("读取 POC 索引失败: %w", err)
	}
	defer rows.Close()

	metas := make([]Meta, 0, 10000)
	for rows.Next() {
		var m Meta
		var verified int
		if err := rows.Scan(&m.ID, &m.Code, &m.Title, &m.Kind, &m.Category, &m.CVE, &m.Component,
			&m.Versions, &m.Severity, &m.Language, &verified, &m.HitCount); err != nil {
			continue
		}
		m.Verified = verified != 0
		m.haystack = strings.ToLower(strings.Join([]string{
			m.Code, m.Title, m.Kind, m.Category, m.CVE, m.Component, m.Versions, m.Severity, m.Language,
		}, " "))
		metas = append(metas, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历 POC 索引失败: %w", err)
	}
	return metas, nil
}

// Search 按关键词与过滤条件检索，返回当前页结果与总命中数。
func (s *Store) Search(q string, f Filter, limit, offset int) ([]Summary, int) {
	if s == nil || len(s.metas) == 0 {
		return []Summary{}, 0
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	terms := splitTerms(q)
	cat := strings.ToLower(strings.TrimSpace(f.Category))
	sev := strings.ToLower(strings.TrimSpace(f.Severity))
	kind := strings.ToLower(strings.TrimSpace(f.Kind))
	lang := strings.ToLower(strings.TrimSpace(f.Language))

	matched := make([]Summary, 0, 64)
	for i := range s.metas {
		m := &s.metas[i]
		if f.VerifiedOnly && !m.Verified {
			continue
		}
		if cat != "" && strings.ToLower(m.Category) != cat {
			continue
		}
		if sev != "" && strings.ToLower(m.Severity) != sev {
			continue
		}
		if kind != "" && strings.ToLower(m.Kind) != kind {
			continue
		}
		if lang != "" && strings.ToLower(m.Language) != lang {
			continue
		}
		score, ok := matchScore(m, terms)
		if !ok {
			continue
		}
		matched = append(matched, Summary{
			ID: m.ID, Code: m.Code, Title: m.Title, Kind: m.Kind, Category: m.Category,
			CVE: m.CVE, Component: m.Component, Versions: m.Versions, Severity: m.Severity,
			Language: m.Language, Verified: m.Verified, HitCount: m.HitCount, Score: score,
		})
	}

	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].Score != matched[j].Score {
			return matched[i].Score > matched[j].Score
		}
		if matched[i].Verified != matched[j].Verified {
			return matched[i].Verified
		}
		if matched[i].HitCount != matched[j].HitCount {
			return matched[i].HitCount > matched[j].HitCount
		}
		return matched[i].ID > matched[j].ID
	})

	total := len(matched)
	if offset >= total {
		return []Summary{}, total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total
}

// matchScore 计算匹配分：所有关键词都必须命中，标题/组件/CVE 命中加权。
func matchScore(m *Meta, terms []string) (int, bool) {
	if len(terms) == 0 {
		score := 0
		if m.Verified {
			score += 3
		}
		score += clampHitCount(m.HitCount)
		return score, true
	}
	title := strings.ToLower(m.Title)
	component := strings.ToLower(m.Component)
	cve := strings.ToLower(m.CVE)

	score := 0
	for _, t := range terms {
		if !strings.Contains(m.haystack, t) {
			return 0, false
		}
		if strings.Contains(title, t) {
			score += 12
		}
		if component != "" && strings.Contains(component, t) {
			score += 6
		}
		if cve != "" && strings.Contains(cve, t) {
			score += 20
		}
		score += 1
	}
	if m.Verified {
		score += 3
	}
	score += clampHitCount(m.HitCount)
	return score, true
}

func clampHitCount(n int) int {
	if n <= 0 {
		return 0
	}
	if n > 5 {
		return 5
	}
	return n
}

func splitTerms(q string) []string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(q)))
	out := make([]string, 0, len(fields))
	seen := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	return out
}

// Get 按 ID 读取单条详情（正文超长时截断并标记）。
func (s *Store) Get(id int64) (*Detail, error) {
	if s == nil || s.db == nil {
		return nil, ErrDisabled
	}
	var (
		d        Detail
		verified int
	)
	err := s.db.QueryRow(`
		SELECT id, COALESCE(code,''), COALESCE(title,''), COALESCE(kind,''), COALESCE(category,''),
		       COALESCE(cve,''), COALESCE(component,''), COALESCE(versions,''), COALESCE(severity,''),
		       COALESCE(language,''), COALESCE(verified,0), COALESCE(hit_count,0),
		       COALESCE(description,''), COALESCE(usage,''), COALESCE(content,''),
		       COALESCE(path,''), COALESCE(source_url,''), COALESCE(verified_note,''), COALESCE(tags,'')
		FROM poc WHERE id = ?`, id,
	).Scan(&d.ID, &d.Code, &d.Title, &d.Kind, &d.Category, &d.CVE, &d.Component, &d.Versions,
		&d.Severity, &d.Language, &verified, &d.HitCount,
		&d.Description, &d.Usage, &d.Content, &d.Path, &d.SourceURL, &d.VerifiedNote, &d.Tags)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("POC 不存在")
		}
		return nil, fmt.Errorf("读取 POC 详情失败: %w", err)
	}
	d.Verified = verified != 0
	if runes := []rune(d.Content); len(runes) > detailContentMaxRunes {
		d.Content = string(runes[:detailContentMaxRunes]) + "\n…（已截断）"
		d.Truncated = true
	}
	return &d, nil
}

// Stats 返回概览（类目分布、验证比例）。
func (s *Store) Stats() Stats {
	if s == nil {
		return Stats{Enabled: false}
	}
	st := Stats{Enabled: true, Total: len(s.metas), SourcePath: s.path}
	catCount := make(map[string]int, 32)
	for i := range s.metas {
		if s.metas[i].Verified {
			st.Verified++
		}
		if c := strings.TrimSpace(s.metas[i].Category); c != "" {
			catCount[c]++
		}
	}
	st.Categories = make([]CategoryCount, 0, len(catCount))
	for c, n := range catCount {
		st.Categories = append(st.Categories, CategoryCount{Category: c, Count: n})
	}
	sort.Slice(st.Categories, func(i, j int) bool {
		if st.Categories[i].Count != st.Categories[j].Count {
			return st.Categories[i].Count > st.Categories[j].Count
		}
		return st.Categories[i].Category < st.Categories[j].Category
	})
	return st
}
