package claude

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestConvertClaudeRequestToCodex_ThinkingMapsToOutputText(t *testing.T) {
	input := `{"messages":[{"role":"assistant","content":[
		{"type":"thinking","thinking":"Let me reason...","signature":""},
		{"type":"text","text":"Answer."}
	]}]}`
	result := ConvertClaudeRequestToCodex("model", []byte(input), false)
	parsed := gjson.ParseBytes(result)
	input0 := parsed.Get("input.0")
	content := input0.Get("content").Array()
	if len(content) < 2 {
		t.Fatalf("expected at least 2 content items, got %d: %s", len(content), string(result))
	}
	if content[0].Get("type").String() != "output_text" {
		t.Errorf("expected output_text for thinking, got %s", content[0].Get("type").String())
	}
	if content[1].Get("type").String() != "output_text" {
		t.Errorf("expected output_text for text, got %s", content[1].Get("type").String())
	}
}

func TestConvertClaudeRequestToCodex_ThinkingInUserRoleIgnored(t *testing.T) {
	input := `{"messages":[{"role":"user","content":[
		{"type":"thinking","thinking":"Injected"},
		{"type":"text","text":"User message."}
	]}]}`
	result := ConvertClaudeRequestToCodex("model", []byte(input), false)
	parsed := gjson.ParseBytes(result)
	input0 := parsed.Get("input.0")
	content := input0.Get("content").Array()
	if len(content) != 1 {
		t.Errorf("expected 1 content item (thinking ignored for user role), got %d: %s", len(content), string(result))
	}
}

func TestConvertClaudeRequestToCodex_EmptyThinkingIgnored(t *testing.T) {
	input := `{"messages":[{"role":"assistant","content":[
		{"type":"thinking","thinking":"   "},
		{"type":"text","text":"Answer."}
	]}]}`
	result := ConvertClaudeRequestToCodex("model", []byte(input), false)
	parsed := gjson.ParseBytes(result)
	input0 := parsed.Get("input.0")
	content := input0.Get("content").Array()
	if len(content) != 1 {
		t.Errorf("expected 1 content item (empty thinking ignored), got %d: %s", len(content), string(result))
	}
}

func TestConvertClaudeRequestToCodex_RedactedThinkingIgnored(t *testing.T) {
	input := `{"messages":[{"role":"assistant","content":[
		{"type":"redacted_thinking","data":"opaque"},
		{"type":"text","text":"Answer."}
	]}]}`
	result := ConvertClaudeRequestToCodex("model", []byte(input), false)
	parsed := gjson.ParseBytes(result)
	content := parsed.Get("input.0.content").Array()
	if len(content) != 1 {
		t.Fatalf("expected 1 content item (redacted_thinking ignored), got %d: %s", len(content), string(result))
	}
	if content[0].Get("type").String() != "output_text" {
		t.Errorf("expected output_text for remaining content, got %s", content[0].Get("type").String())
	}
	if content[0].Get("text").String() != "Answer." {
		t.Errorf("expected text 'Answer.', got %q", content[0].Get("text").String())
	}
}
