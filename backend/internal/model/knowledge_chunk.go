package model

import "time"

// KnowledgeChunk 知识切片（RAG 检索）
type KnowledgeChunk struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	DocID          int64     `gorm:"not null;index:idx_chunk_doc" json:"doc_id"`
	ChunkIndex     int       `gorm:"not null" json:"chunk_index"`
	Title          string    `gorm:"type:varchar(128);not null" json:"title"`
	Content        string    `gorm:"type:text;not null" json:"content"`
	Category       *string   `gorm:"type:varchar(64)" json:"category"`
	SectionPath    string    `gorm:"type:varchar(255);not null;default:''" json:"section_path"`
	Source         *string   `gorm:"type:varchar(255);index:idx_chunk_source" json:"source"`
	MajorID        int64     `gorm:"not null;default:0" json:"major_id"`
	Grade          string    `gorm:"type:varchar(16);not null;default:''" json:"grade"`
	Scope          string    `gorm:"type:varchar(64);not null;default:'';index:idx_chunk_scope,priority:1" json:"scope"`
	DocType        string    `gorm:"type:varchar(32);not null;default:'';index:idx_chunk_type" json:"doc_type"`
	Status         string    `gorm:"type:varchar(16);not null;default:'approved';index:idx_chunk_scope,priority:2" json:"status"`
	Keywords       *string   `gorm:"type:varchar(255)" json:"keywords"`
	ContentHash    string    `gorm:"type:varchar(64);not null;default:'';index:idx_chunk_hash" json:"content_hash"`
	EmbeddingModel string    `gorm:"type:varchar(64);not null;default:''" json:"embedding_model"`
	VectorID       *uint64   `gorm:"type:bigint unsigned" json:"vector_id"`
	CreatedAt      time.Time `json:"created_at"`
}
