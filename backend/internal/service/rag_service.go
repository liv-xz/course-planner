package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"sjqu-course-planner/internal/config"
	"sjqu-course-planner/internal/embedding"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/vector"
)

// RAGOptions RAG 检索依赖
type RAGOptions struct {
	Config    config.RAG
	Embedding config.Embedding
	Qdrant    config.Qdrant
	Embedder  embedding.Embedder
	Vector    *vector.Client
}

// RAGFilter 知识检索的适用范围。
type RAGFilter struct {
	MajorID int64
	Grade   string
	DocType string
	Status  string
}

// Scopes 返回当前学生可命中的 scope 集合。
func (f RAGFilter) Scopes() []string {
	majorID := f.MajorID
	grade := strings.TrimSpace(f.Grade)
	if majorID <= 0 && grade == "" {
		return nil
	}
	scopes := []string{"global"}
	if majorID > 0 {
		scopes = append(scopes, fmt.Sprintf("major:%d", majorID))
	}
	if grade != "" {
		scopes = append(scopes, "grade:"+grade)
	}
	if majorID > 0 && grade != "" {
		scopes = append(scopes, fmt.Sprintf("major:%d:grade:%s", majorID, grade))
	}
	return scopes
}

func (f RAGFilter) normalized() RAGFilter {
	f.Grade = strings.TrimSpace(f.Grade)
	f.DocType = strings.TrimSpace(f.DocType)
	f.Status = strings.TrimSpace(f.Status)
	if f.Status == "" {
		f.Status = "approved"
	}
	return f
}

// RAGService 知识检索：关键词 + 向量混合，向量不可用时回退关键词
type RAGService struct {
	repo     *repository.KnowledgeChunkRepo
	cfg      config.RAG
	embedder embedding.Embedder
	vector   *vector.Client
}

type RAGHit struct {
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	Source      string  `json:"source"`
	Section     string  `json:"section,omitempty"`
	SectionPath string  `json:"section_path,omitempty"`
	Scope       string  `json:"scope,omitempty"`
	DocType     string  `json:"doc_type,omitempty"`
	Status      string  `json:"status,omitempty"`
	Score       float64 `json:"score"`
	ChunkID     uint64  `json:"chunk_id,omitempty"`
	DocID       int64   `json:"doc_id,omitempty"`
}

func NewRAGService(repo *repository.KnowledgeChunkRepo, opts RAGOptions) *RAGService {
	return &RAGService{
		repo:     repo,
		cfg:      opts.Config,
		embedder: opts.Embedder,
		vector:   opts.Vector,
	}
}

func (s *RAGService) Search(ctx context.Context, query string, filter RAGFilter) ([]RAGHit, error) {
	if !s.cfg.Enabled {
		return nil, nil
	}
	filter = filter.normalized()
	query = RewriteQuery(query)
	if s.embedder != nil && s.vector != nil {
		hits, err := s.HybridSearch(ctx, query, s.topK(), filter)
		if err == nil && len(hits) > 0 {
			return hits, nil
		}
	}
	return s.KeywordSearch(ctx, query, s.topK(), filter)
}

func (s *RAGService) topK() int {
	if s.cfg.TopK > 0 {
		return s.cfg.TopK
	}
	return 4
}

func (s *RAGService) KeywordSearch(ctx context.Context, query string, topK int, filter RAGFilter) ([]RAGHit, error) {
	if topK <= 0 {
		topK = s.topK()
	}
	filter = filter.normalized()
	chunks, err := s.repo.ListFiltered(ctx, repository.ChunkFilter{
		Scopes: filter.Scopes(), DocType: filter.DocType, Status: filter.Status,
	})
	if err != nil {
		return nil, err
	}
	tokens := queryTokens(query)
	if len(tokens) == 0 {
		return nil, nil
	}
	hits := make([]RAGHit, 0)
	for _, c := range chunks {
		score := scoreChunk(c, tokens)
		if score < s.cfg.MinScore {
			continue
		}
		source := ""
		if c.Source != nil {
			source = *c.Source
		}
		hits = append(hits, RAGHit{
			Title: c.Title, Content: c.Content, Source: source, Section: c.Title,
			SectionPath: c.SectionPath, Scope: c.Scope, DocType: c.DocType, Status: c.Status,
			Score: score, ChunkID: uint64(c.ID), DocID: c.DocID,
		})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ChunkID < hits[j].ChunkID
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits, nil
}

func (s *RAGService) VectorSearch(ctx context.Context, query string, topK int, filter RAGFilter) ([]RAGHit, error) {
	if s.embedder == nil || s.vector == nil {
		return nil, nil
	}
	if topK <= 0 {
		topK = s.topK()
	}
	filter = filter.normalized()
	vecs, err := s.embedder.Embed(ctx, []string{query})
	if err != nil || len(vecs) == 0 {
		return nil, err
	}
	found, err := s.vector.SearchFiltered(ctx, vecs[0], topK, vector.SearchFilter{
		Scopes: filter.Scopes(), DocType: filter.DocType, Status: filter.Status,
	})
	if err != nil {
		return nil, err
	}
	hits := make([]RAGHit, 0, len(found))
	for _, h := range found {
		content := payloadString(h.Payload, "content")
		if content == "" {
			continue
		}
		hits = append(hits, RAGHit{
			Title:       payloadString(h.Payload, "title"),
			Content:     content,
			Source:      payloadString(h.Payload, "source"),
			Section:     payloadString(h.Payload, "section"),
			SectionPath: payloadString(h.Payload, "section_path"),
			Scope:       payloadString(h.Payload, "scope"),
			DocType:     payloadString(h.Payload, "doc_type"),
			Status:      payloadString(h.Payload, "status"),
			Score:       h.Score,
			ChunkID:     payloadUint64(h.Payload, "chunk_id"),
			DocID:       int64(payloadUint64(h.Payload, "doc_id")),
		})
	}
	return hits, nil
}

func (s *RAGService) HybridSearch(ctx context.Context, query string, topK int, filter RAGFilter) ([]RAGHit, error) {
	if topK <= 0 {
		topK = s.topK()
	}
	filter = filter.normalized()
	keywordHits, keywordErr := s.KeywordSearch(ctx, query, topK*2, filter)
	vectorHits, vectorErr := s.VectorSearch(ctx, query, topK*2, filter)
	if keywordErr != nil && vectorErr != nil {
		return nil, keywordErr
	}
	if len(vectorHits) == 0 {
		return keywordHits, nil
	}
	if len(keywordHits) == 0 {
		return vectorHits, nil
	}

	scores := make(map[uint64]float64)
	byID := make(map[uint64]RAGHit)
	for rank, h := range keywordHits {
		scores[h.ChunkID] += 1.0 / float64(60+rank+1)
		byID[h.ChunkID] = h
	}
	for rank, h := range vectorHits {
		scores[h.ChunkID] += 1.0 / float64(60+rank+1)
		if _, ok := byID[h.ChunkID]; !ok {
			byID[h.ChunkID] = h
		}
	}
	out := make([]RAGHit, 0, len(scores))
	for id, score := range scores {
		h := byID[id]
		h.Score = score
		out = append(out, h)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].ChunkID < out[j].ChunkID
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > topK {
		out = out[:topK]
	}
	return out, nil
}

func payloadString(payload map[string]any, key string) string {
	if payload == nil {
		return ""
	}
	if v, ok := payload[key].(string); ok {
		return v
	}
	return ""
}

func payloadUint64(payload map[string]any, key string) uint64 {
	if payload == nil {
		return 0
	}
	switch v := payload[key].(type) {
	case float64:
		return uint64(v)
	case int64:
		return uint64(v)
	case uint64:
		return v
	case int:
		return uint64(v)
	default:
		return 0
	}
}

func scoreChunk(c model.KnowledgeChunk, tokens []string) float64 {
	text := strings.ToLower(c.Title + " " + c.Content)
	if c.Keywords != nil {
		text += " " + strings.ToLower(*c.Keywords)
	}
	score := 0.0
	for _, t := range tokens {
		if t == "" {
			continue
		}
		count := strings.Count(text, t)
		if count > 0 {
			score += float64(count)
			if strings.Contains(strings.ToLower(c.Title), t) {
				score += 1.5
			}
			if c.Keywords != nil && strings.Contains(strings.ToLower(*c.Keywords), t) {
				score += 1.0
			}
		}
	}
	return score
}

func queryTokens(q string) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil
	}
	out := []string{}
	seen := map[string]bool{}
	add := func(t string) {
		if len([]rune(t)) < 2 || seen[t] {
			return
		}
		seen[t] = true
		out = append(out, t)
	}
	for _, w := range strings.FieldsFunc(q, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
	}) {
		add(w)
	}
	runes := []rune(q)
	for i := 0; i+1 < len(runes); i++ {
		a, b := runes[i], runes[i+1]
		if isHan(a) && isHan(b) {
			add(string(runes[i : i+2]))
		}
	}
	return out
}

func isHan(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }
