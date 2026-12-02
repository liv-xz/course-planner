package vector

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sjqu-course-planner/internal/config"
)

func TestQdrantGetCollectionDimension(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":{"config":{"params":{"vectors":{"size":512,"distance":"Cosine"}}}}}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	dim, exists, err := c.GetCollectionDimension(context.Background())
	if err != nil {
		t.Fatalf("GetCollectionDimension 失败: %v", err)
	}
	if !exists || dim != 512 {
		t.Fatalf("维度解析不符: exists=%v dim=%d", exists, dim)
	}
}

func TestQdrantGetCollectionDimensionNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	dim, exists, err := c.GetCollectionDimension(context.Background())
	if err != nil {
		t.Fatalf("不存在时不应报错: %v", err)
	}
	if exists || dim != 0 {
		t.Fatalf("不存在时应返回 exists=false dim=0，实际 exists=%v dim=%d", exists, dim)
	}
}

func TestQdrantGetCollectionDimensionUnknownFormat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":{"config":{"params":{"vectors":{}}}}}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	if _, exists, err := c.GetCollectionDimension(context.Background()); err == nil || !exists {
		t.Fatalf("未知维度格式应报错，实际 exists=%v err=%v", exists, err)
	}
}

func TestQdrantEnsurePayloadIndexes(t *testing.T) {
	fields := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || !strings.HasSuffix(r.URL.Path, "/index") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body struct {
			FieldName string `json:"field_name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.FieldName != "" {
			fields[body.FieldName] = true
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":true}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	if err := c.EnsurePayloadIndexes(context.Background()); err != nil {
		t.Fatalf("EnsurePayloadIndexes 失败: %v", err)
	}
	for _, field := range []string{"scope", "doc_type", "status", "major_id", "grade"} {
		if !fields[field] {
			t.Errorf("缺少 payload 索引: %s", field)
		}
	}
}

func TestQdrantSearchFilter(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/points/search") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":[]}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	_, err := c.SearchFiltered(context.Background(), []float64{0.1, 0.2}, 3, SearchFilter{
		Scopes:  []string{"global", "major:1:grade:2023"},
		DocType: "培养方案",
		Status:  "approved",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"status"`, `"doc_type"`, `"scope"`, `"any"`, "global", "major:1:grade:2023"} {
		if !strings.Contains(body, want) {
			t.Fatalf("检索请求缺少 %s: %s", want, body)
		}
	}
}

func TestQdrantCountBySource(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/points/count") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":{"count":7}}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	count, err := c.CountBySource(context.Background(), "培养方案.md")
	if err != nil {
		t.Fatalf("CountBySource 失败: %v", err)
	}
	if count != 7 {
		t.Fatalf("count = %d", count)
	}
	if !strings.Contains(body, `"source"`) || !strings.Contains(body, "培养方案.md") {
		t.Fatalf("统计请求缺少 source filter: %s", body)
	}
}

func TestQdrantDeleteBySource(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/points/delete") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"result":{"status":"completed"}}`))
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	if err := c.DeleteBySource(context.Background(), "培养方案.md"); err != nil {
		t.Fatalf("DeleteBySource 失败: %v", err)
	}
	if !strings.Contains(body, `"source"`) || !strings.Contains(body, "培养方案.md") {
		t.Fatalf("删除请求缺少 source filter: %s", body)
	}
	if !strings.Contains(body, `"filter"`) || !strings.Contains(body, `"must"`) {
		t.Fatalf("删除请求缺少 filter 结构: %s", body)
	}
}

func TestQdrantEnsureUpsertSearch(t *testing.T) {
	var created bool
	var upsertBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/collections/"):
			if !created {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"status":"not found"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":{}}`))
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/collections/test"):
			created = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":true}`))
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/points"):
			b, _ := io.ReadAll(r.Body)
			upsertBody = string(b)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":{"status":"completed"}}`))
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/points/search"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"result":[{"id":7,"score":0.91,"payload":{"chunk_id":7,"doc_id":1,"title":"通识教育课程","content":"通识教育课程要求 51 学分","source":"培养方案.md","section":"通识教育课程"}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	c := NewClient(config.Qdrant{BaseURL: server.URL, Collection: "test", TimeoutSeconds: 5})
	ctx := context.Background()
	if err := c.EnsureCollection(ctx, 4); err != nil {
		t.Fatalf("EnsureCollection 失败: %v", err)
	}
	if err := c.Upsert(ctx, []Point{{ID: 7, Vector: []float64{1, 0, 0, 0}, Payload: map[string]any{"chunk_id": 7}}}); err != nil {
		t.Fatalf("Upsert 失败: %v", err)
	}
	if !strings.Contains(upsertBody, `"id":7`) {
		t.Fatalf("Upsert 请求体不符: %s", upsertBody)
	}
	hits, err := c.Search(ctx, []float64{1, 0, 0, 0}, 3)
	if err != nil {
		t.Fatalf("Search 失败: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != 7 || hits[0].Score != 0.91 {
		t.Fatalf("Search 结果不符: %+v", hits)
	}
	payload, _ := json.Marshal(hits[0].Payload)
	if !strings.Contains(string(payload), "通识教育课程") {
		t.Fatalf("payload 不符: %s", string(payload))
	}
}
