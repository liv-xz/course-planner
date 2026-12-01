package knowledge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanRemovesNoise(t *testing.T) {
	input := "\uFEFF上海建桥学院\r\n教务处\r\n内部资料\r\n<!-- 内部备注 -->\r\n第 1 页\r\n\r\n" +
		"　# 测试文档   \r\n\r\n## 通识教育课程\r\n\r\n通识教育课程要求 51 学分。   \r\n\r\n\r\n- 2 -\r\n上海建桥学院\r\n"
	cleaned, stats := Clean(input)

	if strings.Contains(cleaned, "\uFEFF") {
		t.Fatal("BOM 未清除")
	}
	for _, noise := range []string{"教务处", "内部资料", "<!--", "第 1 页", "- 2 -"} {
		if strings.Contains(cleaned, noise) {
			t.Fatalf("噪声未清除 %q:\n%s", noise, cleaned)
		}
	}
	if strings.Count(cleaned, "上海建桥学院") != 0 {
		t.Fatalf("页眉未清除:\n%s", cleaned)
	}
	if !strings.Contains(cleaned, "# 测试文档") || !strings.Contains(cleaned, "通识教育课程要求 51 学分。") {
		t.Fatalf("正文被误删:\n%s", cleaned)
	}
	if strings.Contains(cleaned, "通识教育课程要求 51 学分。   ") {
		t.Fatal("行尾空白未清除")
	}
	if stats.RemovedNoise == 0 || stats.RemovedComments == 0 {
		t.Fatalf("清洗统计不符: %+v", stats)
	}
}

func TestCleanKeepsBodyContainingNoiseWord(t *testing.T) {
	input := "上海建桥学院计算机系 2023 级培养方案。\n\n51\n"
	cleaned, _ := Clean(input)
	if !strings.Contains(cleaned, "上海建桥学院计算机系") {
		t.Fatalf("包含页眉词的正文被误删:\n%s", cleaned)
	}
	if !strings.Contains(cleaned, "51") {
		t.Fatalf("单独一行的数字被误删:\n%s", cleaned)
	}
}

func TestCleanKeepsListIndent(t *testing.T) {
	input := "## 课程\n\n- TH101 思想道德与法治\n  - 子项\n"
	cleaned, _ := Clean(input)
	if !strings.Contains(cleaned, "\n  - 子项") {
		t.Fatalf("列表缩进被破坏:\n%s", cleaned)
	}
}

func TestCleanFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dirty.md")
	if err := os.WriteFile(path, []byte("上海建桥学院\n第 1 页\n# 标题\n正文\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cleaned, stats, err := CleanFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if stats.RemovedNoise != 2 {
		t.Fatalf("应删除 2 行噪声，实际 %d", stats.RemovedNoise)
	}
	if cleaned != "# 标题\n正文" {
		t.Fatalf("清洗结果不符: %q", cleaned)
	}
}
