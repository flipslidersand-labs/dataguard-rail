package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sources.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadCSVAndPostgres(t *testing.T) {
	p := writeTemp(t, `
sources:
  - name: products_csv
    type: csv
    path: ./data/products.csv
    schedule: "0 * * * *"
  - name: orders_db
    type: postgres
    dsn: "postgres://u:p@localhost/shop"
    query: "SELECT * FROM orders"
`)
	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Sources) != 2 {
		t.Fatalf("want 2 sources, got %d", len(cfg.Sources))
	}
	if cfg.Sources[0].Type != CSV || cfg.Sources[0].Path != "./data/products.csv" {
		t.Errorf("csv source mismatch: %+v", cfg.Sources[0])
	}
	if cfg.Sources[1].Type != Postgres || cfg.Sources[1].Query == "" {
		t.Errorf("postgres source mismatch: %+v", cfg.Sources[1])
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"empty":            "sources: []",
		"csv missing path": "sources:\n  - name: x\n    type: csv\n",
		"pg missing dsn":   "sources:\n  - name: x\n    type: postgres\n    query: q\n",
		"unknown type":     "sources:\n  - name: x\n    type: kafka\n",
		"no name":          "sources:\n  - type: csv\n    path: p\n",
		"name with colon":  "sources:\n  - name: \"a:b\"\n    type: csv\n    path: p\n",
		"bad schedule":     "sources:\n  - name: x\n    type: csv\n    path: p\n    schedule: \"not-a-cron\"\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(writeTemp(t, body)); err == nil {
				t.Errorf("expected error for %s", name)
			}
		})
	}
}

func TestLoadWarnsOnIrrelevantFields(t *testing.T) {
	cases := []struct {
		name, body, wantField string
	}{
		{"csv with dsn", "sources:\n  - name: x\n    type: csv\n    path: p\n    dsn: d\n", "dsn"},
		{"jsonl with query", "sources:\n  - name: x\n    type: jsonl\n    path: p\n    query: q\n", "query"},
		{"postgres with path", "sources:\n  - name: x\n    type: postgres\n    dsn: d\n    query: q\n    path: p\n", "path"},
		{"csv with query_timeout", "sources:\n  - name: x\n    type: csv\n    path: p\n    query_timeout: 5s\n", "query_timeout"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := Load(writeTemp(t, c.body))
			if err != nil {
				t.Fatalf("警告はエラーにしない: %v", err)
			}
			if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], c.wantField) || !strings.Contains(cfg.Warnings[0], `"x"`) {
				t.Errorf("警告 1 件 (%s) を期待: %v", c.wantField, cfg.Warnings)
			}
		})
	}
}

func TestLoadNoWarningsForValidCombinations(t *testing.T) {
	body := "sources:\n  - name: a\n    type: csv\n    path: p\n    schedule: \"0 * * * *\"\n" +
		"  - name: b\n    type: jsonl\n    path: p\n" +
		"  - name: c\n    type: postgres\n    dsn: d\n    query: q\n    query_timeout: 5s\n"
	cfg, err := Load(writeTemp(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Warnings) != 0 {
		t.Errorf("警告なしを期待: %v", cfg.Warnings)
	}
}

func TestLoadValidSchedule(t *testing.T) {
	// schedule が正しい cron 書式であれば Load が成功することを確認する。
	p := writeTemp(t, `
sources:
  - name: daily_csv
    type: csv
    path: ./data/daily.csv
    schedule: "0 0 * * *"
`)
	if _, err := Load(p); err != nil {
		t.Fatalf("valid schedule should not error: %v", err)
	}
}

func TestLoadEmptyScheduleOK(t *testing.T) {
	// schedule が未指定でも Load が成功することを確認する。
	p := writeTemp(t, `
sources:
  - name: no_sched
    type: csv
    path: ./data/file.csv
`)
	if _, err := Load(p); err != nil {
		t.Fatalf("empty schedule should not error: %v", err)
	}
}

func TestEffectiveQueryTimeoutDefault(t *testing.T) {
	d := &DataSource{}
	if got := d.EffectiveQueryTimeout(); got != DefaultQueryTimeout {
		t.Errorf("未設定時は DefaultQueryTimeout(%v) のはず: got %v", DefaultQueryTimeout, got)
	}
	if DefaultQueryTimeout != 30*time.Second {
		t.Errorf("DefaultQueryTimeout は 30s のはず: got %v", DefaultQueryTimeout)
	}
}

func TestEffectiveQueryTimeoutOverride(t *testing.T) {
	d := &DataSource{QueryTimeout: 10 * time.Second}
	if got := d.EffectiveQueryTimeout(); got != 10*time.Second {
		t.Errorf("want 10s, got %v", got)
	}
}

func TestEffectiveQueryTimeoutNegativeFallsBackToDefault(t *testing.T) {
	d := &DataSource{QueryTimeout: -5 * time.Second}
	if got := d.EffectiveQueryTimeout(); got != DefaultQueryTimeout {
		t.Errorf("負値は DefaultQueryTimeout にフォールバックするはず: got %v", got)
	}
}

func TestLoadMissingFile(t *testing.T) {
	const path = "/nonexistent/sources.yaml"
	_, err := Load(path)
	if err == nil {
		t.Fatal("存在しないパスでエラーが返るべき")
	}
	if !strings.Contains(err.Error(), "read config") {
		t.Errorf("エラーに %q が含まれるべき: %v", "read config", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("エラーにパス %q が含まれるべき: %v", path, err)
	}
}
