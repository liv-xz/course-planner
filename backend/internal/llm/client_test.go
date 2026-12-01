package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sjqu-course-planner/internal/config"
)

func TestChatStreamParsesDeltasAndToolCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("请求路径不符: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"role\":\"assistant\",\"content\":\"你\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"type\":\"function\",\"function\":{\"name\":\"audit_\"}}]}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"name\":\"credit_gap\",\"arguments\":\"{}\"}}]}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	client := NewClient(config.LLM{
		Enabled: true, BaseURL: server.URL + "/v1", APIKey: "test-key",
		Model: "test-model", Stream: true,
	})
	var deltas strings.Builder
	msg, err := client.ChatStream(context.Background(),
		[]Message{{Role: "user", Content: "hi"}}, nil,
		func(delta string) { deltas.WriteString(delta) },
	)
	if err != nil {
		t.Fatalf("流式调用失败: %v", err)
	}
	if deltas.String() != "你好" || msg.Content != "你好" {
		t.Fatalf("文本增量不符: deltas=%q content=%q", deltas.String(), msg.Content)
	}
	if len(msg.ToolCalls) != 1 {
		t.Fatalf("工具调用数量不符: %d", len(msg.ToolCalls))
	}
	tc := msg.ToolCalls[0]
	if tc.ID != "call_1" || tc.Type != "function" || tc.Function.Name != "audit_credit_gap" || tc.Function.Arguments != "{}" {
		t.Fatalf("工具调用解析不符: %+v", tc)
	}
}
