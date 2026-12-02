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

## 离线入库与同步

知识文档放在 `backend/docs/knowledge/`，支持 `.md` 和 `.txt`。默认执行“增量同步”：新增入库、修改重算、未变跳过、已删除清理。

### 流程

```text
读取 manifest（source → 专业/年级/文档类型/状态）
  → 读取文档
  → 清洗（BOM / 页眉页脚 / 页码 / HTML 注释 / 多余空白）
  → 按 #/##/### 层级切分（列表项尽量保持完整）
  → 计算文档指纹，与 MySQL 中已有记录比较
  → 未变：跳过
  → 新增/修改：按 source 事务替换 MySQL
  → embedding（文档标题 + 章节路径 + 正文）
  → 按 source 删除旧 Qdrant 点
  → upsert 向量（point.id = chunk.id）
  → 清理目录中已删除的来源（全目录模式）
```

### 同步规则

- **manifest 必填**：目录里的每份 `.md/.txt` 都必须在 `manifest.json` 中配置，否则直接报错。
- **默认增量**：正文指纹、元数据指纹、embedding 模型/维度、切片数、Qdrant 向量数都一致时跳过，不调用 embedding API。
- **未变判定**：`content_hash` 和 `meta_hash` 一致、chunk 数一致、有向量时模型/维度一致，且 Qdrant 按 source 的向量数等于 chunk 数。
- **默认清理**：全目录模式（默认 `docs/knowledge`，且未使用 `--only`）会清理已删除/改名的 source；`--no-prune` 可关闭。
- **自定义目录**：`--dir` 不是默认目录时默认不清理，需要显式加 `--prune`，避免扫子目录时误删其他来源。
- **安全保护**：目录为空直接拒绝执行，避免路径写错清空知识库。
- **清理顺序**：先删 Qdrant 该 source 的向量，再删 MySQL；Qdrant 不可用时跳过清理并返回失败，避免半套状态。
- **`--rebuild`**：清空 MySQL 知识表并重建 collection，全量重写。
- **`--force`**：忽略指纹，强制重算；常用于调整切分或排查问题。
- **`--only`**：只处理一个来源文件，自动禁用清理。
- **`--skip-vectors`**：只写 MySQL，不生成新向量；Qdrant 可达时按 source 清理旧向量。
- 启动前检查 Qdrant 连通性和 collection 维度；维度与当前 embedding 不一致时要求显式 `--rebuild`，不会自动删库。
- Qdrant 写入失败时，MySQL 已提交的数据保留，命令返回失败退出码，修复后重跑即可。
- 向量成功后才写入 `embedding_model / embedding_dimension / vector_id`；跳过或失败时保持空值。
- Qdrant payload 包含 `chunk_id / doc_id / doc_title / title / section / section_path / category / content / source / keywords`，以及 `major_id / grade / scope / doc_type / status / plan_id`。
- 检索已按学生专业/年级和 `status=approved` 过滤；全局规则通过 `scope=global` 自动包含。

### 文档元数据 manifest

`backend/docs/knowledge/manifest.json`：

```json
{
  "documents": [
    {
      "source": "培养方案.md",
      "major": "计算机科学与技术",
      "grade": "2023",
      "doc_type": "培养方案",
      "status": "approved"
    },
    {
      "source": "选课规则.md",
      "doc_type": "选课规则",
      "status": "approved"
    }
  ]
}
```

- `major` 为空 → 全局规则；
- `grade` 为空 → 该专业所有年级；
- `scope` 由入库自动生成：
  ```text
  global
  major:<id>
  grade:<grade>
  major:<id>:grade:<grade>
  ```
- `status` 只允许 `approved` / `draft`；
- 修改 manifest 会影响 `meta_hash`，下次 ingest 会自动更新该文档。
- 默认清单路径是 `docs/knowledge/manifest.json`，可用 `--manifest` 指定其他文件。

### 线上检索过滤

检索入口 `RAGService.Search` 接收 `RAGFilter`：

```text
MajorID + Grade + DocType + Status
```

学生 2023 级计算机（major_id=1）会生成 scope：

```text
global
major:1
grade:2023
major:1:grade:2023
```

- MySQL 关键词检索：`status = approved AND scope IN (...)`
- Qdrant 向量检索：`status` / `doc_type` 必须匹配，`scope match any`
- 全局规则（`scope=global`）始终包含
- 其他专业、其他年级的方案会被排除
- Agent 从当前登录学生的 `student_profile` 自动生成过滤条件；没有档案时只按 `approved` 过滤

### 查询改写

`RAGService.Search` 在检索前调用 `RewriteQuery`，把常见口语表达改成文档用词：

```text
选修课最多选几门      → 每学期最多选择多少门课程
大二下最多能选几门课  → 大二下每学期最多选择多少门课程
挂科了                → 重修 未通过
通识课                → 通识教育课程
专业课                → 专业课程
毕设                  → 毕业设计
```

规则是确定性字符串替换，并做了标准词 no-op 保护，避免“专业课”把“专业课程”改成“专业课程程”。

- 线上 `Search` 默认改写；
- `rageval` 默认 `--rewrite=true`，用 `--rewrite=false` 跑原始查询对比；
- 直接调用 `KeywordSearch` / `VectorSearch` / `HybridSearch` 时不再重复改写。

### 常用命令

```bash
cd backend

# 只读预演：列出将新增/更新/跳过/清理的文档，不写库
go run ./cmd/ingest --dry-run
go run ./cmd/ingest --dry-run --verbose

# 日常增量同步（默认）
go run ./cmd/ingest

# 强制重算全部
go run ./cmd/ingest --force

# 只处理一个文件
go run ./cmd/ingest --only 培养方案.md

# 首次接入或换 embedding 模型：清空 MySQL 并重建 Qdrant collection
go run ./cmd/ingest --rebuild

# 只写 MySQL，不生成向量；Qdrant 可达时会清理这些 source 的旧向量
go run ./cmd/ingest --skip-vectors

# 自定义目录并允许清理
go run ./cmd/ingest --dir ../课程知识 --prune

# 调整切分参数
go run ./cmd/ingest --max 400 --overlap 80
```

### 数据字段

- `knowledge_doc`：`content_hash / meta_hash / embedding_model / embedding_dimension`。
- `knowledge_doc` / `knowledge_chunk`：`major_id / grade / scope / doc_type / status`。
- `knowledge_chunk`：`section_path / category / keywords / content_hash / embedding_model / vector_id`。

## 离线评测

```bash
cd backend
go run ./cmd/rageval --mode all --verbose

# 按学生范围评测（默认启用查询改写）
go run ./cmd/rageval --mode all --major 计算机科学与技术 --grade 2023

# 关闭改写，跑原始基线
go run ./cmd/rageval --mode all --major 计算机科学与技术 --grade 2023 --rewrite=false
```

评测集、指标定义和 BGE-M3 基线见 [RAG_EVAL.md](RAG_EVAL.md)。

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
