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

# 关闭查询改写，跑原始基线
go run ./cmd/rageval --mode all --rewrite=false

# JSON 输出，便于修改前后对比
go run ./cmd/rageval --mode all --json

# 按学生范围评测（专业/年级/文档类型/状态）
go run ./cmd/rageval --mode all --major 计算机科学与技术 --grade 2023
go run ./cmd/rageval --mode keyword --major 计算机科学与技术 --grade 2024
```

Qdrant 或 embedding 不可用时，`vector/hybrid` 会跳过并提示；`--mode vector` 显式指定则会直接失败。

过滤条件会同时作用于 MySQL 和 Qdrant：`status=approved`，`scope IN (global, major:<id>, grade:<grade>, major:<id>:grade:<grade>)`。

`--rewrite` 默认开启，对应生产检索路径；`--rewrite=false` 用于对比原始查询。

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

## 查询改写对比（2026-12-02）

默认开启 `RewriteQuery` 后，normal 组保持不变，hard 组全部提升到 100%：

| 分组 | 模式 | Hit@1 | Hit@3 | Recall@5 | MRR |
|---|---|---:|---:|---:|---:|
| hard | keyword | 33.3% → **100.0%** | 66.7% → **100.0%** | 66.7% → **100.0%** | 0.500 → **1.000** |
| hard | vector | 66.7% → **100.0%** | 100.0% → **100.0%** | 100.0% → **100.0%** | 0.833 → **1.000** |
| hard | hybrid | 66.7% → **100.0%** | 66.7% → **100.0%** | 100.0% → **100.0%** | 0.750 → **1.000** |

改写规则是确定性替换，例如：

```text
选修课最多选几门      → 每学期最多选择多少门课程
大二下最多能选几门课  → 大二下每学期最多选择多少门课程
挂科了                → 重修 未通过
通识课                → 通识教育课程
专业课                → 专业课程
毕设                  → 毕业设计
```

## 失败分析

### 1. normal / keyword：培养方案总学分是多少？

- 期望：`概述`
- 现象：关键词 Top5 未命中 `概述`，被其他含“学分”的章节占满。
- 结论：关键词对“总学分”这种问法覆盖不足；vector/hybrid 能命中，说明语义检索有价值。

### 2. hard / keyword & hybrid：选修课最多选几门？

- 改写前：keyword 未命中，vector Top1 正确，hybrid 因 RRF 把“两路都出现”的选修课章节排到前面。
- 改写后：问题变成“每学期最多选择多少门课程”，keyword/vector/hybrid 的 Top1 都命中 `选课学期规则`。
- 说明：规则改写能解决已知表达；未覆盖的新改写仍需靠 RRF 调权、rerank 或扩充改写词典。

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
