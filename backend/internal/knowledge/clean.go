package knowledge

import (
	"os"
	"regexp"
	"strings"
)

// CleanStats 记录清洗前后的变化，便于入库时输出报告。
type CleanStats struct {
	BeforeLines     int
	AfterLines      int
	RemovedNoise    int
	RemovedComments int
	CollapsedBlank  int
}

var (
	commentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	pageRe    = regexp.MustCompile(`(?i)^\s*(第\s*\d+\s*[页頁](\s*共\s*\d+\s*[页頁])?|[-—–]\s*\d+\s*[-—–]|page\s*\d+)\s*$`)
)

// noiseLines 只做整行精确匹配，避免误删正文里包含这些词的句子。
var noiseLines = map[string]bool{
	"上海建桥学院": true,
	"教务处":    true,
	"内部资料":   true,
}

// Clean 清洗纯文本/Markdown：
// 去 BOM、HTML 注释、整行页眉页脚和页码，统一空白，合并多余空行。
// 保留 Markdown 标题和列表缩进，不做任何语义改写。
func Clean(text string) (string, CleanStats) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\uFEFF")

	stats := CleanStats{BeforeLines: len(strings.Split(text, "\n"))}
	text = commentRe.ReplaceAllStringFunc(text, func(string) string {
		stats.RemovedComments++
		return ""
	})

	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	prevBlank := true
	for _, line := range lines {
		line = strings.ReplaceAll(line, "\u3000", " ")
		line = strings.ReplaceAll(line, "\u00A0", " ")
		line = strings.TrimRight(line, " \t")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if prevBlank {
				stats.CollapsedBlank++
				continue
			}
			out = append(out, "")
			prevBlank = true
			continue
		}
		if noiseLines[trimmed] || pageRe.MatchString(trimmed) {
			stats.RemovedNoise++
			continue
		}
		out = append(out, line)
		prevBlank = false
	}

	for len(out) > 0 && strings.TrimSpace(out[0]) == "" {
		out = out[1:]
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	stats.AfterLines = len(out)
	return strings.Join(out, "\n"), stats
}

// CleanFile 读取文件并清洗，返回清洗结果与统计。
func CleanFile(path string) (string, CleanStats, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", CleanStats{}, err
	}
	cleaned, stats := Clean(string(b))
	return cleaned, stats, nil
}
