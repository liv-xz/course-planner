package knowledge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirSplitsSections(t *testing.T) {
	dir := t.TempDir()
	content := `# 测试培养方案

## 通识教育课程

通识教育课程要求 51 学分。其中必修 39 学分。

## 专业课程

专业课程要求 39 学分。其中专业选修 28 学分。
`
	if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	chunks, err := LoadDir(dir, 400, 80)
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunk 数量不符: %d", len(chunks))
	}
	if chunks[0].Section != "通识教育课程" || chunks[1].Section != "专业课程" {
		t.Fatalf("章节不符: %+v", chunks)
	}
	if chunks[0].DocTitle != "测试培养方案" {
		t.Fatalf("文档标题不符: %s", chunks[0].DocTitle)
	}
}
