package poc

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func buildTestDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "poc.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()
	ddl := `
	CREATE TABLE poc (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL, title TEXT NOT NULL, kind TEXT, category TEXT, cve TEXT,
		component TEXT, versions TEXT, severity TEXT, language TEXT, source TEXT, source_url TEXT,
		description TEXT, usage TEXT, content TEXT, path TEXT,
		verified INTEGER DEFAULT 0, verified_note TEXT, hit_count INTEGER DEFAULT 0, used_on TEXT,
		engagement_id TEXT, engagement_name TEXT, asset_target TEXT, found_by_agent TEXT,
		tags TEXT, created_by TEXT, created_at TEXT, updated_at TEXT, UNIQUE(code)
	);`
	if _, err := db.Exec(ddl); err != nil {
		t.Fatalf("ddl: %v", err)
	}
	rows := []struct {
		code, title, kind, category, cve, component, severity, content string
		verified, hit                                                   int
	}{
		{"weblogic-cve-2020-14882", "WebLogic 未授权 RCE CVE-2020-14882", "exp", "rce", "CVE-2020-14882", "WebLogic", "critical", "POST /console/css/...", 1, 3},
		{"shiro-550", "Shiro RememberMe 反序列化", "poc", "deserialization", "CVE-2016-4437", "Shiro", "high", "rememberMe=...", 1, 1},
		{"nginx-alias", "nginx alias off-by-slash 路径穿越", "methodology", "path-traversal", "", "nginx", "medium", "GET /x../", 1, 0},
		{"fofa-recon", "FOFA 资产测绘脚本", "script", "recon", "", "fofa", "", "python fofa.py", 0, 0},
		{"ssrf-internal", "SSRF 打内网 metadata", "poc", "ssrf", "", "cloud metadata", "high", "GET http://169.254.169.254/", 1, 2},
	}
	for _, r := range rows {
		if _, err := db.Exec(`INSERT INTO poc
			(code,title,kind,category,cve,component,versions,severity,language,source,source_url,description,usage,content,path,verified,verified_note,hit_count,tags)
			VALUES (?,?,?,?,?,?,'','','markdown','manual','','desc','usage',?,'',?, '', ?, '')`,
			r.code, r.title, r.kind, r.category, r.cve, r.component, r.content, r.verified, r.hit); err != nil {
			t.Fatalf("insert %s: %v", r.code, err)
		}
	}
	return path
}

func TestSearchAndGet(t *testing.T) {
	st, err := Open(buildTestDB(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	if st.Total() != 5 {
		t.Fatalf("Total = %d, want 5", st.Total())
	}

	items, total := st.Search("weblogic", Filter{}, 20, 0)
	if total != 1 || len(items) != 1 || items[0].Code != "weblogic-cve-2020-14882" {
		t.Fatalf("search weblogic: total=%d items=%#v", total, items)
	}

	items, total = st.Search("cve-2016-4437", Filter{}, 20, 0)
	if total != 1 || items[0].Code != "shiro-550" {
		t.Fatalf("search by cve: total=%d items=%#v", total, items)
	}

	items, total = st.Search("", Filter{Kind: "poc"}, 20, 0)
	if total != 2 {
		t.Fatalf("filter kind=poc: total=%d, want 2, items=%#v", total, items)
	}

	items, total = st.Search("", Filter{Category: "rce"}, 20, 0)
	if total != 1 || items[0].Code != "weblogic-cve-2020-14882" {
		t.Fatalf("filter category=rce: total=%d items=%#v", total, items)
	}

	items, total = st.Search("", Filter{VerifiedOnly: true}, 20, 0)
	if total != 4 {
		t.Fatalf("verified only: total=%d, want 4", total)
	}

	items, total = st.Search("不存在的关键词xyz", Filter{}, 20, 0)
	if total != 0 || len(items) != 0 {
		t.Fatalf("no match: total=%d items=%#v", total, items)
	}

	// 多关键词 AND
	items, total = st.Search("shiro 反序列化", Filter{}, 20, 0)
	if total != 1 || items[0].Code != "shiro-550" {
		t.Fatalf("multi-term: total=%d items=%#v", total, items)
	}

	detail, err := st.Get(items[0].ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if detail.Content == "" || detail.Title == "" {
		t.Fatalf("detail empty: %#v", detail)
	}

	if _, err := st.Get(99999); err == nil {
		t.Fatalf("expected error for missing id")
	}
}

func TestStats(t *testing.T) {
	st, err := Open(buildTestDB(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	s := st.Stats()
	if !s.Enabled || s.Total != 5 || s.Verified != 4 {
		t.Fatalf("stats = %#v", s)
	}
	if len(s.Categories) == 0 || s.Categories[0].Category == "" {
		t.Fatalf("categories empty: %#v", s.Categories)
	}
}

func TestOpenMissingReturnsDisabled(t *testing.T) {
	if _, err := Open(""); err != ErrDisabled {
		t.Fatalf("err = %v, want ErrDisabled", err)
	}
	if _, err := Open(filepath.Join(t.TempDir(), "nope.db")); err == nil {
		t.Fatalf("expected error for missing file")
	}
}
