-- ============================================================
-- RAG 离线入库配套字段（已有库升级用，执行一次即可）
-- 新库执行 001 + 002 后，再执行本文件
-- ============================================================

USE course_planner;

ALTER TABLE knowledge_doc
  ADD COLUMN content_hash        VARCHAR(64) NOT NULL DEFAULT '' COMMENT '清洗+切分后的内容指纹',
  ADD COLUMN embedding_model     VARCHAR(64) NOT NULL DEFAULT '' COMMENT '向量模型名',
  ADD COLUMN embedding_dimension INT         NOT NULL DEFAULT 0 COMMENT '向量维度',
  ADD COLUMN updated_at          DATETIME    DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  ADD KEY idx_kdoc_source (source),
  ADD KEY idx_kdoc_hash (content_hash);

ALTER TABLE knowledge_chunk
  ADD COLUMN section_path    VARCHAR(255) NOT NULL DEFAULT '' COMMENT '章节路径，如 通识教育课程/通识教育必修',
  ADD COLUMN content_hash    VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '切片内容指纹',
  ADD COLUMN embedding_model VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '向量模型名',
  ADD COLUMN vector_id       BIGINT UNSIGNED DEFAULT NULL COMMENT 'Qdrant point id',
  ADD KEY idx_chunk_source (source),
  ADD KEY idx_chunk_hash (content_hash);
