package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/flipslidersand-labs/dataguard-rail/internal/config"
)

// config の種別一覧と pipeline のローダ登録が完全に一致することを保証する。
// 種別を片方にだけ追加するとこのテストが落ちる。
func TestLoadersMatchAllSourceTypes(t *testing.T) {
	all := config.AllSourceTypes()
	seen := map[config.SourceType]bool{}
	for _, st := range all {
		seen[st] = true
		if _, ok := loaders[st]; !ok {
			t.Errorf("source type %q は config にあるが pipeline の loaders に未登録", st)
		}
	}
	for st := range loaders {
		if !seen[st] {
			t.Errorf("source type %q は pipeline の loaders にあるが config.AllSourceTypes に無い", st)
		}
	}
}

func TestDefaultLoaderUnknownType(t *testing.T) {
	_, err := DefaultLoader{}.Load(context.Background(), config.DataSource{Type: "bogus"})
	if err == nil || !strings.Contains(err.Error(), `未対応の source type "bogus"`) {
		t.Fatalf("unexpected err: %v", err)
	}
}
