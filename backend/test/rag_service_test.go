package test

import (
	"context"
	"testing"

	"sjqu-course-planner/internal/config"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/service"
)

func TestRAGServiceKeywordFallback(t *testing.T) {
	ctx := context.Background()
	doc := &model.KnowledgeDoc{Title: "测试培养方案", ChunkCount: 2}
	if err := testDB.Create(doc).Error; err != nil {
		t.Fatalf("创建知识文档失败: %v", err)
	}
	source := "测试培养方案.md"
	chunks := []model.KnowledgeChunk{
		{DocID: doc.ID, ChunkIndex: 0, Title: "通识教育课程", Content: "通识教育课程要求 51 学分，其中必修 39 学分。", Source: &source, Status: "approved", Scope: "global"},
		{DocID: doc.ID, ChunkIndex: 1, Title: "专业课程", Content: "专业课程要求 39 学分，其中专业选修 28 学分。", Source: &source, Status: "approved", Scope: "global"},
	}
	if err := testDB.Create(&chunks).Error; err != nil {
		t.Fatalf("创建知识切片失败: %v", err)
	}
	t.Cleanup(func() {
		testDB.Exec("DELETE FROM knowledge_chunk WHERE doc_id = ?", doc.ID)
		testDB.Exec("DELETE FROM knowledge_doc WHERE id = ?", doc.ID)
	})

	svc := service.NewRAGService(repository.NewKnowledgeChunkRepo(testDB), service.RAGOptions{
		Config: config.RAG{Enabled: true, TopK: 2, MinScore: 0.01},
	})
	hits, err := svc.Search(ctx, "通识教育课程要求多少学分", service.RAGFilter{})
	if err != nil {
		t.Fatalf("检索失败: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("没有检索结果")
	}
	if hits[0].Title != "通识教育课程" {
		t.Fatalf("Top1 应为通识教育课程，实际 %s", hits[0].Title)
	}
}
