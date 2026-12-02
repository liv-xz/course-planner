package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sjqu-course-planner/internal/config"
)

type Point struct {
	ID      uint64         `json:"id"`
	Vector  []float64      `json:"vector"`
	Payload map[string]any `json:"payload,omitempty"`
}

type SearchHit struct {
	ID      uint64         `json:"id"`
	Score   float64        `json:"score"`
	Payload map[string]any `json:"payload"`
}

type Client struct {
	baseURL    string
	apiKey     string
	collection string
	http       *http.Client
}

func NewClient(cfg config.Qdrant) *Client {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = "http://127.0.0.1:6333"
	}
	collection := strings.TrimSpace(cfg.Collection)
	if collection == "" {
		collection = "course_planner_knowledge"
	}
	timeout := cfg.TimeoutSeconds
	if timeout <= 0 {
		timeout = 10
	}
	return &Client{
		baseURL:    base,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		collection: collection,
		http:       &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}
}

func (c *Client) Collection() string { return c.collection }

func (c *Client) EnsureCollection(ctx context.Context, dim int) error {
	status, _, err := c.do(ctx, http.MethodGet, "/collections/"+c.collection, nil)
	if err != nil {
		return err
	}
	if status == http.StatusOK {
		return nil
	}
	if status != http.StatusNotFound {
		return fmt.Errorf("检查 Qdrant collection 失败: status=%d", status)
	}
	return c.createCollection(ctx, dim)
}

func (c *Client) RecreateCollection(ctx context.Context, dim int) error {
	status, _, err := c.do(ctx, http.MethodDelete, "/collections/"+c.collection, nil)
	if err != nil {
		return err
	}
	if status != http.StatusOK && status != http.StatusNotFound {
		return fmt.Errorf("删除 Qdrant collection 失败: status=%d", status)
	}
	return c.createCollection(ctx, dim)
}

func (c *Client) createCollection(ctx context.Context, dim int) error {
	if dim <= 0 {
		return fmt.Errorf("Qdrant 向量维度必须大于 0")
	}
	body := map[string]any{
		"vectors": map[string]any{
			"size":     dim,
			"distance": "Cosine",
		},
	}
	status, raw, err := c.do(ctx, http.MethodPut, "/collections/"+c.collection, body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("创建 Qdrant collection 失败: status=%d body=%s", status, string(raw))
	}
	return nil
}

// EnsurePayloadIndexes 创建知识库过滤需要的 payload 索引，重复执行是幂等的。
func (c *Client) EnsurePayloadIndexes(ctx context.Context) error {
	indexes := []struct {
		field  string
		schema string
	}{
		{"scope", "keyword"},
		{"doc_type", "keyword"},
		{"status", "keyword"},
		{"major_id", "integer"},
		{"grade", "keyword"},
	}
	for _, idx := range indexes {
		body := map[string]any{
			"field_name":   idx.field,
			"field_schema": idx.schema,
		}
		status, raw, err := c.do(ctx, http.MethodPut, "/collections/"+c.collection+"/index?wait=true", body)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return fmt.Errorf("创建 Qdrant payload 索引 %s 失败: status=%d body=%s", idx.field, status, string(raw))
		}
	}
	return nil
}

// GetCollectionDimension 返回已有 collection 的向量维度。
// exists=false 表示 collection 不存在。
func (c *Client) GetCollectionDimension(ctx context.Context) (int, bool, error) {
	status, raw, err := c.do(ctx, http.MethodGet, "/collections/"+c.collection, nil)
	if err != nil {
		return 0, false, err
	}
	if status == http.StatusNotFound {
		return 0, false, nil
	}
	if status < 200 || status >= 300 {
		return 0, false, fmt.Errorf("读取 Qdrant collection 失败: status=%d body=%s", status, string(raw))
	}
	var parsed struct {
		Result struct {
			Config struct {
				Params struct {
					Vectors json.RawMessage `json:"vectors"`
				} `json:"params"`
			} `json:"config"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, true, fmt.Errorf("解析 Qdrant collection 失败: %w", err)
	}
	vectorCfg := parsed.Result.Config.Params.Vectors
	var single struct {
		Size int `json:"size"`
	}
	if err := json.Unmarshal(vectorCfg, &single); err == nil && single.Size > 0 {
		return single.Size, true, nil
	}
	var named map[string]struct {
		Size int `json:"size"`
	}
	if err := json.Unmarshal(vectorCfg, &named); err == nil {
		for _, v := range named {
			if v.Size > 0 {
				return v.Size, true, nil
			}
		}
	}
	return 0, true, fmt.Errorf("无法从 Qdrant collection 读取向量维度")
}

// CountBySource 统计某个知识来源的向量点数量。
func (c *Client) CountBySource(ctx context.Context, source string) (uint64, error) {
	body := map[string]any{
		"exact": true,
		"filter": map[string]any{
			"must": []any{
				map[string]any{
					"key":   "source",
					"match": map[string]any{"value": source},
				},
			},
		},
	}
	status, raw, err := c.do(ctx, http.MethodPost, "/collections/"+c.collection+"/points/count", body)
	if err != nil {
		return 0, err
	}
	if status < 200 || status >= 300 {
		return 0, fmt.Errorf("统计 Qdrant 向量失败: status=%d body=%s", status, string(raw))
	}
	var parsed struct {
		Result struct {
			Count uint64 `json:"count"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, fmt.Errorf("解析 Qdrant 统计响应失败: %w", err)
	}
	return parsed.Result.Count, nil
}

// DeleteBySource 删除某个知识来源的全部向量点。
func (c *Client) DeleteBySource(ctx context.Context, source string) error {
	body := map[string]any{
		"filter": map[string]any{
			"must": []any{
				map[string]any{
					"key":   "source",
					"match": map[string]any{"value": source},
				},
			},
		},
	}
	status, raw, err := c.do(ctx, http.MethodPost, "/collections/"+c.collection+"/points/delete?wait=true", body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("删除 Qdrant 向量失败: status=%d body=%s", status, string(raw))
	}
	return nil
}

func (c *Client) Upsert(ctx context.Context, points []Point) error {
	if len(points) == 0 {
		return nil
	}
	body := map[string]any{"points": points}
	status, raw, err := c.do(ctx, http.MethodPut, "/collections/"+c.collection+"/points?wait=true", body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("写入 Qdrant 失败: status=%d body=%s", status, string(raw))
	}
	return nil
}

// SearchFilter 知识检索的过滤条件。
type SearchFilter struct {
	Scopes  []string
	DocType string
	Status  string
}

func (f SearchFilter) qdrantFilter() map[string]any {
	must := make([]any, 0, 3)
	if f.Status != "" {
		must = append(must, map[string]any{
			"key":   "status",
			"match": map[string]any{"value": f.Status},
		})
	}
	if f.DocType != "" {
		must = append(must, map[string]any{
			"key":   "doc_type",
			"match": map[string]any{"value": f.DocType},
		})
	}
	if len(f.Scopes) > 0 {
		must = append(must, map[string]any{
			"key":   "scope",
			"match": map[string]any{"any": f.Scopes},
		})
	}
	if len(must) == 0 {
		return nil
	}
	return map[string]any{"must": must}
}

func (c *Client) Search(ctx context.Context, vector []float64, topK int) ([]SearchHit, error) {
	return c.SearchFiltered(ctx, vector, topK, SearchFilter{})
}

func (c *Client) SearchFiltered(ctx context.Context, vector []float64, topK int, filter SearchFilter) ([]SearchHit, error) {
	if topK <= 0 {
		topK = 5
	}
	body := map[string]any{
		"vector":       vector,
		"limit":        topK,
		"with_payload": true,
	}
	if f := filter.qdrantFilter(); f != nil {
		body["filter"] = f
	}
	status, raw, err := c.do(ctx, http.MethodPost, "/collections/"+c.collection+"/points/search", body)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("Qdrant 检索失败: status=%d body=%s", status, string(raw))
	}
	var parsed struct {
		Result []SearchHit `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("解析 Qdrant 响应失败: %w", err)
	}
	return parsed.Result, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("api-key", c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, nil
}
