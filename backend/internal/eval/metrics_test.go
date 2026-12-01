package eval

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestScoreHitAtRank1(t *testing.T) {
	q := Question{ExpectedSections: []string{"A"}, ExpectedKeywords: []string{"51"}}
	res := Score(q, []Hit{{SectionPath: "A", Content: "要求 51 学分"}}, 5)
	if res.FirstRank != 1 || !almostEqual(res.Recall, 1) || !res.KeywordCovered {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestScoreHitAtRank3(t *testing.T) {
	q := Question{ExpectedSections: []string{"A"}}
	res := Score(q, []Hit{{SectionPath: "B"}, {SectionPath: "C"}, {SectionPath: "A"}}, 5)
	if res.FirstRank != 3 || !almostEqual(res.Recall, 1) {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestScoreMultiExpectedPartial(t *testing.T) {
	q := Question{ExpectedSections: []string{"A", "B"}}
	res := Score(q, []Hit{{SectionPath: "A"}, {SectionPath: "C"}, {SectionPath: "D"}}, 5)
	if res.FirstRank != 1 {
		t.Fatalf("first rank = %d", res.FirstRank)
	}
	if res.MatchedSections != 1 || res.ExpectedCount != 2 {
		t.Fatalf("matched/expected = %d/%d", res.MatchedSections, res.ExpectedCount)
	}
	if !almostEqual(res.Recall, 0.5) {
		t.Fatalf("recall = %f", res.Recall)
	}
}

func TestScoreExactMatch(t *testing.T) {
	q := Question{ExpectedSections: []string{"通识教育课程"}}
	res := Score(q, []Hit{{SectionPath: "通识教育课程 / 通识教育必修"}}, 5)
	if res.FirstRank != 0 || !almostEqual(res.Recall, 0) {
		t.Fatalf("父/子章节不应精确匹配: %+v", res)
	}
}

func TestScoreNoHit(t *testing.T) {
	q := Question{ExpectedSections: []string{"A"}, ExpectedKeywords: []string{"51"}}
	res := Score(q, []Hit{{SectionPath: "B", Content: "无关内容"}}, 5)
	if res.FirstRank != 0 || res.KeywordCovered {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestKeywordCoveredAcrossHits(t *testing.T) {
	q := Question{ExpectedKeywords: []string{"51", "39"}}
	res := Score(q, []Hit{{Content: "要求 51 学分"}, {Content: "其中必修 39 学分"}}, 5)
	if !res.KeywordCovered {
		t.Fatal("关键词应覆盖")
	}
}

func TestAggregate(t *testing.T) {
	results := []Result{
		{FirstRank: 1, Recall: 1, KeywordCovered: true},
		{FirstRank: 3, Recall: 0.5, KeywordCovered: false},
		{FirstRank: 0, Recall: 0, KeywordCovered: true},
	}
	m := Aggregate(results)
	if m.Total != 3 {
		t.Fatalf("total = %d", m.Total)
	}
	if !almostEqual(m.Hit1, 100.0/3) || !almostEqual(m.Hit3, 200.0/3) {
		t.Fatalf("hit = %f/%f", m.Hit1, m.Hit3)
	}
	if !almostEqual(m.Recall5, 50) {
		t.Fatalf("recall = %f", m.Recall5)
	}
	if !almostEqual(m.MRR, (1+1.0/3)/3) {
		t.Fatalf("mrr = %f", m.MRR)
	}
	if !almostEqual(m.KeywordCoverage, 200.0/3) {
		t.Fatalf("keyword coverage = %f", m.KeywordCoverage)
	}
}
