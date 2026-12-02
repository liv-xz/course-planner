package eval

import "strings"

// Question 一道离线评测题。
type Question struct {
	ID               string   `json:"id"`
	Question         string   `json:"question"`
	ExpectedSections []string `json:"expected_sections"`
	ExpectedKeywords []string `json:"expected_keywords"`
	Difficulty       string   `json:"difficulty"`
}

// Hit 检索结果，评测只依赖章节路径、标题和正文。
type Hit struct {
	SectionPath string  `json:"section_path"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	Source      string  `json:"source,omitempty"`
	Score       float64 `json:"score,omitempty"`
}

// Result 单题评测结果。
type Result struct {
	Question        Question `json:"question"`
	RewrittenQuery  string   `json:"rewritten_query,omitempty"`
	Hits            []Hit    `json:"hits"`
	FirstRank       int      `json:"first_rank"`
	MatchedSections int      `json:"matched_sections"`
	ExpectedCount   int      `json:"expected_count"`
	Recall          float64  `json:"recall"`
	KeywordCovered  bool     `json:"keyword_covered"`
}

// Metrics 一组题目的汇总指标。
type Metrics struct {
	Total           int     `json:"total"`
	Hit1            float64 `json:"hit1"`
	Hit3            float64 `json:"hit3"`
	Recall5         float64 `json:"recall5"`
	MRR             float64 `json:"mrr"`
	KeywordCoverage float64 `json:"keyword_coverage"`
}

// Score 按 section_path 精确匹配计算单题结果。
func Score(q Question, hits []Hit, topK int) Result {
	if topK <= 0 {
		topK = 5
	}
	if len(hits) > topK {
		hits = hits[:topK]
	}

	expected := make(map[string]bool, len(q.ExpectedSections))
	for _, s := range q.ExpectedSections {
		s = strings.TrimSpace(s)
		if s != "" {
			expected[s] = true
		}
	}

	first := 0
	matched := 0
	seen := make(map[string]bool, len(expected))
	for i, h := range hits {
		if expected[h.SectionPath] && !seen[h.SectionPath] {
			seen[h.SectionPath] = true
			matched++
			if first == 0 {
				first = i + 1
			}
		}
	}

	recall := 0.0
	if len(expected) > 0 {
		recall = float64(matched) / float64(len(expected))
	}

	return Result{
		Question:        q,
		Hits:            hits,
		FirstRank:       first,
		MatchedSections: matched,
		ExpectedCount:   len(expected),
		Recall:          recall,
		KeywordCovered:  keywordCovered(q.ExpectedKeywords, hits),
	}
}

// Aggregate 汇总一组单题结果，百分比指标按 0~100 输出。
func Aggregate(results []Result) Metrics {
	n := len(results)
	if n == 0 {
		return Metrics{}
	}

	var hit1, hit3, recall, mrr, keyword float64
	for _, r := range results {
		if r.FirstRank == 1 {
			hit1++
		}
		if r.FirstRank >= 1 && r.FirstRank <= 3 {
			hit3++
		}
		recall += r.Recall
		if r.FirstRank > 0 {
			mrr += 1.0 / float64(r.FirstRank)
		}
		if r.KeywordCovered {
			keyword++
		}
	}
	nf := float64(n)
	return Metrics{
		Total:           n,
		Hit1:            hit1 / nf * 100,
		Hit3:            hit3 / nf * 100,
		Recall5:         recall / nf * 100,
		MRR:             mrr / nf,
		KeywordCoverage: keyword / nf * 100,
	}
}

func keywordCovered(keywords []string, hits []Hit) bool {
	if len(keywords) == 0 {
		return true
	}
	var sb strings.Builder
	for _, h := range hits {
		sb.WriteString(h.SectionPath)
		sb.WriteString(" ")
		sb.WriteString(h.Title)
		sb.WriteString(" ")
		sb.WriteString(h.Content)
		sb.WriteString("\n")
	}
	text := strings.ToLower(sb.String())
	for _, kw := range keywords {
		kw = strings.TrimSpace(kw)
		if kw == "" {
			continue
		}
		if !strings.Contains(text, strings.ToLower(kw)) {
			return false
		}
	}
	return true
}
