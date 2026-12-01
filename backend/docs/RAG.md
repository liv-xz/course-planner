# RAG 与向量检索说明

## 当前实现

- 关键词检索：MySQL `knowledge_chunk`，中文二元组打分。
- 向量检索：Qdrant HTTP API，可选启用。
- Embedding：支持本地哈希向量（无需 Key）和 OpenAI 兼容 `/embeddings`（如硅基流动 BGE-M3，1024 维）。
- 混合检索：关键词 + 向量，使用 RRF 融合。
- 离线入库：清洗 → 按 `#/##/###` 层级切分 → MySQL → embedding → Qdrant，带 `section_path / category / content_hash`。
- 降级策略：Qdrant 未启用或不可用时，自动回退关键词检索。

## 配置

`configs/config.local.yaml`：

```yaml
embedding:
  enabled: true
  provider: local        # local / openai
  dimension: 512

qdrant:
  enabled: false         # 启动 Qdrant 后改成 true
  base_url: "http://127.0.0.1:6333"
  collection: "course_planner_knowledge"
```

如果使用 OpenAI 兼容 embedding：

```yaml
embedding:
  enabled: true
  provider: openai
  base_url: "https://api.openai.com/v1"
  api_key: "你的 key"
  model: "text-embedding-3-small"
  dimension: 1536
```

硅基流动 BGE-M3（OpenAI 兼容，中文效果较好）：

```yaml
embedding:
  enabled: true
  provider: openai
  base_url: "https://api.siliconflow.cn/v1"
  api_key: ""              # 建议用 SJQU_EMBEDDING_API_KEY 环境变量
  model: "BAAI/bge-m3"
  dimension: 1024
  batch_size: 16
  timeout_seconds: 60
```

换 embedding 模型或维度后必须执行 `go run ./cmd/ingest --rebuild`，否则 Qdrant 维度检查会拒绝写入。

## 启动 Qdrant

有 Docker 时：

```bash
docker run -p 6333:6333 qdrant/qdrant
```

没有 Docker 时，先保持 `qdrant.enabled: false`，系统会使用 MySQL 关键词检索。

## 离线入库

知识文档放在 `backend/docs/knowledge/`，支持 `.md` 和 `.txt`。

### 流程

```text
读取文档
  → 清洗（BOM / 页眉页脚 / 页码 / HTML 注释 / 多余空白）
  → 按 #/##/### 层级切分（列表项尽量保持完整）
  → 写 MySQL（doc + chunks，按 source 事务替换）
  → embedding（文档标题 + 章节路径 + 正文）
  → 按 source 删除旧 Qdrant 点
  → upsert 向量（point.id = chunk.id）
```

### 常用命令

```bash
cd backend

# 只看清洗和切分结果，不写库
go run ./cmd/ingest --dry-run
go run ./cmd/ingest --dry-run --verbose

# 默认：按 source 事务替换，某个文档失败只回滚它
go run ./cmd/ingest

# 首次接入或换 embedding 模型：清空 MySQL 并重建 Qdrant collection
go run ./cmd/ingest --rebuild

# 只写 MySQL，不生成向量；Qdrant 可达时会清理这些 source 的旧向量
go run ./cmd/ingest --skip-vectors

# 调整切分参数
go run ./cmd/ingest --max 400 --overlap 80
```

### 行为说明

- 默认按 `source` 做事务替换，不会全表清空；`--rebuild` 才清空 MySQL 知识表并重建 collection。
- 如果从 `docs/knowledge/` 删除了文件，对应的旧 `source` 不会自动删除，需要执行一次 `--rebuild`。
- 启动前检查 Qdrant 连通性和 collection 维度；维度与当前 embedding 不一致时要求显式 `--rebuild`，不会自动删库。
- Qdrant 写入失败时，MySQL 已提交的数据保留，命令返回失败退出码，修复后重跑即可。
- `--skip-vectors` 不生成新向量；如果 Qdrant 可达，会按 source 删除旧向量，避免 MySQL 已换新切片但检索仍命中旧内容。
- 如果 `--skip-vectors` 时 Qdrant 不可达，旧向量无法清理；待 Qdrant 恢复后执行一次 `--rebuild` 重建即可。
- 向量成功后才写入 `embedding_model / embedding_dimension / vector_id`；跳过或失败时保持空值。
- Qdrant payload 包含 `chunk_id / doc_id / doc_title / title / section / section_path / category / content / source / keywords`。

### 数据字段

- `knowledge_doc`：`content_hash / embedding_model / embedding_dimension`。
- `knowledge_chunk`：`section_path / category / keywords / content_hash / embedding_model / vector_id`。

## 验证

```bash
curl http://127.0.0.1:8080/health
```

登录后调用对话或检索接口。Qdrant 不可用时，日志会提示并回退关键词检索。

## 数据

计算机系 2023 级数据由 `scripts/seed_cs_department.py` 生成：

- `migrations/005_seed_cs_department.sql`
- `docs/knowledge/培养方案.md`
- `docs/knowledge/选课规则.md`

执行：

```bash
mysql -uroot -p123456 --default-character-set=utf8mb4 < backend/migrations/005_seed_cs_department.sql
```
