package claude

import (
	"context"
	"testing"

	"github.com/tidwall/gjson"
)

func TestConvertCodexResponseToClaudeNonStream_ReasoningBecomesThinking(t *testing.T) {
	input := []byte(`{"type":"response.completed","response":{"id":"resp_1","model":"gpt-5.3-codex","stop_reason":"stop","usage":{"input_tokens":10,"output_tokens":5},"output":[{"type":"reasoning","summary":[{"type":"summary_text","text":"Let me think..."}]},{"type":"message","content":[{"type":"output_text","text":"Answer."}]}]}}`)
	result := ConvertCodexResponseToClaudeNonStream(context.Background(), "", nil, nil, input, nil)
	parsed := gjson.Parse(result)
	content := parsed.Get("content").Array()
	if len(content) < 2 {
		t.Fatalf("expected at least 2 content blocks, got %d: %s", len(content), result)
	}
	if content[0].Get("type").String() != "thinking" {
		t.Errorf("expected first block type=thinking, got %s", content[0].Get("type").String())
	}
	if content[1].Get("type").String() != "text" {
		t.Errorf("expected second block type=text, got %s", content[1].Get("type").String())
	}
}
