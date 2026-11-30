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
	Path         string        `yaml:"path"`          // csv 用
	DSN          string        `yaml:"dsn"`           // postgres 用
	Query        string        `yaml:"query"`         // postgres 用
	Schedule     string        `yaml:"schedule"`      // cron
	QueryTimeout time.Duration `yaml:"query_timeout"` // postgres クエリタイムアウト (デフォルト 30s)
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
	switch d.Type {
	case CSV, JSONL:
		if d.Path == "" {
			return fmt.Errorf("source %q: %s には path が必須です", d.Name, d.Type)
		}
	case Postgres:
		if d.DSN == "" || d.Query == "" {
			return fmt.Errorf("source %q: postgres には dsn と query が必須です", d.Name)
		}
	default:
		return fmt.Errorf("source %q: 未対応の type %q (csv|jsonl|postgres)", d.Name, d.Type)
	}
	if d.Schedule != "" {
		if _, err := cron.ParseStandard(d.Schedule); err != nil {
			return fmt.Errorf("source %q: schedule %q が不正な cron 書式です: %w", d.Name, d.Schedule, err)
		}
	}
	return nil
}
