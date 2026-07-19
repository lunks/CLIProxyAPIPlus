package claude

import (
	"context"
	"testing"

	"github.com/tidwall/gjson"
)

func TestConvertCodexResponseToClaudeNonStream_ReasoningSkipped(t *testing.T) {
	input := []byte(`{"type":"response.completed","response":{"id":"resp_1","model":"gpt-5.3-codex","stop_reason":"stop","usage":{"input_tokens":10,"output_tokens":5},"output":[{"type":"reasoning","summary":[{"type":"summary_text","text":"Let me think..."}]},{"type":"message","content":[{"type":"output_text","text":"Answer."}]}]}}`)
	result := ConvertCodexResponseToClaudeNonStream(context.Background(), "", nil, nil, input, nil)
	parsed := gjson.Parse(result)
	content := parsed.Get("content").Array()
	if len(content) != 1 {
		t.Fatalf("expected 1 content block (reasoning stripped), got %d: %s", len(content), result)
	}
	if content[0].Get("type").String() != "text" {
		t.Errorf("expected block type=text, got %s", content[0].Get("type").String())
	}
	if content[0].Get("text").String() != "Answer." {
		t.Errorf("expected text='Answer.', got %s", content[0].Get("text").String())
	}
}
