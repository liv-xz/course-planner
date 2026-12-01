package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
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

const defaultKnowledgeDir = "docs/knowledge"

type docReport struct {
	Action        string
	Reason        string
	Source        string
	Title         string
	Scope         string
	DocType       string
	Status        string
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

type docMeta struct {
	MajorID int64
	Grade   string
	Scope   string
	DocType string
	Status  string
	PlanID  *int64
	Hash    string
}

type pruneReport struct {
	Source  string
	Chunks  int64
	Vectors uint64
	Err     error
}

type existingDoc struct {
	Doc     model.KnowledgeDoc
	Chunks  int64
	Vectors int64
}

func main() {
	dir := flag.String("dir", defaultKnowledgeDir, "知识文档目录")
	maxLen := flag.Int("max", 400, "chunk 最大字数")
	overlap := flag.Int("overlap", 80, "chunk 重叠字数")
	dryRun := flag.Bool("dry-run", false, "只读预演同步计划，不写 MySQL/Qdrant")
	rebuild := flag.Bool("rebuild", false, "全量清空 MySQL 知识表并重建 Qdrant collection")
	force := flag.Bool("force", false, "忽略指纹，强制重新处理所有文件")
	noPrune := flag.Bool("no-prune", false, "不清理已删除来源")
	pruneFlag := flag.Bool("prune", false, "自定义 --dir 时显式启用清理")
	only := flag.String("only", "", "只处理指定来源文件（文件名）")
	manifestFlag := flag.String("manifest", "", "知识文档元数据清单，默认 <dir>/manifest.json")
	skipVectors := flag.Bool("skip-vectors", false, "只写 MySQL，不生成向量；Qdrant 可达时清理旧向量")
	verbose := flag.Bool("verbose", false, "输出每个文档的 chunk 预览")
	flag.Parse()

	dirPath := filepath.Clean(*dir)
	chunks, err := knowledge.LoadDir(dirPath, *maxLen, *overlap)
	if err != nil {
		log.Fatal("加载知识文档失败: ", err)
	}
	if len(chunks) == 0 {
		log.Fatal("没有读到知识文档")
	}

	onlySource := strings.TrimSpace(*only)
	if onlySource != "" {
		onlySource = filepath.Base(onlySource)
		chunks = filterBySource(chunks, onlySource)
		if len(chunks) == 0 {
			log.Fatalf("没有找到来源文件: %s", onlySource)
		}
	}
	bySource, order := groupBySource(chunks)

	manifestPath := strings.TrimSpace(*manifestFlag)
	if manifestPath == "" {
		manifestPath = filepath.Join(dirPath, "manifest.json")
	}
	manifestEntries, err := knowledge.LoadManifest(manifestPath)
	if err != nil {
		log.Fatalf("加载 manifest 失败 (%s): %v", manifestPath, err)
	}
	if missing := missingManifestSources(order, manifestEntries); len(missing) > 0 {
		log.Fatalf("manifest 缺少以下文档的元数据: %s\n请编辑 %s", strings.Join(missing, ", "), manifestPath)
	}
	if onlySource == "" {
		for source := range manifestEntries {
			if _, ok := bySource[source]; !ok {
				fmt.Printf("提示: manifest 中的 %s 不在目录中，已忽略\n", source)
			}
		}
	}

	prune := !*noPrune && *rebuild == false && onlySource == ""
	if dirPath != filepath.Clean(defaultKnowledgeDir) && !*pruneFlag {
		prune = false
		if !*noPrune {
			fmt.Println("提示: 自定义 --dir 默认不清理；如需清理已删除来源，请显式加 --prune")
		}
	}
	if onlySource != "" {
		prune = false
	}
	if *rebuild {
		*force = true
	}

	if *dryRun {
		runDryRun(bySource, order, manifestEntries, *force, *rebuild, prune, *verbose)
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

	metas, err := resolveMetas(ctx, db, order, manifestEntries)
	if err != nil {
		log.Fatal("解析知识文档元数据失败: ", err)
	}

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

	existing, err := loadExistingDocs(ctx, db)
	if err != nil {
		log.Fatal("读取已有知识库失败: ", err)
	}

	reports := make([]docReport, 0, len(order))
	for _, source := range order {
		rep := syncSource(ctx, db, source, bySource[source], existing[source], metas[source], embedder, vectorClient, vectorsReady, *force, *rebuild)
		reports = append(reports, rep)
		printDocReport(rep)
	}

	prunes := make([]pruneReport, 0)
	if prune {
		missing := missingSources(existing, bySource)
		prunes = pruneSources(ctx, db, missing, existing, vectorClient, config.C.Qdrant.Enabled)
		for _, p := range prunes {
			printPruneReport(p)
		}
	}

	printSummary(reports, prunes)
	if hasErrors(reports, prunes) {
		os.Exit(1)
	}
}

func filterBySource(chunks []knowledge.Chunk, source string) []knowledge.Chunk {
	out := make([]knowledge.Chunk, 0, len(chunks))
	for _, c := range chunks {
		if c.Source == source {
			out = append(out, c)
		}
	}
	return out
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

func missingManifestSources(order []string, manifest map[string]knowledge.ManifestEntry) []string {
	var missing []string
	for _, source := range order {
		if _, ok := manifest[source]; !ok {
			missing = append(missing, source)
		}
	}
	return missing
}

func resolveMetas(ctx context.Context, db *gorm.DB, order []string, manifest map[string]knowledge.ManifestEntry) (map[string]docMeta, error) {
	out := make(map[string]docMeta, len(order))
	for _, source := range order {
		meta, err := resolveMeta(ctx, db, manifest[source])
		if err != nil {
			return nil, err
		}
		out[source] = meta
	}
	return out, nil
}

func resolveMeta(ctx context.Context, db *gorm.DB, entry knowledge.ManifestEntry) (docMeta, error) {
	var majorID int64
	if entry.Major != "" {
		var major model.Major
		if err := db.WithContext(ctx).Where("name = ?", entry.Major).First(&major).Error; err != nil {
			return docMeta{}, fmt.Errorf("manifest %s: 找不到专业 %q: %w", entry.Source, entry.Major, err)
		}
		majorID = major.ID
	}

	var planID *int64
	if majorID > 0 && entry.Grade != "" {
		var plan model.TrainingPlan
		if err := db.WithContext(ctx).Where("major_id = ? AND grade = ?", majorID, entry.Grade).First(&plan).Error; err != nil {
			return docMeta{}, fmt.Errorf("manifest %s: 找不到培养方案 %s %s: %w", entry.Source, entry.Major, entry.Grade, err)
		}
		id := plan.ID
		planID = &id
	}

	meta := docMeta{
		MajorID: majorID,
		Grade:   entry.Grade,
		Scope:   knowledge.Scope(majorID, entry.Grade),
		DocType: entry.DocType,
		Status:  entry.Status,
		PlanID:  planID,
	}
	meta.Hash = metaHashFor(entry, meta)
	return meta, nil
}

func metaHashFor(entry knowledge.ManifestEntry, meta docMeta) string {
	h := sha256.New()
	fmt.Fprintf(h, "source=%s\nmajor_id=%d\ngrade=%s\nscope=%s\ndoc_type=%s\nstatus=%s\n",
		entry.Source, meta.MajorID, meta.Grade, meta.Scope, meta.DocType, meta.Status)
	if meta.PlanID != nil {
		fmt.Fprintf(h, "plan_id=%d\n", *meta.PlanID)
	}
	return hex.EncodeToString(h.Sum(nil))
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
		if err := client.EnsurePayloadIndexes(ctx); err != nil {
			return nil, nil, fmt.Errorf("创建 Qdrant payload 索引失败: %w", err)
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
	if err := client.EnsurePayloadIndexes(ctx); err != nil {
		return nil, nil, fmt.Errorf("创建 Qdrant payload 索引失败: %w", err)
	}
	return embedder, client, nil
}

func setupVectorsReadOnly(ctx context.Context) (embedding.Embedder, *vector.Client, bool) {
	if !config.C.Qdrant.Enabled {
		return nil, nil, false
	}
	var embedder embedding.Embedder
	if config.C.Embedding.Enabled {
		if e, err := embedding.New(config.C.Embedding); err == nil {
			embedder = e
		}
	}
	client := vector.NewClient(config.C.Qdrant)
	dim, exists, err := client.GetCollectionDimension(ctx)
	if err != nil || !exists || embedder == nil || dim != embedder.Dimension() {
		if err != nil {
			fmt.Printf("提示: dry-run 无法检查 Qdrant 向量，按指纹判断: %v\n", err)
		}
		return embedder, nil, false
	}
	return embedder, client, true
}

func clearKnowledge(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM knowledge_chunk").Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM knowledge_doc").Error
	})
}

func loadExistingDocs(ctx context.Context, db *gorm.DB) (map[string][]existingDoc, error) {
	var docs []model.KnowledgeDoc
	if err := db.WithContext(ctx).Find(&docs).Error; err != nil {
		return nil, err
	}
	out := make(map[string][]existingDoc, len(docs))
	for _, d := range docs {
		if d.Source == nil || strings.TrimSpace(*d.Source) == "" {
			continue
		}
		var chunks, vectors int64
		if err := db.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("doc_id = ?", d.ID).Count(&chunks).Error; err != nil {
			return nil, err
		}
		if err := db.WithContext(ctx).Model(&model.KnowledgeChunk{}).Where("doc_id = ? AND vector_id IS NOT NULL", d.ID).Count(&vectors).Error; err != nil {
			return nil, err
		}
		src := *d.Source
		out[src] = append(out[src], existingDoc{Doc: d, Chunks: chunks, Vectors: vectors})
	}
	return out, nil
}

func shouldSkip(ctx context.Context, source string, list []knowledge.Chunk, existing []existingDoc, meta docMeta, embedder embedding.Embedder, vectorClient *vector.Client, vectorsReady, force, rebuild bool) (bool, string) {
	if force || rebuild {
		return false, "强制重算"
	}
	if len(existing) == 0 {
		return false, "新增文件"
	}
	if len(existing) > 1 {
		return false, "同一来源存在多条文档记录"
	}
	e := existing[0]
	if e.Doc.ContentHash == "" || e.Doc.ContentHash != knowledge.HashChunks(list) {
		return false, "内容指纹变化"
	}
	if e.Doc.MetaHash == "" || e.Doc.MetaHash != meta.Hash {
		return false, "元数据指纹变化"
	}
	if e.Chunks != int64(len(list)) {
		return false, "切片数量变化"
	}
	if vectorsReady {
		if embedder == nil || vectorClient == nil {
			return false, "向量环境不完整"
		}
		if e.Doc.EmbeddingModel != embedder.Name() {
			return false, "embedding 模型变化"
		}
		if e.Doc.EmbeddingDimension != embedder.Dimension() {
			return false, "embedding 维度变化"
		}
		if e.Vectors != e.Chunks {
			return false, "存在未写入向量的切片"
		}
		count, err := vectorClient.CountBySource(ctx, source)
		if err != nil {
			return false, "无法确认 Qdrant 向量数"
		}
		if count != uint64(e.Chunks) {
			return false, "Qdrant 向量数与切片数不一致"
		}
		return true, "指纹与向量一致"
	}
	return true, "指纹一致（未启用向量校验）"
}

func syncSource(ctx context.Context, db *gorm.DB, source string, list []knowledge.Chunk, existing []existingDoc, meta docMeta, embedder embedding.Embedder, vectorClient *vector.Client, vectorsReady, force, rebuild bool) docReport {
	skip, reason := shouldSkip(ctx, source, list, existing, meta, embedder, vectorClient, vectorsReady, force, rebuild)
	if skip {
		rep := docReport{
			Action: "未变", Reason: reason, Source: source, Title: list[0].DocTitle,
			Scope: meta.Scope, DocType: meta.DocType, Status: meta.Status, Chunks: len(list),
		}
		rep.MinLen, rep.MaxLen, rep.AvgLen = chunkStats(list)
		if len(existing) == 1 {
			rep.Vectors = int(existing[0].Vectors)
		}
		return rep
	}
	action := "新增"
	if len(existing) > 0 {
		action = "更新"
	}
	return ingestSource(ctx, db, source, list, meta, embedder, vectorClient, vectorsReady, rebuild, action, reason)
}

func ingestSource(ctx context.Context, db *gorm.DB, source string, list []knowledge.Chunk, meta docMeta, embedder embedding.Embedder, vectorClient *vector.Client, vectorsReady, rebuild bool, action, reason string) docReport {
	start := time.Now()
	rep := docReport{
		Action: action, Reason: reason, Source: source, Title: list[0].DocTitle,
		Scope: meta.Scope, DocType: meta.DocType, Status: meta.Status, Chunks: len(list),
	}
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
			MajorID:     meta.MajorID,
			Grade:       meta.Grade,
			Scope:       meta.Scope,
			DocType:     meta.DocType,
			Status:      meta.Status,
			PlanID:      meta.PlanID,
			ChunkCount:  len(list),
			ContentHash: knowledge.HashChunks(list),
			MetaHash:    meta.Hash,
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
				MajorID:     meta.MajorID,
				Grade:       meta.Grade,
				Scope:       meta.Scope,
				DocType:     meta.DocType,
				Status:      meta.Status,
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
		if vectorClient != nil {
			if err := vectorClient.DeleteBySource(ctx, source); err != nil {
				fmt.Printf("  警告: 清理旧向量失败（--skip-vectors）: %v\n", err)
			}
		}
		rep.VectorSkipped = true
		rep.Duration = time.Since(start)
		return rep
	}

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
		payload := map[string]any{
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
			"major_id":     meta.MajorID,
			"grade":        meta.Grade,
			"scope":        meta.Scope,
			"doc_type":     meta.DocType,
			"status":       meta.Status,
		}
		if meta.PlanID != nil {
			payload["plan_id"] = *meta.PlanID
		} else {
			payload["plan_id"] = int64(0)
		}
		points = append(points, vector.Point{
			ID:      uint64(m.ID),
			Vector:  vecs[i],
			Payload: payload,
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

func missingSources(existing map[string][]existingDoc, bySource map[string][]knowledge.Chunk) []string {
	out := make([]string, 0)
	for source := range existing {
		if _, ok := bySource[source]; !ok {
			out = append(out, source)
		}
	}
	sort.Strings(out)
	return out
}

func pruneSources(ctx context.Context, db *gorm.DB, missing []string, existing map[string][]existingDoc, vectorClient *vector.Client, qdrantEnabled bool) []pruneReport {
	out := make([]pruneReport, 0, len(missing))
	for _, source := range missing {
		rep := pruneReport{Source: source}
		for _, e := range existing[source] {
			rep.Chunks += e.Chunks
		}
		if vectorClient != nil {
			if n, err := vectorClient.CountBySource(ctx, source); err == nil {
				rep.Vectors = n
			}
		}
		if qdrantEnabled && vectorClient == nil {
			rep.Err = fmt.Errorf("Qdrant 不可用，跳过清理以保持一致性")
			out = append(out, rep)
			continue
		}
		if vectorClient != nil {
			if err := vectorClient.DeleteBySource(ctx, source); err != nil {
				rep.Err = fmt.Errorf("清理 Qdrant 向量失败: %w", err)
				out = append(out, rep)
				continue
			}
		}
		err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var ids []int64
			if err := tx.Model(&model.KnowledgeDoc{}).Where("source = ?", source).Pluck("id", &ids).Error; err != nil {
				return err
			}
			if len(ids) > 0 {
				if err := tx.Where("doc_id IN ?", ids).Delete(&model.KnowledgeChunk{}).Error; err != nil {
					return err
				}
			}
			return tx.Where("source = ?", source).Delete(&model.KnowledgeDoc{}).Error
		})
		rep.Err = err
		out = append(out, rep)
	}
	return out
}

func runDryRun(bySource map[string][]knowledge.Chunk, order []string, manifest map[string]knowledge.ManifestEntry, force, rebuild, prune, verbose bool) {
	if err := config.Load(); err != nil {
		fmt.Printf("提示: dry-run 无法加载配置，只显示元数据和切分结果: %v\n", err)
		printManifestPlan(order, manifest)
		printChunkPlan(bySource, order, verbose)
		return
	}
	db, err := database.Init(config.C.Database)
	if err != nil {
		fmt.Printf("提示: dry-run 无法连接数据库，只显示元数据和切分结果: %v\n", err)
		printManifestPlan(order, manifest)
		printChunkPlan(bySource, order, verbose)
		return
	}
	db.Logger = db.Logger.LogMode(gormlogger.Warn)
	ctx := context.Background()

	metas, err := resolveMetas(ctx, db, order, manifest)
	if err != nil {
		fmt.Printf("提示: dry-run 解析元数据失败: %v\n", err)
		printManifestPlan(order, manifest)
		printChunkPlan(bySource, order, verbose)
		return
	}
	embedder, vectorClient, vectorsReady := setupVectorsReadOnly(ctx)
	existing, err := loadExistingDocs(ctx, db)
	if err != nil {
		fmt.Printf("提示: dry-run 读取已有知识库失败，只显示元数据和切分结果: %v\n", err)
		printManifestPlan(order, manifest)
		printChunkPlan(bySource, order, verbose)
		return
	}

	fmt.Println("[dry-run] 同步计划：")
	for _, source := range order {
		list := bySource[source]
		meta := metas[source]
		action := "新增"
		reason := ""
		if rebuild {
			action = "重建"
			reason = "全量重建"
		} else {
			skip, why := shouldSkip(ctx, source, list, existing[source], meta, embedder, vectorClient, vectorsReady, force, rebuild)
			reason = why
			if skip {
				action = "未变"
			} else if len(existing[source]) > 0 {
				action = "更新"
			}
		}
		fmt.Printf("  [%s] %s | scope=%s doc_type=%s status=%s | chunks=%d | %s\n",
			action, source, meta.Scope, meta.DocType, meta.Status, len(list), reason)
		if verbose {
			for i, c := range list {
				fmt.Printf("    #%02d [%s] %d 字  %s\n", i+1, c.SectionPath, len([]rune(c.Content)), snippet(c.Content, 60))
			}
		}
	}
	if prune {
		for _, source := range missingSources(existing, bySource) {
			var chunks int64
			for _, e := range existing[source] {
				chunks += e.Chunks
			}
			fmt.Printf("  [清理] %s | chunks=%d\n", source, chunks)
		}
	}
	fmt.Println("[dry-run] 未写入 MySQL/Qdrant")
}

func printManifestPlan(order []string, manifest map[string]knowledge.ManifestEntry) {
	fmt.Println("[dry-run] manifest 元数据：")
	for _, source := range order {
		e := manifest[source]
		fmt.Printf("  %s | major=%q grade=%q doc_type=%q status=%q\n",
			source, e.Major, e.Grade, e.DocType, e.Status)
	}
}

func printChunkPlan(bySource map[string][]knowledge.Chunk, order []string, verbose bool) {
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

func printDocReport(rep docReport) {
	status := rep.Action
	if status == "" {
		status = "处理"
	}
	switch {
	case rep.MySQLErr != nil:
		status = "MySQL失败"
	case rep.VectorErr != nil:
		status = "向量失败"
	}
	fmt.Printf("[%s] %s | scope=%s doc_type=%s status=%s | chunks=%d len=%d/%d/%d vectors=%d 耗时=%s\n",
		status, rep.Source, rep.Scope, rep.DocType, rep.Status, rep.Chunks, rep.MinLen, rep.AvgLen, rep.MaxLen, rep.Vectors, rep.Duration.Round(time.Millisecond))
	if rep.Reason != "" && rep.Action != "未变" {
		fmt.Printf("  原因: %s\n", rep.Reason)
	}
	if rep.MySQLErr != nil {
		fmt.Printf("  MySQL 错误: %v\n", rep.MySQLErr)
	}
	if rep.VectorErr != nil {
		fmt.Printf("  向量错误: %v（MySQL 已写入）\n", rep.VectorErr)
	}
}

func printPruneReport(rep pruneReport) {
	if rep.Err != nil {
		fmt.Printf("[清理失败] %s | chunks=%d vectors=%d\n  错误: %v\n", rep.Source, rep.Chunks, rep.Vectors, rep.Err)
		return
	}
	fmt.Printf("[清理] %s | chunks=%d vectors=%d\n", rep.Source, rep.Chunks, rep.Vectors)
}

func printSummary(reports []docReport, prunes []pruneReport) {
	counts := map[string]int{}
	var chunks, vectors, fails int
	for _, r := range reports {
		counts[r.Action]++
		chunks += r.Chunks
		vectors += r.Vectors
		if r.MySQLErr != nil || r.VectorErr != nil {
			fails++
		}
	}
	for _, p := range prunes {
		if p.Err != nil {
			fails++
		}
	}
	fmt.Printf("完成: 新增 %d，更新 %d，未变 %d，清理 %d，失败 %d；chunk %d，向量 %d\n",
		counts["新增"], counts["更新"], counts["未变"], len(prunes), fails, chunks, vectors)
	if fails > 0 {
		fmt.Println("存在失败，请查看上方日志；可修复后重跑。")
	}
	if vectors == 0 {
		fmt.Println("提示: 未写入向量，RAG 将回退 MySQL 关键词检索。")
	}
}

func hasErrors(reports []docReport, prunes []pruneReport) bool {
	for _, r := range reports {
		if r.MySQLErr != nil || r.VectorErr != nil {
			return true
		}
	}
	for _, p := range prunes {
		if p.Err != nil {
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
