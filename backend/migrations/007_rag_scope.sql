-- ============================================================
-- RAG 知识文档适用范围元数据（已有库升级用，执行一次即可）
-- 新库执行 001~006 后，再执行本文件
-- ============================================================

USE course_planner;

ALTER TABLE knowledge_doc
  ADD COLUMN major_id  BIGINT      NOT NULL DEFAULT 0 COMMENT '专业 ID，0 表示全局',
  ADD COLUMN grade     VARCHAR(16) NOT NULL DEFAULT '' COMMENT '年级，空表示所有年级',
  ADD COLUMN scope     VARCHAR(64) NOT NULL DEFAULT '' COMMENT '检索范围键',
  ADD COLUMN doc_type  VARCHAR(32) NOT NULL DEFAULT '' COMMENT '文档类型',
  ADD COLUMN status    VARCHAR(16) NOT NULL DEFAULT 'approved' COMMENT 'approved / draft',
  ADD COLUMN meta_hash VARCHAR(64) NOT NULL DEFAULT '' COMMENT '元数据指纹',
  ADD KEY idx_kdoc_scope (scope, status),
  ADD KEY idx_kdoc_type (doc_type);

ALTER TABLE knowledge_chunk
  ADD COLUMN major_id BIGINT      NOT NULL DEFAULT 0 COMMENT '专业 ID，0 表示全局',
  ADD COLUMN grade    VARCHAR(16) NOT NULL DEFAULT '' COMMENT '年级，空表示所有年级',
  ADD COLUMN scope    VARCHAR(64) NOT NULL DEFAULT '' COMMENT '检索范围键',
  ADD COLUMN doc_type VARCHAR(32) NOT NULL DEFAULT '' COMMENT '文档类型',
  ADD COLUMN status   VARCHAR(16) NOT NULL DEFAULT 'approved' COMMENT 'approved / draft',
  ADD KEY idx_chunk_scope (scope, status),
  ADD KEY idx_chunk_type (doc_type);
