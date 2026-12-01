-- ============================================================
-- 智能体知识库与安全日志配套（已有库升级用，可重复执行）
-- ============================================================

USE course_planner;

CREATE TABLE IF NOT EXISTS knowledge_chunk (
  id          BIGINT PRIMARY KEY AUTO_INCREMENT,
  doc_id      BIGINT NOT NULL,
  chunk_index INT NOT NULL,
  title       VARCHAR(128) NOT NULL,
  content     TEXT NOT NULL,
  category    VARCHAR(64) DEFAULT NULL,
  source      VARCHAR(255) DEFAULT NULL,
  keywords    VARCHAR(255) DEFAULT NULL,
  created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
  KEY idx_chunk_doc (doc_id),
  CONSTRAINT fk_chunk_doc FOREIGN KEY (doc_id) REFERENCES knowledge_doc(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='知识切片';

-- 知识库内容由 backend/cmd/ingest 从 docs/knowledge 生成：
--   go run ./cmd/ingest --rebuild
