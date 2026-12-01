package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeManifest(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadManifestValid(t *testing.T) {
	path := writeManifest(t, `{
	  "documents": [
	    {"source": "培养方案.md", "major": "计算机科学与技术", "grade": "2023", "doc_type": "培养方案", "status": "approved"},
	    {"source": "选课规则.md", "doc_type": "选课规则"}
	  ]
	}`)
	m, err := LoadManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 2 {
		t.Fatalf("entries = %d", len(m))
	}
	if m["选课规则.md"].Status != "approved" {
		t.Fatalf("status 默认值不对: %s", m["选课规则.md"].Status)
	}
	if m["培养方案.md"].Grade != "2023" {
		t.Fatalf("grade = %s", m["培养方案.md"].Grade)
	}
}

func TestLoadManifestErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "missing source",
			body: `{"documents":[{"doc_type":"培养方案"}]}`,
			want: "缺少 source",
		},
		{
			name: "missing doc_type",
			body: `{"documents":[{"source":"a.md"}]}`,
			want: "缺少 doc_type",
		},
		{
			name: "bad status",
			body: `{"documents":[{"source":"a.md","doc_type":"培养方案","status":"published"}]}`,
			want: "status 不合法",
		},
		{
			name: "bad grade",
			body: `{"documents":[{"source":"a.md","doc_type":"培养方案","grade":"23级"}]}`,
			want: "grade 不合法",
		},
		{
			name: "duplicate",
			body: `{"documents":[{"source":"a.md","doc_type":"培养方案"},{"source":"a.md","doc_type":"选课规则"}]}`,
			want: "source 重复",
		},
	}
	for _, c := range cases {
		path := writeManifest(t, c.body)
		_, err := LoadManifest(path)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want contains %q", c.name, err, c.want)
		}
	}
}

func TestScope(t *testing.T) {
	cases := []struct {
		majorID int64
		grade   string
		want    string
	}{
		{0, "", "global"},
		{1, "", "major:1"},
		{0, "2023", "grade:2023"},
		{1, "2023", "major:1:grade:2023"},
	}
	for _, c := range cases {
		if got := Scope(c.majorID, c.grade); got != c.want {
			t.Errorf("Scope(%d,%q) = %s, want %s", c.majorID, c.grade, got, c.want)
		}
	}
}
