package embedding

import (
	"context"
	"math"
	"testing"
)

func TestLocalHashEmbed(t *testing.T) {
	e := NewLocalHash(256)
	ctx := context.Background()
	vecs, err := e.Embed(ctx, []string{
		"通识教育课程要求 51 学分",
		"通识教育课程要求 51 学分",
		"数据结构的先修课程是程序设计基础",
	})
	if err != nil {
		t.Fatalf("embed 失败: %v", err)
	}
	if len(vecs) != 3 || len(vecs[0]) != 256 {
		t.Fatalf("向量数量或维度不符: %d, %d", len(vecs), len(vecs[0]))
	}
	if got := Cosine(vecs[0], vecs[1]); math.Abs(got-1) > 1e-9 {
		t.Fatalf("相同文本余弦相似度应接近 1，实际 %.4f", got)
	}
	if got := Cosine(vecs[0], vecs[2]); got > 0.9 {
		t.Fatalf("不同文本相似度不应过高，实际 %.4f", got)
	}
}
