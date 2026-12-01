package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDoc(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadDirSectionHierarchy(t *testing.T) {
	content := `# 测试培养方案

前言内容。

## 通识教育课程

通识教育课程要求 51 学分。

### 通识教育必修

- TH101 思想道德与法治：3 学分
- TH102 中国近现代史纲要：3 学分

### 体育选项课

- PE101 体育：1 学分

## 专业课程

专业课程要求 39 学分。
`
	dir := writeDoc(t, "plan.md", content)
	chunks, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	got := map[string]Chunk{}
	for _, c := range chunks {
		got[c.SectionPath] = c
	}
	want := []string{
		"概述",
		"通识教育课程",
		"通识教育课程 / 通识教育必修",
		"通识教育课程 / 体育选项课",
		"专业课程",
	}
	for _, path := range want {
		if _, ok := got[path]; !ok {
			t.Errorf("缺少章节: %s，实际: %v", path, keys(got))
		}
	}

	sub := got["通识教育课程 / 通识教育必修"]
	if sub.Section != "通识教育必修" {
		t.Errorf("叶子标题不符: %s", sub.Section)
	}
	if sub.Category != "通识教育课程" {
		t.Errorf("category 应取顶层章节，实际: %s", sub.Category)
	}
	if !strings.Contains(sub.Content, "TH101") {
		t.Errorf("子节内容不完整: %s", sub.Content)
	}
	if strings.Contains(sub.Content, "###") {
		t.Errorf("子节标题不应留在正文: %s", sub.Content)
	}
	if sub.ContentHash == "" {
		t.Error("content_hash 为空")
	}
}

func keys(m map[string]Chunk) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestLoadDirKeepsListItems(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("# 课程清单\n\n## 专业选修\n\n")
	for i := 0; i < 30; i++ {
		sb.WriteString("- CS")
		sb.WriteString(string(rune('1' + i/10)))
		sb.WriteString(string(rune('0' + i%10)))
		sb.WriteString(" 课程：3 学分\n")
	}
	dir := writeDoc(t, "courses.md", sb.String())
	chunks, err := LoadDir(dir, 60, 10)
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("应切出多个 chunk，实际 %d", len(chunks))
	}
	for _, c := range chunks {
		if runeLen(c.Content) > 60 {
			t.Errorf("chunk 超过 maxLen: %d", runeLen(c.Content))
		}
		for _, line := range strings.Split(c.Content, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if !strings.HasPrefix(line, "- ") || !strings.Contains(line, "学分") {
				t.Errorf("列表项被切断: %q", line)
			}
		}
	}
}

func TestSplitTextOverlapsWholeLines(t *testing.T) {
	parts := splitText("aaaa\nbbbb\ncccc\ndddd", 10, 4)
	if len(parts) < 2 {
		t.Fatalf("应切出多块: %v", parts)
	}
	for i := 1; i < len(parts); i++ {
		prev := strings.Split(parts[i-1], "\n")
		cur := strings.Split(parts[i], "\n")
		if prev[len(prev)-1] != cur[0] {
			t.Errorf("相邻块没有整行重叠: %q -> %q", parts[i-1], parts[i])
		}
	}
	for _, p := range parts {
		if runeLen(p) > 10 {
			t.Errorf("超过 maxLen: %q", p)
		}
	}
}

func TestSplitTextHardSplitLongLine(t *testing.T) {
	line := strings.Repeat("这是很长的句子。", 100)
	parts := splitText(line, 50, 10)
	if len(parts) < 2 {
		t.Fatalf("长句应被切开，实际 %d 块", len(parts))
	}
	for _, p := range parts {
		if runeLen(p) > 50 {
			t.Errorf("硬切后超过 maxLen: %d", runeLen(p))
		}
	}
}

func TestHashChunksStableAndSensitive(t *testing.T) {
	dir := writeDoc(t, "plan.md", "# 方案\n\n## 课程\n\n- CS101 程序设计基础：4 学分\n")
	first, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatal(err)
	}
	if HashChunks(first) != HashChunks(second) {
		t.Fatal("相同内容 hash 应一致")
	}

	if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte("# 方案\n\n## 课程\n\n- CS102 数据结构：4 学分\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatal(err)
	}
	if HashChunks(first) == HashChunks(changed) {
		t.Fatal("内容变化后 hash 应不同")
	}
}

func TestBuildKeywords(t *testing.T) {
	dir := writeDoc(t, "plan.md", "# 方案\n\n## 专业课程\n\n### 专业选修\n\n- CS105 计算机网络：3 学分\n")
	chunks, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, c := range chunks {
		if strings.Contains(c.Content, "CS105") {
			found = true
			if !strings.Contains(c.Keywords, "CS105") {
				t.Errorf("keywords 缺少课程代码: %s", c.Keywords)
			}
			if !strings.Contains(c.Keywords, "专业选修") {
				t.Errorf("keywords 缺少章节: %s", c.Keywords)
			}
		}
	}
	if !found {
		t.Fatal("没有找到 CS105 切片")
	}
}

func TestParseHeading(t *testing.T) {
	cases := []struct {
		in    string
		level int
		title string
		ok    bool
	}{
		{"# 标题", 1, "标题", true},
		{"### 子节", 3, "子节", true},
		{"## 标题 ##", 2, "标题", true},
		{"#没有空格", 0, "", false},
		{"####### 太多", 0, "", false},
		{"普通正文", 0, "", false},
	}
	for _, c := range cases {
		level, title, ok := parseHeading(c.in)
		if ok != c.ok || level != c.level || title != c.title {
			t.Errorf("parseHeading(%q) = (%d,%q,%v)，期望 (%d,%q,%v)", c.in, level, title, ok, c.level, c.title, c.ok)
		}
	}
}
