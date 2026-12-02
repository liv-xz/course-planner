# RAG 离线评测

## 目的

用固定的题目集，分别量化 keyword / vector / hybrid 三种检索模式的效果，作为后续查询改写、重排、融合调权的基线。

评测集分两组：

- **normal（15 题）**：正常表述，作为验收基线；
- **hard（3 题）**：语义改写表述，作为诊断项，不阻塞验收。

匹配规则：`section_path` 精确匹配；多期望路径按命中比例计算 Recall。

## 文件

- 题目：`backend/testdata/rag_questions.json`
- 指标：`backend/internal/eval/metrics.go`
- 命令：`backend/cmd/rageval`

## 运行

```bash
cd backend

# 三种模式全部跑
go run ./cmd/rageval --mode all --verbose

# 只看 normal / hard
go run ./cmd/rageval --mode all --group normal
go run ./cmd/rageval --mode all --group hard

# 只跑关键词（Qdrant 不可用也能跑）
go run ./cmd/rageval --mode keyword

# JSON 输出，便于修改前后对比
go run ./cmd/rageval --mode all --json

# 按学生范围评测（专业/年级/文档类型/状态）
go run ./cmd/rageval --mode all --major 计算机科学与技术 --grade 2023
go run ./cmd/rageval --mode keyword --major 计算机科学与技术 --grade 2024
```

Qdrant 或 embedding 不可用时，`vector/hybrid` 会跳过并提示；`--mode vector` 显式指定则会直接失败。

过滤条件会同时作用于 MySQL 和 Qdrant：`status=approved`，`scope IN (global, major:<id>, grade:<grade>, major:<id>:grade:<grade>)`。

## 基线（2026-12-01）

数据状态：2 份知识文档、22 个 chunk、BGE-M3 1024 维、Qdrant 22 个点。

| 分组 | 模式 | Hit@1 | Hit@3 | Recall@5 | MRR | KeywordCoverage |
|---|---|---:|---:|---:|---:|---:|
| normal | keyword | 73.3% | 93.3% | 93.3% | 0.822 | 93.3% |
| normal | vector | 86.7% | 100.0% | 100.0% | 0.933 | 100.0% |
| normal | hybrid | **93.3%** | **100.0%** | **100.0%** | **0.967** | **100.0%** |
| hard | keyword | 33.3% | 66.7% | 66.7% | 0.500 | 100.0% |
| hard | vector | 66.7% | **100.0%** | 100.0% | 0.833 | 100.0% |
| hard | hybrid | 66.7% | 66.7% | 100.0% | 0.750 | 100.0% |

## 失败分析

### 1. normal / keyword：培养方案总学分是多少？

- 期望：`概述`
- 现象：关键词 Top5 未命中 `概述`，被其他含“学分”的章节占满。
- 结论：关键词对“总学分”这种问法覆盖不足；vector/hybrid 能命中，说明语义检索有价值。

### 2. hard / keyword & hybrid：选修课最多选几门？

- 期望：`选课学期规则`（内容里有“每学期最多选择 8 门课程”）
- keyword：完全未命中，Top1 是“创新创业类选修课”。
- vector：Top1 正确。
- hybrid：Top1 不是 `选课学期规则`，但 Recall@5 仍为 100%。
- 原因：RRF 偏向“关键词和向量两路都出现”的项；几个“选修课”章节在两路里都出现，抵消了向量 Top1 的优势。

hard 组 hybrid 的 Hit@3 低于 vector（66.7% vs 100%），是当前最明确的融合问题。后续应优先考虑：

1. 查询改写：把“选修课最多选几门”改写成“每学期最多选择多少门课程”；
2. 或对向量结果加权 / 加入 rerank；
3. 每次调整后跑同一套题对比。

## 多专业/多年级过滤验证

使用临时数据验证了 scope 过滤：

- 临时 `grade:2024` 文档：2023 过滤不召回，2024 过滤能命中；
- 临时 `major:2`（软件工程）文档：2023/2024 过滤不召回，软工过滤能命中；
- 全局 `选课规则.md` 在软工 2024 过滤下仍被包含；
- keyword 和 hybrid 两种模式各 7 项检查，共 14 项全部通过；
- 验证后已清理临时文档、临时专业和 Qdrant 向量，知识库恢复 22 个 chunk。

## 注意

- 题目和当前 chunk 的 `section_path` 绑定；调整切分标题后要同步更新题目。
- 18 题只能作为基线，不足以做统计显著性结论。
- 文档内容或 embedding 模型变化后，先 `go run ./cmd/ingest --rebuild` 再重新跑评测。
