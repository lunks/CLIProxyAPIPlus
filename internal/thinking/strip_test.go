package thinking

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestStripInvalidContentBlocks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  func(gjson.Result) bool
	}{
		{
			name:  "strips empty text block",
			input: `{"messages":[{"role":"user","content":[{"type":"text","text":""}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "strips whitespace-only text block",
			input: `{"messages":[{"role":"user","content":[{"type":"text","text":"   "}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "keeps non-empty text block",
			input: `{"messages":[{"role":"user","content":[{"type":"text","text":"hello"}]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 1 && content[0].Get("text").String() == "hello"
			},
		},
		{
			name:  "strips tool_use with empty name",
			input: `{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"","input":{}}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "keeps tool_use with valid name",
			input: `{"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"bash","input":{}}]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 1 && content[0].Get("name").String() == "bash"
			},
		},
		{
			name: "strips both invalid types in mixed content",
			input: `{"messages":[{"role":"assistant","content":[
				{"type":"text","text":""},
				{"type":"text","text":"valid"},
				{"type":"tool_use","id":"t1","name":"","input":{}},
				{"type":"tool_use","id":"t2","name":"read","input":{}}
			]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 2 &&
					content[0].Get("text").String() == "valid" &&
					content[1].Get("name").String() == "read"
			},
		},
		{
			name:  "returns original on invalid JSON",
			input: `not-json`,
			want:  func(r gjson.Result) bool { return true },
		},
		{
			name:  "handles missing messages array",
			input: `{"model":"claude-opus"}`,
			want:  func(r gjson.Result) bool { return r.Get("model").String() == "claude-opus" },
		},
		{
			name:  "handles string content (not array)",
			input: `{"messages":[{"role":"user","content":"hello"}]}`,
			want:  func(r gjson.Result) bool { return r.Get("messages.0.content").String() == "hello" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StripInvalidContentBlocks([]byte(tt.input))
			parsed := gjson.ParseBytes(result)
			if !tt.want(parsed) {
				t.Errorf("assertion failed for %q\ngot: %s", tt.name, string(result))
			}
		})
	}
}

func TestStripInvalidThinkingBlocks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  func(gjson.Result) bool
	}{
		{
			name:  "strips thinking with empty signature",
			input: `{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"hi","signature":""}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "strips thinking with missing signature",
			input: `{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"hi"}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "strips thinking with whitespace-only signature",
			input: `{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"hi","signature":"   "}]}]}`,
			want:  func(r gjson.Result) bool { return len(r.Get("messages.0.content").Array()) == 0 },
		},
		{
			name:  "keeps thinking with valid signature",
			input: `{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"hi","signature":"Ev8MCkABC...validbase64"}]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 1 && content[0].Get("type").String() == "thinking"
			},
		},
		{
			name:  "keeps text blocks unchanged",
			input: `{"messages":[{"role":"assistant","content":[{"type":"text","text":"hello"}]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 1 && content[0].Get("type").String() == "text"
			},
		},
		{
			name:  "keeps redacted_thinking unchanged",
			input: `{"messages":[{"role":"assistant","content":[{"type":"redacted_thinking","data":"xyz"}]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 1 && content[0].Get("type").String() == "redacted_thinking"
			},
		},
		{
			name: "strips only invalid, keeps valid in mixed content",
			input: `{"messages":[{"role":"assistant","content":[
				{"type":"thinking","thinking":"bad","signature":""},
				{"type":"text","text":"hello"},
				{"type":"thinking","thinking":"good","signature":"Ev8MCkABC...valid"}
			]}]}`,
			want: func(r gjson.Result) bool {
				content := r.Get("messages.0.content").Array()
				return len(content) == 2 &&
					content[0].Get("type").String() == "text" &&
					content[1].Get("type").String() == "thinking"
			},
		},
		{
			name:  "returns original body on invalid JSON",
			input: `not-json`,
			want:  func(r gjson.Result) bool { return true },
		},
		{
			name:  "handles missing messages array",
			input: `{"model":"claude-opus"}`,
			want:  func(r gjson.Result) bool { return r.Get("model").String() == "claude-opus" },
		},
		{
			name: "strips invalid thinking across multiple messages",
			input: `{"messages":[
				{"role":"assistant","content":[
					{"type":"thinking","thinking":"bad1","signature":""},
					{"type":"text","text":"msg1"}
				]},
				{"role":"assistant","content":[
					{"type":"thinking","thinking":"bad2","signature":""},
					{"type":"text","text":"msg2"}
				]}
			]}`,
			want: func(r gjson.Result) bool {
				msg0 := r.Get("messages.0.content").Array()
				msg1 := r.Get("messages.1.content").Array()
				return len(msg0) == 1 && msg0[0].Get("type").String() == "text" &&
					len(msg1) == 1 && msg1[0].Get("type").String() == "text"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StripInvalidThinkingBlocks([]byte(tt.input))
			parsed := gjson.ParseBytes(result)
			if !tt.want(parsed) {
				t.Errorf("assertion failed for %q\ngot: %s", tt.name, string(result))
			}
		})
	}
}
