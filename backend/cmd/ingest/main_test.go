package main

import (
	"context"
	"testing"

	"sjqu-course-planner/internal/knowledge"
	"sjqu-course-planner/internal/model"
)

func testMeta() docMeta {
	return docMeta{Scope: "major:1:grade:2023", DocType: "培养方案", Status: "approved", Hash: "m1"}
}

func TestShouldSkipUnchanged(t *testing.T) {
	list := []knowledge.Chunk{
		{Section: "概述", SectionPath: "概述", Content: "总学分 165", ContentHash: "h1"},
	}
	doc := model.KnowledgeDoc{ContentHash: knowledge.HashChunks(list), MetaHash: "m1"}
	existing := []existingDoc{{Doc: doc, Chunks: 1, Vectors: 0}}

	skip, reason := shouldSkip(context.Background(), "培养方案.md", list, existing, testMeta(), nil, nil, false, false, false)
	if !skip {
		t.Fatalf("应判定未变，实际: %s", reason)
	}
}

func TestShouldSkipHashChanged(t *testing.T) {
	list := []knowledge.Chunk{{Section: "概述", Content: "总学分 170", ContentHash: "h2"}}
	doc := model.KnowledgeDoc{ContentHash: "old", MetaHash: "m1"}
	existing := []existingDoc{{Doc: doc, Chunks: 1}}

	skip, _ := shouldSkip(context.Background(), "培养方案.md", list, existing, testMeta(), nil, nil, false, false, false)
	if skip {
		t.Fatal("内容指纹变化不应跳过")
	}
}

func TestShouldSkipMetaChanged(t *testing.T) {
	list := []knowledge.Chunk{{Section: "概述", Content: "总学分 165", ContentHash: "h1"}}
	doc := model.KnowledgeDoc{ContentHash: knowledge.HashChunks(list), MetaHash: "old"}
	existing := []existingDoc{{Doc: doc, Chunks: 1}}

	skip, _ := shouldSkip(context.Background(), "培养方案.md", list, existing, testMeta(), nil, nil, false, false, false)
	if skip {
		t.Fatal("元数据指纹变化不应跳过")
	}
}

func TestShouldSkipForce(t *testing.T) {
	list := []knowledge.Chunk{{Section: "概述", Content: "总学分 165", ContentHash: "h1"}}
	doc := model.KnowledgeDoc{ContentHash: knowledge.HashChunks(list), MetaHash: "m1"}
	existing := []existingDoc{{Doc: doc, Chunks: 1}}

	skip, _ := shouldSkip(context.Background(), "培养方案.md", list, existing, testMeta(), nil, nil, false, true, false)
	if skip {
		t.Fatal("--force 不应跳过")
	}
}

func TestMissingSources(t *testing.T) {
	existing := map[string][]existingDoc{
		"培养方案.md": {},
		"旧规则.md":  {},
	}
	bySource := map[string][]knowledge.Chunk{
		"培养方案.md": {},
	}
	missing := missingSources(existing, bySource)
	if len(missing) != 1 || missing[0] != "旧规则.md" {
		t.Fatalf("missing = %v", missing)
	}
}
