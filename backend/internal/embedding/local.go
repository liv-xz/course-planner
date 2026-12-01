package embedding

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// LocalHash 本地哈希向量，不依赖外部服务。
// 它更偏字面匹配，适合在没有 API Key 时跑通流程。
type LocalHash struct {
	dim int
}

func NewLocalHash(dim int) *LocalHash {
	if dim <= 0 {
		dim = 512
	}
	return &LocalHash{dim: dim}
}

func (e *LocalHash) Name() string   { return "local-hash" }
func (e *LocalHash) Dimension() int { return e.dim }

func (e *LocalHash) Embed(_ context.Context, texts []string) ([][]float64, error) {
	out := make([][]float64, len(texts))
	for i, text := range texts {
		out[i] = e.embedOne(text)
	}
	return out, nil
}

func (e *LocalHash) embedOne(text string) []float64 {
	vec := make([]float64, e.dim)
	for _, t := range tokenize(text) {
		h := fnv.New32a()
		_, _ = h.Write([]byte(t))
		idx := int(h.Sum32() % uint32(e.dim))
		vec[idx] += 1
	}
	var sum float64
	for _, v := range vec {
		sum += v * v
	}
	if sum == 0 {
		return vec
	}
	norm := math.Sqrt(sum)
	for i := range vec {
		vec[i] /= norm
	}
	return vec
}

// Cosine 计算两个向量的余弦相似度
func Cosine(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	var dot, na, nb float64
	for i := 0; i < n; i++ {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func tokenize(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return nil
	}
	seen := make(map[string]bool)
	out := make([]string, 0, 32)
	add := func(t string) {
		if t == "" || seen[t] {
			return
		}
		seen[t] = true
		out = append(out, t)
	}
	runes := []rune(s)
	word := make([]rune, 0, 16)
	flush := func() {
		if len(word) > 0 {
			add(string(word))
			word = word[:0]
		}
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if unicode.Is(unicode.Han, r) {
			flush()
			if i+1 < len(runes) && unicode.Is(unicode.Han, runes[i+1]) {
				add(string(runes[i : i+2]))
			} else {
				add(string(r))
			}
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			word = append(word, r)
			continue
		}
		flush()
	}
	flush()
	return out
}
