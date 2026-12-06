// Package config は sources.yaml から DataSource 定義を読み込む。
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"gopkg.in/yaml.v3"
)

// SourceType はデータソースの種別。
type SourceType string

const (
	// CSV はローカル CSV ファイルソース。
	CSV SourceType = "csv"
	// JSONL はローカル JSON Lines ファイルソース (1行1オブジェクト)。
	JSONL SourceType = "jsonl"
	// Postgres は PostgreSQL クエリソース。
	Postgres SourceType = "postgres"
)

// AllSourceTypes は対応している全 SourceType を返す。種別を追加するときは
// ここにも追加すること (pipeline 側のローダ登録との一致がテストで検証される)。
func AllSourceTypes() []SourceType {
	return []SourceType{CSV, JSONL, Postgres}
}

// DefaultQueryTimeout は QueryTimeout 未指定時のデフォルト値。
const DefaultQueryTimeout = 30 * time.Second

// DataSource は 1 つの取込み元定義 (data-model.md の DataSource)。
type DataSource struct {
	Name         string        `yaml:"name"`
	Type         SourceType    `yaml:"type"`
	Path         string        `yaml:"path"`          // csv/jsonl 用
	DSN          string        `yaml:"dsn"`           // postgres 用
	Query        string        `yaml:"query"`         // postgres 用
	Schedule     string        `yaml:"schedule"`      // cron
	QueryTimeout time.Duration `yaml:"query_timeout"` // postgres クエリタイムアウト (デフォルト 30s)
}

// fieldSpec は種別ごとの有効フィールド (yaml キー名)。Required は必須、Optional は任意。
type fieldSpec struct {
	Required []string
	Optional []string
}

// sourceFields は種別ごとに有効なフィールドの表。validate() の必須検証と
// 無関係フィールドの警告はこの表を参照する。種別を追加するときはここにも追加すること。
var sourceFields = map[SourceType]fieldSpec{
	CSV:      {Required: []string{"path"}},
	JSONL:    {Required: []string{"path"}},
	Postgres: {Required: []string{"dsn", "query"}, Optional: []string{"query_timeout"}},
}

// fieldSet は種別依存フィールドのうち指定済みのものを yaml キー名で返す。
func (d *DataSource) fieldSet() map[string]bool {
	return map[string]bool{
		"path":          d.Path != "",
		"dsn":           d.DSN != "",
		"query":         d.Query != "",
		"query_timeout": d.QueryTimeout != 0,
	}
}

// fieldOrder は警告メッセージの順序を安定させるためのキー順。
var fieldOrder = []string{"path", "dsn", "query", "query_timeout"}

// warnings は種別に無関係なのに指定されているフィールドの警告を返す。
// 既存 sources.yaml を壊さないためエラーにはしない。未対応の type は空を返す。
func (d *DataSource) warnings() []string {
	spec, ok := sourceFields[d.Type]
	if !ok {
		return nil
	}
	valid := map[string]bool{}
	for _, f := range spec.Required {
		valid[f] = true
	}
	for _, f := range spec.Optional {
		valid[f] = true
	}
	set := d.fieldSet()
	var out []string
	for _, f := range fieldOrder {
		if set[f] && !valid[f] {
			out = append(out, fmt.Sprintf("source %q: type %s では %s は使われません (無視されます)", d.Name, d.Type, f))
		}
	}
	return out
}

// EffectiveQueryTimeout は設定値、未設定なら DefaultQueryTimeout を返す。
func (d *DataSource) EffectiveQueryTimeout() time.Duration {
	if d.QueryTimeout > 0 {
		return d.QueryTimeout
	}
	return DefaultQueryTimeout
}

// Config は sources.yaml のトップレベル。
type Config struct {
	Sources []DataSource `yaml:"sources"`
	// Warnings は Load 時の非致命的な指摘 (種別に無関係なフィールド等)。呼び出し側がログ出力する。
	Warnings []string `yaml:"-"`
}

// Load は sources.yaml を読み込み、検証済みの Config を返す。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}

	if len(cfg.Sources) == 0 {
		return nil, fmt.Errorf("config %q: sources が空です", path)
	}
	for i := range cfg.Sources {
		if err := cfg.Sources[i].validate(); err != nil {
			return nil, err
		}
		cfg.Warnings = append(cfg.Warnings, cfg.Sources[i].warnings()...)
	}
	return &cfg, nil
}

// validate は DataSource の必須フィールドを種別ごとに検証する。
func (d *DataSource) validate() error {
	if d.Name == "" {
		return fmt.Errorf("source: name が必須です")
	}
	// name は BadgerDB キー violation:<table>:<id> の table になるため ':' は禁止。
	if strings.Contains(d.Name, ":") {
		return fmt.Errorf("source %q: name に ':' は使えません", d.Name)
	}
	spec, ok := sourceFields[d.Type]
	if !ok {
		return fmt.Errorf("source %q: 未対応の type %q (csv|jsonl|postgres)", d.Name, d.Type)
	}
	set := d.fieldSet()
	var missing []string
	for _, f := range spec.Required {
		if !set[f] {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("source %q: %s には %s が必須です", d.Name, d.Type, strings.Join(missing, " と "))
	}
	if d.Schedule != "" {
		if _, err := cron.ParseStandard(d.Schedule); err != nil {
			return fmt.Errorf("source %q: schedule %q が不正な cron 書式です: %w", d.Name, d.Schedule, err)
		}
	}
	return nil
}
