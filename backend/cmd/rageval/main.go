package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/gorm/logger"

	"sjqu-course-planner/internal/config"
	"sjqu-course-planner/internal/database"
	"sjqu-course-planner/internal/embedding"
	evalpkg "sjqu-course-planner/internal/eval"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/service"
	"sjqu-course-planner/internal/vector"
)

type modeReport struct {
	Group   string           `json:"group"`
	Mode    string           `json:"mode"`
	Metrics evalpkg.Metrics  `json:"metrics"`
	Results []evalpkg.Result `json:"results"`
}

type output struct {
	File      string       `json:"file"`
	Generated string       `json:"generated_at"`
	Filter    string       `json:"filter"`
	Rewrite   bool         `json:"rewrite"`
	Reports   []modeReport `json:"reports"`
}

func main() {
	file := flag.String("file", "testdata/rag_questions.json", "评测题 JSON 路径")
	modeFlag := flag.String("mode", "all", "keyword / vector / hybrid / all")
	groupFlag := flag.String("group", "all", "normal / hard / all")
	topK := flag.Int("topk", 5, "每个问题保留的检索结果数")
	verbose := flag.Bool("verbose", false, "输出失败题和 Top 结果")
	jsonOut := flag.Bool("json", false, "以 JSON 输出结果")
	majorName := flag.String("major", "", "专业名称，如 计算机科学与技术")
	grade := flag.String("grade", "", "年级，如 2023")
	docType := flag.String("doc-type", "", "文档类型过滤，如 培养方案")
	status := flag.String("status", "approved", "文档状态过滤")
	rewrite := flag.Bool("rewrite", true, "启用查询改写")
	flag.Parse()

	questions, err := loadQuestions(*file)
	if err != nil {
		log.Fatal("加载评测题失败: ", err)
	}
	groups, err := parseGroups(*groupFlag)
	if err != nil {
		log.Fatal(err)
	}
	modes, err := parseModes(*modeFlag)
	if err != nil {
		log.Fatal(err)
	}

	if err := config.Load(); err != nil {
		log.Fatal("加载配置失败: ", err)
	}
	db, err := database.Init(config.C.Database)
	if err != nil {
		log.Fatal("连接数据库失败: ", err)
	}
	db.Logger = db.Logger.LogMode(logger.Warn)
	ctx := context.Background()

	var majorID int64
	if strings.TrimSpace(*majorName) != "" {
		var major model.Major
		if err := db.WithContext(ctx).Where("name = ?", strings.TrimSpace(*majorName)).First(&major).Error; err != nil {
			log.Fatalf("找不到专业 %q: %v", *majorName, err)
		}
		majorID = major.ID
	}
	filter := service.RAGFilter{
		MajorID: majorID,
		Grade:   strings.TrimSpace(*grade),
		DocType: strings.TrimSpace(*docType),
		Status:  strings.TrimSpace(*status),
	}
	filterText := formatFilter(filter, *majorName)

	needVector := false
	for _, mode := range modes {
		if mode != "keyword" {
			needVector = true
			break
		}
	}
	var embedder embedding.Embedder
	var vectorClient *vector.Client
	if needVector {
		embedder, vectorClient = setupEmbedding(ctx)
	}
	ragSvc := service.NewRAGService(repository.NewKnowledgeChunkRepo(db), service.RAGOptions{
		Config: config.C.RAG, Embedding: config.C.Embedding, Qdrant: config.C.Qdrant,
		Embedder: embedder, Vector: vectorClient,
	})

	available := map[string]bool{
		"keyword": true,
		"vector":  embedder != nil && vectorClient != nil,
		"hybrid":  embedder != nil && vectorClient != nil,
	}

	reports := make([]modeReport, 0)
	if !*jsonOut {
		fmt.Printf("filter: %s | rewrite=%v\n", filterText, *rewrite)
	}
	for _, group := range groups {
		groupQuestions := filterQuestions(questions, group)
		if len(groupQuestions) == 0 {
			warnf("分组 %s 没有题目，跳过", group)
			continue
		}
		for _, mode := range modes {
			if !available[mode] {
				if *modeFlag != "all" {
					log.Fatalf("模式 %s 不可用：需要 embedding 和 Qdrant 都可用", mode)
				}
				warnf("模式 %s 不可用，已跳过：需要 embedding 和 Qdrant 都可用", mode)
				continue
			}
			results, err := evaluateMode(ctx, ragSvc, mode, groupQuestions, *topK, filter, *rewrite)
			if err != nil {
				if *modeFlag != "all" {
					log.Fatalf("模式 %s 评测失败: %v", mode, err)
				}
				warnf("模式 %s 评测失败，已跳过: %v", mode, err)
				continue
			}
			rep := modeReport{Group: group, Mode: mode, Metrics: evalpkg.Aggregate(results), Results: results}
			reports = append(reports, rep)
			if !*jsonOut {
				printMetrics(rep, *topK)
				if *verbose {
					printFailures(rep)
				}
			}
		}
	}

	if *jsonOut {
		data, err := json.MarshalIndent(output{
			File:      *file,
			Generated: time.Now().Format(time.RFC3339),
			Filter:    filterText,
			Rewrite:   *rewrite,
			Reports:   reports,
		}, "", "  ")
		if err != nil {
			log.Fatal("生成 JSON 失败: ", err)
		}
		fmt.Println(string(data))
		return
	}

	if len(reports) == 0 {
		log.Fatal("没有产生任何评测结果")
	}
}

func formatFilter(filter service.RAGFilter, majorName string) string {
	name := strings.TrimSpace(majorName)
	if name == "" {
		name = "-"
	}
	status := filter.Status
	if status == "" {
		status = "approved"
	}
	return fmt.Sprintf("major=%s(id=%d) grade=%s doc_type=%s status=%s",
		name, filter.MajorID, filter.Grade, filter.DocType, status)
}

func loadQuestions(path string) ([]evalpkg.Question, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var questions []evalpkg.Question
	if err := json.Unmarshal(b, &questions); err != nil {
		return nil, err
	}
	for i := range questions {
		if strings.TrimSpace(questions[i].Question) == "" {
			return nil, fmt.Errorf("第 %d 题缺少 question", i+1)
		}
		if questions[i].Difficulty == "" {
			questions[i].Difficulty = "normal"
		}
		if questions[i].Difficulty != "normal" && questions[i].Difficulty != "hard" {
			return nil, fmt.Errorf("第 %d 题 difficulty 不合法: %s", i+1, questions[i].Difficulty)
		}
		if len(questions[i].ExpectedSections) == 0 {
			return nil, fmt.Errorf("第 %d 题缺少 expected_sections", i+1)
		}
	}
	return questions, nil
}

func parseGroups(raw string) ([]string, error) {
	switch raw {
	case "all":
		return []string{"normal", "hard"}, nil
	case "normal", "hard":
		return []string{raw}, nil
	default:
		return nil, fmt.Errorf("group 只支持 normal / hard / all，当前: %s", raw)
	}
}

func parseModes(raw string) ([]string, error) {
	switch raw {
	case "all":
		return []string{"keyword", "vector", "hybrid"}, nil
	case "keyword", "vector", "hybrid":
		return []string{raw}, nil
	default:
		return nil, fmt.Errorf("mode 只支持 keyword / vector / hybrid / all，当前: %s", raw)
	}
}

func filterQuestions(questions []evalpkg.Question, group string) []evalpkg.Question {
	out := make([]evalpkg.Question, 0, len(questions))
	for _, q := range questions {
		if group == "all" || q.Difficulty == group {
			out = append(out, q)
		}
	}
	return out
}

func setupEmbedding(ctx context.Context) (embedding.Embedder, *vector.Client) {
	if !config.C.Embedding.Enabled || !config.C.Qdrant.Enabled {
		warnf("embedding 或 Qdrant 未启用，只能评测 keyword 模式")
		return nil, nil
	}
	embedder, err := embedding.New(config.C.Embedding)
	if err != nil {
		warnf("初始化 embedding 失败，只能评测 keyword 模式: %v", err)
		return nil, nil
	}
	if embedder == nil {
		return nil, nil
	}
	client := vector.NewClient(config.C.Qdrant)
	dim, exists, err := client.GetCollectionDimension(ctx)
	if err != nil {
		warnf("读取 Qdrant collection 失败，只能评测 keyword 模式: %v", err)
		return nil, nil
	}
	if !exists {
		warnf("Qdrant collection 不存在，只能评测 keyword 模式")
		return nil, nil
	}
	if dim != embedder.Dimension() {
		warnf("Qdrant 维度 %d 与 embedding 维度 %d 不一致，只能评测 keyword 模式", dim, embedder.Dimension())
		return nil, nil
	}
	return embedder, client
}

func evaluateMode(ctx context.Context, svc *service.RAGService, mode string, questions []evalpkg.Question, topK int, filter service.RAGFilter, rewrite bool) ([]evalpkg.Result, error) {
	results := make([]evalpkg.Result, 0, len(questions))
	for _, q := range questions {
		query := q.Question
		if rewrite {
			query = service.RewriteQuery(query)
		}
		hits, err := search(ctx, svc, mode, query, topK, filter)
		if err != nil {
			return nil, fmt.Errorf("题目 %q: %w", q.Question, err)
		}
		res := evalpkg.Score(q, toEvalHits(hits), topK)
		res.RewrittenQuery = query
		results = append(results, res)
	}
	return results, nil
}

func search(ctx context.Context, svc *service.RAGService, mode, query string, topK int, filter service.RAGFilter) ([]service.RAGHit, error) {
	switch mode {
	case "keyword":
		return svc.KeywordSearch(ctx, query, topK, filter)
	case "vector":
		return svc.VectorSearch(ctx, query, topK, filter)
	case "hybrid":
		return svc.HybridSearch(ctx, query, topK, filter)
	default:
		return nil, fmt.Errorf("未知模式: %s", mode)
	}
}

func toEvalHits(hits []service.RAGHit) []evalpkg.Hit {
	out := make([]evalpkg.Hit, 0, len(hits))
	for _, h := range hits {
		out = append(out, evalpkg.Hit{
			SectionPath: h.SectionPath,
			Title:       firstNonEmpty(h.Section, h.Title),
			Content:     h.Content,
			Source:      h.Source,
			Score:       h.Score,
		})
	}
	return out
}

func printMetrics(rep modeReport, topK int) {
	recallLabel := fmt.Sprintf("Recall@%d", topK)
	fmt.Printf("[%-6s][%-7s] Hit@1=%5.1f%% Hit@3=%5.1f%% %s=%5.1f%% MRR=%.3f Keyword=%5.1f%% (n=%d)\n",
		rep.Group, rep.Mode,
		rep.Metrics.Hit1, rep.Metrics.Hit3, recallLabel, rep.Metrics.Recall5,
		rep.Metrics.MRR, rep.Metrics.KeywordCoverage, rep.Metrics.Total)
}

func printFailures(rep modeReport) {
	for _, r := range rep.Results {
		if r.FirstRank > 0 && r.Recall >= 1 {
			continue
		}
		fmt.Printf("  [%s][%s] %s\n", rep.Group, rep.Mode, r.Question.Question)
		if r.RewrittenQuery != "" && r.RewrittenQuery != r.Question.Question {
			fmt.Printf("    rewritten: %s\n", r.RewrittenQuery)
		}
		fmt.Printf("    expected: %s\n", strings.Join(r.Question.ExpectedSections, " | "))
		if r.FirstRank == 0 {
			fmt.Println("    result: 未命中")
		} else {
			fmt.Printf("    result: 首次命中 rank=%d, recall=%.2f\n", r.FirstRank, r.Recall)
		}
		limit := len(r.Hits)
		if limit > 3 {
			limit = 3
		}
		for i := 0; i < limit; i++ {
			h := r.Hits[i]
			fmt.Printf("    #%d %.4f [%s] %s\n", i+1, h.Score, h.SectionPath, snippet(h.Content, 80))
		}
	}
}

func snippet(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func warnf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "提示: "+format+"\n", args...)
}
