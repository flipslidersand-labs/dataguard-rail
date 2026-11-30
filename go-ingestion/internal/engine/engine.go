// Package engine は Rust の dataguard-engine 呼び出しの共通 interface だけを定義する。
// トランスポート実装は子パッケージに分かれている (ADR-003「exec-first, gRPC-later」)。
//   - engine/execrunner: サブプロセス exec 実装 (os/exec のみに依存)
//   - engine/grpcclient: gRPC クライアント実装
//
// このパッケージは gRPC にも os/exec にも依存しない。
package engine

import (
	"context"
	"encoding/json"

	"github.com/flipslidersand-labs/dataguard-rail/internal/model"
)

// Checker は CSV をルールで検査して violation を返す。
type Checker interface {
	Check(ctx context.Context, inputCSV, rulesPath string) ([]model.Violation, error)
}

// Analyzer は SQL ファイルを解析して lineage JSON を返す。
type Analyzer interface {
	Analyze(ctx context.Context, sqlPath string) (json.RawMessage, error)
}

// Runner は exec 版・gRPC 版の両実装が満たす共通 interface。
type Runner interface {
	Checker
	Analyzer
}
