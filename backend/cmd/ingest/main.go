package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"sjqu-course-planner/internal/config"
	"sjqu-course-planner/internal/database"
	"sjqu-course-planner/internal/embedding"
	"sjqu-course-planner/internal/knowledge"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/vector"
)

type docReport struct {
	Source        string
	Title         string
	Chunks        int
	MinLen        int
	MaxLen        int
	AvgLen        int
	Vectors       int
	VectorSkipped bool
	MySQLErr      error
	VectorErr     error
	Duration      time.Duration
}

func main() {
	dir := flag.String("dir", "docs/knowledge", "知识文档目录")
	maxLen := flag.Int("max", 400, "chunk 最大字数")
	overlap := flag.Int("overlap", 80, "chunk 重叠字数")
	dryRun := flag.Bool("dry-run", false, "只清洗和切分，不写 MySQL/Qdrant")
	rebuild := flag.Bool("rebuild", false, "全量清空 MySQL 知识表并重建 Qdrant collection")
	skipVectors := flag.Bool("skip-vectors", false, "只写 MySQL，不生成向量；Qdrant 可达时清理旧向量")
	verbose := flag.Bool("verbose", false, "输出每个文档的 chunk 预览")
	flag.Parse()

	chunks, err := knowledge.LoadDir(*dir, *maxLen, *overlap)
	if err != nil {
		log.Fatal("加载知识文档失败: ", err)
	}
	if len(chunks) == 0 {
		log.Fatal("没有读到知识文档")
	}
	bySource, order := groupBySource(chunks)
	if *dryRun {
		printDryRun(order, bySource, *verbose)
		return
	}

	if err := config.Load(); err != nil {
		log.Fatal("加载配置失败: ", err)
	}
	db, err := database.Init(config.C.Database)
	if err != nil {
		log.Fatal("连接数据库失败: ", err)
	}
	db.Logger = db.Logger.LogMode(gormlogger.Warn)
	ctx := context.Background()

	embedder, vectorClient, err := setupVectors(ctx, *skipVectors, *rebuild)
	if err != nil {
		log.Fatal(err)
	}
	vectorsReady := embedder != nil && vectorClient != nil

	if *rebuild {
		if err := clearKnowledge(ctx, db); err != nil {
			log.Fatal("清空旧知识库失败: ", err)
		}
		fmt.Println("已清空 MySQL 旧知识库")
	}

	reports := make([]docReport, 0, len(order))
	for _, source := range order {
		rep := ingestSource(ctx, db, source, bySource[source], embedder, vectorClient, vectorsReady, *rebuild)
		reports = append(reports, rep)
		printDocReport(rep)
	}
	printSummary(reports)
	if hasErrors(reports) {
		os.Exit(1)
	}
}

func groupBySource(chunks []knowledge.Chunk) (map[string][]knowledge.Chunk, []string) {
	bySource := make(map[string][]knowledge.Chunk)
	order := make([]string, 0)
	for _, c := range chunks {
		if _, ok := bySource[c.Source]; !ok {
			order = append(order, c.Source)
		}
		bySource[c.Source] = append(bySource[c.Source], c)
	}
	return bySource, order
}

func setupVectors(ctx context.Context, skip, rebuild bool) (embedding.Embedder, *vector.Client, error) {
	if !config.C.Qdrant.Enabled {
		return nil, nil, nil
	}
	if skip {
		client := vector.NewClient(config.C.Qdrant)
		_, exists, err := client.GetCollectionDimension(ctx)
		if err != nil {
			fmt.Printf("提示: --skip-vectors 模式下无法检查 Qdrant，跳过旧向量清理: %v\n", err)
			return nil, nil, nil
		}
		if !exists {
			return nil, nil, nil
		}
		return nil, client, nil
	}
	if !config.C.Embedding.Enabled {
		return nil, nil, fmt.Errorf("qdrant.enabled=true 但 embedding.enabled=false，请开启 embedding 或加 --skip-vectors")
	}
	embedder, err := embedding.New(config.C.Embedding)
	if err != nil {
		return nil, nil, fmt.Errorf("初始化 embedding 失败: %w", err)
	}
	if embedder == nil {
		return nil, nil, fmt.Errorf("embedding 未启用，无法写入 Qdrant；请加 --skip-vectors")
	}
	client := vector.NewClient(config.C.Qdrant)
	dim := embedder.Dimension()
	if rebuild {
		if err := client.RecreateCollection(ctx, dim); err != nil {
			return nil, nil, fmt.Errorf("重建 Qdrant collection 失败: %w", err)
		}
		return embedder, client, nil
	}
	if err := client.EnsureCollection(ctx, dim); err != nil {
		return nil, nil, fmt.Errorf("连接 Qdrant 失败: %w", err)
	}
	current, exists, err := client.GetCollectionDimension(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("读取 Qdrant collection 维度失败: %w", err)
	}
	if exists && current > 0 && current != dim {
		return nil, nil, fmt.Errorf("Qdrant 维度 %d 与 embedding 维度 %d 不一致，请加 --rebuild 重建 collection", current, dim)
	}
	return embedder, client, nil
}

func clearKnowledge(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM knowledge_chunk").Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM knowledge_doc").Error
	})
}

func ingestSource(ctx context.Context, db *gorm.DB, source string, list []knowledge.Chunk, embedder embedding.Embedder, vectorClient *vector.Client, vectorsReady, rebuild bool) docReport {
	start := time.Now()
	rep := docReport{Source: source, Title: list[0].DocTitle, Chunks: len(list)}
	rep.MinLen, rep.MaxLen, rep.AvgLen = chunkStats(list)

	var doc *model.KnowledgeDoc
	var models []model.KnowledgeChunk
	src := source

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var oldIDs []int64
		if err := tx.Model(&model.KnowledgeDoc{}).Where("source = ?", source).Pluck("id", &oldIDs).Error; err != nil {
			return err
		}
		if len(oldIDs) > 0 {
			if err := tx.Where("doc_id IN ?", oldIDs).Delete(&model.KnowledgeChunk{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("source = ?", source).Delete(&model.KnowledgeDoc{}).Error; err != nil {
			return err
		}
		doc = &model.KnowledgeDoc{
			Title:       rep.Title,
			Source:      &src,
			ChunkCount:  len(list),
			ContentHash: knowledge.HashChunks(list),
		}
		if err := tx.Create(doc).Error; err != nil {
			return err
		}
		models = make([]model.KnowledgeChunk, 0, len(list))
		for i, c := range list {
			models = append(models, model.KnowledgeChunk{
				DocID:       doc.ID,
				ChunkIndex:  i,
				Title:       c.Section,
				Content:     c.Content,
				Category:    strPtr(c.Category),
				SectionPath: c.SectionPath,
				Source:      &src,
				Keywords:    strPtr(c.Keywords),
				ContentHash: c.ContentHash,
			})
		}
		return tx.CreateInBatches(&models, 200).Error
	})
	if err != nil {
		rep.MySQLErr = err
		rep.Duration = time.Since(start)
		return rep
	}

	if !vectorsReady {
		// --skip-vectors 时 MySQL 已换新 chunk ID，旧向量会与新内容错位，尽量清理。
		if vectorClient != nil {
			if err := vectorClient.DeleteBySource(ctx, source); err != nil {
				fmt.Printf("  警告: 清理旧向量失败（--skip-vectors）: %v\n", err)
			}
		}
		rep.VectorSkipped = true
		rep.Duration = time.Since(start)
		return rep
	}

	// 先删旧向量，避免 MySQL 已更新但 Qdrant 仍返回旧内容。
	if !rebuild {
		if err := vectorClient.DeleteBySource(ctx, source); err != nil {
			rep.VectorErr = fmt.Errorf("清理旧向量失败: %w", err)
			rep.Duration = time.Since(start)
			return rep
		}
	}

	texts := make([]string, 0, len(models))
	for _, m := range models {
		texts = append(texts, doc.Title+" "+m.SectionPath+" "+m.Content)
	}
	vecs, err := embedAll(ctx, embedder, texts)
	if err != nil {
		rep.VectorErr = fmt.Errorf("embedding 失败: %w", err)
		rep.Duration = time.Since(start)
		return rep
	}
	points := make([]vector.Point, 0, len(models))
	for i, m := range models {
		points = append(points, vector.Point{
			ID:     uint64(m.ID),
			Vector: vecs[i],
			Payload: map[string]any{
				"chunk_id":     m.ID,
				"doc_id":       m.DocID,
				"doc_title":    doc.Title,
				"title":        m.Title,
				"section":      m.Title,
				"section_path": m.SectionPath,
				"category":     deref(m.Category),
				"content":      m.Content,
				"source":       source,
				"keywords":     deref(m.Keywords),
			},
		})
	}
	if err := vectorClient.Upsert(ctx, points); err != nil {
		rep.VectorErr = fmt.Errorf("写入向量失败: %w", err)
		rep.Duration = time.Since(start)
		return rep
	}
	rep.Vectors = len(points)

	if err := db.WithContext(ctx).Exec(
		"UPDATE knowledge_doc SET embedding_model = ?, embedding_dimension = ? WHERE id = ?",
		embedder.Name(), embedder.Dimension(), doc.ID,
	).Error; err != nil {
		rep.VectorErr = fmt.Errorf("更新文档向量元数据失败: %w", err)
		rep.Duration = time.Since(start)
		return rep
	}
	if err := db.WithContext(ctx).Exec(
		"UPDATE knowledge_chunk SET embedding_model = ?, vector_id = id WHERE doc_id = ?",
		embedder.Name(), doc.ID,
	).Error; err != nil {
		rep.VectorErr = fmt.Errorf("更新切片向量元数据失败: %w", err)
	}
	rep.Duration = time.Since(start)
	return rep
}

func embedAll(ctx context.Context, embedder embedding.Embedder, texts []string) ([][]float64, error) {
	const batchSize = 64
	out := make([][]float64, 0, len(texts))
	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		vecs, err := embedder.Embed(ctx, texts[i:end])
		if err != nil {
			return nil, fmt.Errorf("第 %d-%d 条: %w", i+1, end, err)
		}
		if len(vecs) != end-i {
			return nil, fmt.Errorf("embedding 返回数量不符: 期望 %d，实际 %d", end-i, len(vecs))
		}
		out = append(out, vecs...)
	}
	return out, nil
}

func chunkStats(list []knowledge.Chunk) (min, max, avg int) {
	if len(list) == 0 {
		return 0, 0, 0
	}
	min = 1 << 30
	total := 0
	for _, c := range list {
		n := len([]rune(c.Content))
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		total += n
	}
	return min, max, total / len(list)
}

func printDryRun(order []string, bySource map[string][]knowledge.Chunk, verbose bool) {
	total := 0
	for _, source := range order {
		list := bySource[source]
		total += len(list)
		min, max, avg := chunkStats(list)
		fmt.Printf("[dry-run] %s | %s | chunks=%d len=%d/%d/%d\n", source, list[0].DocTitle, len(list), min, avg, max)
		if verbose {
			for i, c := range list {
				fmt.Printf("  #%02d [%s] %d 字  %s\n", i+1, c.SectionPath, len([]rune(c.Content)), snippet(c.Content, 60))
			}
		}
	}
	fmt.Printf("[dry-run] 完成：%d 个文档，%d 个 chunk，未写入数据库\n", len(order), total)
}

func printDocReport(rep docReport) {
	status := "OK"
	switch {
	case rep.MySQLErr != nil:
		status = "MySQL失败"
	case rep.VectorErr != nil:
		status = "向量失败"
	case rep.VectorSkipped:
		status = "向量跳过"
	}
	fmt.Printf("%s | %s | chunks=%d len=%d/%d/%d vectors=%d 耗时=%s\n",
		status, rep.Source, rep.Chunks, rep.MinLen, rep.AvgLen, rep.MaxLen, rep.Vectors, rep.Duration.Round(time.Millisecond))
	if rep.MySQLErr != nil {
		fmt.Printf("  MySQL 错误: %v\n", rep.MySQLErr)
	}
	if rep.VectorErr != nil {
		fmt.Printf("  向量错误: %v（MySQL 已写入）\n", rep.VectorErr)
	}
}

func printSummary(reports []docReport) {
	var docs, chunks, vectors, fails, skipped int
	for _, r := range reports {
		docs++
		chunks += r.Chunks
		vectors += r.Vectors
		if r.MySQLErr != nil || r.VectorErr != nil {
			fails++
		}
		if r.VectorSkipped {
			skipped++
		}
	}
	fmt.Printf("完成: %d 个文档，%d 个 chunk，%d 个向量，%d 个失败，%d 个跳过向量\n", docs, chunks, vectors, fails, skipped)
	if fails > 0 {
		fmt.Println("存在失败，请查看上方日志；可修复后重跑。")
	}
	if vectors == 0 {
		fmt.Println("提示: 未写入向量，RAG 将回退 MySQL 关键词检索。")
	}
}

func hasErrors(reports []docReport) bool {
	for _, r := range reports {
		if r.MySQLErr != nil || r.VectorErr != nil {
			return true
		}
	}
	return false
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func snippet(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}
