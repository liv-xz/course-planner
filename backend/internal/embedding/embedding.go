package embedding

import (
	"context"
	"fmt"
	"strings"
	"time"

	"sjqu-course-planner/internal/config"
)

// Embedder 文本向量化接口
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float64, error)
	Dimension() int
	Name() string
}

// New 根据配置创建 embedding 客户端
func New(cfg config.Embedding) (Embedder, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
	case "", "local":
		dim := cfg.Dimension
		if dim <= 0 {
			dim = 512
		}
		return NewLocalHash(dim), nil
	case "openai":
		if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.APIKey) == "" {
			return nil, fmt.Errorf("openai embedding 需要 base_url 和 api_key")
		}
		dim := cfg.Dimension
		if dim <= 0 {
			dim = 1536
		}
		batch := cfg.BatchSize
		if batch <= 0 {
			batch = 16
		}
		timeout := cfg.TimeoutSeconds
		if timeout <= 0 {
			timeout = 30
		}
		return NewOpenAI(cfg.BaseURL, cfg.APIKey, cfg.Model, dim, batch, time.Duration(timeout)*time.Second), nil
	default:
		return nil, fmt.Errorf("不支持的 embedding provider: %s", cfg.Provider)
	}
}
