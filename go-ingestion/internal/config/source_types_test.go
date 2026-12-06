package config

import (
	"strings"
	"testing"
)

// validDataSource は種別ごとの有効フィールドだけを埋めた DataSource を返す。
func validDataSource(st SourceType) DataSource {
	d := DataSource{Name: "s", Type: st}
	switch st {
	case CSV, JSONL:
		d.Path = "p"
	case Postgres:
		d.DSN = "d"
		d.Query = "q"
	}
	return d
}

// AllSourceTypes の全種別が validate() で「未対応の type」と弾かれないこと、
// 一覧外の type は弾かれることを保証する。
func TestAllSourceTypesAcceptedByValidate(t *testing.T) {
	for _, st := range AllSourceTypes() {
		d := validDataSource(st)
		if err := d.validate(); err != nil {
			t.Errorf("type %q: validate が失敗: %v", st, err)
		}
		if w := d.warnings(); len(w) != 0 {
			t.Errorf("type %q: 有効な組み合わせで警告が出た: %v", st, w)
		}
	}
	d := DataSource{Name: "s", Type: "bogus", Path: "p", DSN: "d", Query: "q"}
	if err := d.validate(); err == nil || !strings.Contains(err.Error(), "未対応の type") {
		t.Errorf("bogus: 未対応エラーを期待: %v", err)
	}
}

// 全種別が sourceFields 表に載っていること。
func TestSourceFieldsCoversAllTypes(t *testing.T) {
	for _, st := range AllSourceTypes() {
		if _, ok := sourceFields[st]; !ok {
			t.Errorf("type %q が sourceFields に無い", st)
		}
	}
}
