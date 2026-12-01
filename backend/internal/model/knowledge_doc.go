package model

import "time"

// KnowledgeDoc 知识文档（RAG 元数据）
type KnowledgeDoc struct {
	ID                 int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanID             *int64    `gorm:"index:idx_kdoc_plan" json:"plan_id"`
	Title              string    `gorm:"type:varchar(128);not null" json:"title"`
	Source             *string   `gorm:"type:varchar(255);index:idx_kdoc_source" json:"source"`
	MajorID            int64     `gorm:"not null;default:0" json:"major_id"`
	Grade              string    `gorm:"type:varchar(16);not null;default:''" json:"grade"`
	Scope              string    `gorm:"type:varchar(64);not null;default:'';index:idx_kdoc_scope,priority:1" json:"scope"`
	DocType            string    `gorm:"type:varchar(32);not null;default:'';index:idx_kdoc_type" json:"doc_type"`
	Status             string    `gorm:"type:varchar(16);not null;default:'approved';index:idx_kdoc_scope,priority:2" json:"status"`
	ChunkCount         int       `gorm:"not null;default:0" json:"chunk_count"`
	ContentHash        string    `gorm:"type:varchar(64);not null;default:'';index:idx_kdoc_hash" json:"content_hash"`
	MetaHash           string    `gorm:"type:varchar(64);not null;default:''" json:"meta_hash"`
	EmbeddingModel     string    `gorm:"type:varchar(64);not null;default:''" json:"embedding_model"`
	EmbeddingDimension int       `gorm:"not null;default:0" json:"embedding_dimension"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
