package service

import "testing"

func TestRAGCitation(t *testing.T) {
	cases := []struct {
		name string
		hit  RAGHit
		want string
	}{
		{"source+path", RAGHit{Source: "培养方案.md", SectionPath: "通识教育课程 / 通识教育必修", Section: "通识教育必修"}, "培养方案.md > 通识教育课程 / 通识教育必修"},
		{"section fallback", RAGHit{Source: "培养方案.md", Section: "通识教育必修"}, "培养方案.md > 通识教育必修"},
		{"title fallback", RAGHit{Title: "概述"}, "概述"},
		{"empty", RAGHit{}, ""},
	}
	for _, c := range cases {
		if got := ragCitation(c.hit); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestRAGSourceFooterDedupe(t *testing.T) {
	hits := []RAGHit{
		{Source: "培养方案.md", SectionPath: "通识教育课程"},
		{Source: "培养方案.md", SectionPath: "通识教育课程"},
		{Source: "选课规则.md", SectionPath: "重修规则"},
	}
	want := "\n\n参考来源：\n- 培养方案.md > 通识教育课程\n- 选课规则.md > 重修规则"
	if got := ragSourceFooter(hits); got != want {
		t.Fatalf("footer = %q", got)
	}
}
