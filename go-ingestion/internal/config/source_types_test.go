package config

import (
	"strings"
	"testing"
)

// AllSourceTypes の全種別が validate() で「未対応の type」と弾かれないこと、
// 一覧外の type は弾かれることを保証する。
func TestAllSourceTypesAcceptedByValidate(t *testing.T) {
	for _, st := range AllSourceTypes() {
		d := DataSource{Name: "s", Type: st, Path: "p", DSN: "d", Query: "q"}
		if err := d.validate(); err != nil {
			t.Errorf("type %q: validate が失敗: %v", st, err)
		}
	}
	d := DataSource{Name: "s", Type: "bogus", Path: "p", DSN: "d", Query: "q"}
	if err := d.validate(); err == nil || !strings.Contains(err.Error(), "未対応の type") {
		t.Errorf("bogus: 未対応エラーを期待: %v", err)
	}
}
