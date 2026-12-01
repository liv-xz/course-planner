package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Chunk 一个知识切片。Section 是叶子标题，SectionPath 是完整章节路径。
type Chunk struct {
	DocTitle    string
	Section     string
	SectionPath string
	Category    string
	Content     string
	Source      string
	Keywords    string
	ContentHash string
}

type section struct {
	Title   string
	Path    string
	Top     string
	Content string
}

type heading struct {
	level int
	title string
}

var courseCodeRe = regexp.MustCompile(`[A-Za-z]{2,}[0-9]{2,}`)

// LoadDir 读取目录下的 .md/.txt 文件，清洗后切分。
func LoadDir(dir string, maxLen, overlap int) ([]Chunk, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".md" || ext == ".txt" {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(paths)
	return LoadFiles(paths, maxLen, overlap)
}

// LoadFiles 清洗并切分给定文件。
func LoadFiles(paths []string, maxLen, overlap int) ([]Chunk, error) {
	if maxLen <= 0 {
		maxLen = 400
	}
	if overlap < 0 || overlap >= maxLen {
		overlap = maxLen / 4
	}
	var chunks []Chunk
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		cleaned, _ := Clean(string(b))
		title, sections := parseMarkdown(cleaned)
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		}
		source := filepath.Base(p)
		for _, sec := range sections {
			for _, part := range splitText(sec.Content, maxLen, overlap) {
				c := Chunk{
					DocTitle:    title,
					Section:     sec.Title,
					SectionPath: sec.Path,
					Category:    sec.Top,
					Content:     part,
					Source:      source,
				}
				c.Keywords = buildKeywords(sec.Path, part)
				c.ContentHash = hashText(title, sec.Path, part)
				chunks = append(chunks, c)
			}
		}
	}
	return chunks, nil
}

// parseMarkdown 按标题层级解析文档。# 为文档标题，##/### 为章节边界。
func parseMarkdown(s string) (string, []section) {
	lines := strings.Split(s, "\n")
	docTitle := ""
	var stack []heading
	var sections []section
	var buf []string
	inFence := false

	flush := func() {
		content := strings.TrimSpace(strings.Join(buf, "\n"))
		buf = nil
		if content == "" {
			return
		}
		if len(stack) == 0 {
			sections = append(sections, section{Title: "概述", Path: "概述", Top: "概述", Content: content})
			return
		}
		path := make([]string, len(stack))
		for i, h := range stack {
			path[i] = h.title
		}
		sections = append(sections, section{
			Title:   stack[len(stack)-1].title,
			Path:    strings.Join(path, " / "),
			Top:     path[0],
			Content: content,
		})
	}

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inFence = !inFence
			buf = append(buf, line)
			continue
		}
		if !inFence {
			if level, title, ok := parseHeading(trim); ok {
				flush()
				if level == 1 && docTitle == "" {
					docTitle = title
					stack = nil
					continue
				}
				for len(stack) > 0 && stack[len(stack)-1].level >= level {
					stack = stack[:len(stack)-1]
				}
				stack = append(stack, heading{level: level, title: title})
				continue
			}
		}
		buf = append(buf, line)
	}
	flush()
	return docTitle, sections
}

// parseHeading 识别 ATX 标题（# ~ ######），要求 # 后是空白。
func parseHeading(trim string) (int, string, bool) {
	if !strings.HasPrefix(trim, "#") {
		return 0, "", false
	}
	n := 0
	for n < len(trim) && trim[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return 0, "", false
	}
	rest := trim[n:]
	if rest != "" && !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, "\t") {
		return 0, "", false
	}
	title := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(rest), "#"))
	if title == "" {
		return 0, "", false
	}
	return n, title, true
}

// splitText 优先按行/列表项切分，单行超长再按句子和硬边界切。
func splitText(text string, maxLen, overlap int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if maxLen <= 0 {
		maxLen = 400
	}
	if overlap < 0 || overlap >= maxLen {
		overlap = maxLen / 4
	}
	if runeLen(text) <= maxLen {
		return []string{text}
	}
	return mergeParts(strings.Split(text, "\n"), "\n", maxLen, overlap)
}

// mergeParts 把若干片段合并到不超过 maxLen 的块，重叠只取整片段。
func mergeParts(parts []string, sep string, maxLen, overlap int) []string {
	var out []string
	var buf []string
	bufLen := 0

	flush := func() {
		if len(buf) == 0 {
			return
		}
		chunk := strings.TrimSpace(strings.Join(buf, sep))
		buf = nil
		bufLen = 0
		if chunk != "" {
			out = append(out, chunk)
		}
	}

	sepLen := runeLen(sep)
	for _, p := range parts {
		p = strings.TrimRight(p, " \t")
		if p == "" {
			if len(buf) > 0 && sep == "\n" {
				buf = append(buf, "")
				bufLen += sepLen
			}
			continue
		}
		pl := runeLen(p)
		if pl > maxLen {
			flush()
			out = append(out, hardSplit(p, maxLen, overlap)...)
			continue
		}
		add := pl
		if len(buf) > 0 {
			add += sepLen
		}
		if bufLen+add > maxLen {
			carry := tailParts(buf, sep, overlap)
			if partsLen(carry, sep)+sepLen+pl > maxLen {
				carry = nil
			}
			flush()
			buf = carry
			bufLen = partsLen(carry, sep)
			add = pl
			if len(buf) > 0 {
				add += sepLen
			}
		}
		buf = append(buf, p)
		bufLen += add
	}
	flush()
	return out
}

func hardSplit(text string, maxLen, overlap int) []string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= maxLen {
		if text == "" {
			return nil
		}
		return []string{text}
	}
	var out []string
	start := 0
	for start < len(runes) {
		end := start + maxLen
		if end > len(runes) {
			end = len(runes)
		}
		if end < len(runes) {
			cut := end
			for i := end; i > start && i > end-120; i-- {
				if strings.ContainsRune("。！？!?；;，,", runes[i-1]) {
					cut = i
					break
				}
			}
			end = cut
		}
		chunk := strings.TrimSpace(string(runes[start:end]))
		if chunk != "" {
			out = append(out, chunk)
		}
		if end >= len(runes) {
			break
		}
		next := end - overlap
		if next <= start {
			next = end
		}
		start = next
	}
	return out
}

// tailParts 从尾部取整片段，总长度不超过 overlap，用于块间重叠。
func tailParts(parts []string, sep string, overlap int) []string {
	if overlap <= 0 || len(parts) == 0 {
		return nil
	}
	sepLen := runeLen(sep)
	total := 0
	start := len(parts)
	for i := len(parts) - 1; i >= 0; i-- {
		add := runeLen(parts[i])
		if start < len(parts) {
			add += sepLen
		}
		if total+add > overlap {
			break
		}
		total += add
		start = i
	}
	if start == len(parts) {
		return nil
	}
	out := make([]string, len(parts)-start)
	copy(out, parts[start:])
	return out
}

func partsLen(parts []string, sep string) int {
	if len(parts) == 0 {
		return 0
	}
	total := runeLen(sep) * (len(parts) - 1)
	for _, p := range parts {
		total += runeLen(p)
	}
	return total
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }

func hashText(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// HashChunks 计算一组切片的整体指纹，用于文档级增量判断。
func HashChunks(chunks []Chunk) string {
	h := sha256.New()
	for _, c := range chunks {
		h.Write([]byte(c.ContentHash))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func buildKeywords(path, content string) string {
	seen := make(map[string]bool)
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		key := strings.ToLower(s)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, s)
	}
	for _, p := range strings.Split(path, " / ") {
		add(p)
	}
	for _, code := range courseCodeRe.FindAllString(content, -1) {
		add(strings.ToUpper(code))
	}
	return truncateBytes(strings.Join(out, ","), 255)
}

func truncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		n := utf8.RuneLen(r)
		if b.Len()+n > max {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}
