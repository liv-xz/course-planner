package repository

import (
	"context"

	"gorm.io/gorm"

	"sjqu-course-planner/internal/model"
)

// KnowledgeChunkRepo 知识切片数据访问
type KnowledgeChunkRepo struct{ db *gorm.DB }

func NewKnowledgeChunkRepo(db *gorm.DB) *KnowledgeChunkRepo { return &KnowledgeChunkRepo{db: db} }

// ChunkFilter 知识切片过滤条件。
type ChunkFilter struct {
	Scopes  []string
	DocType string
	Status  string
}

func (r *KnowledgeChunkRepo) ListAll(ctx context.Context) ([]model.KnowledgeChunk, error) {
	return r.ListFiltered(ctx, ChunkFilter{})
}

func (r *KnowledgeChunkRepo) ListFiltered(ctx context.Context, filter ChunkFilter) ([]model.KnowledgeChunk, error) {
	q := r.db.WithContext(ctx)
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.DocType != "" {
		q = q.Where("doc_type = ?", filter.DocType)
	}
	if len(filter.Scopes) > 0 {
		q = q.Where("scope IN ?", filter.Scopes)
	}
	var list []model.KnowledgeChunk
	err := q.Order("doc_id ASC, chunk_index ASC").Find(&list).Error
	return list, err
}

func (r *KnowledgeChunkRepo) ListByDoc(ctx context.Context, docID int64) ([]model.KnowledgeChunk, error) {
	var list []model.KnowledgeChunk
	err := r.db.WithContext(ctx).Where("doc_id = ?", docID).Order("chunk_index ASC").Find(&list).Error
	return list, err
}
