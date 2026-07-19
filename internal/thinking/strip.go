// Package thinking provides unified thinking configuration processing.
package thinking

import (
	"fmt"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// StripThinkingConfig removes thinking configuration fields from request body.
//
// This function is used when a model doesn't support thinking but the request
// contains thinking configuration. The configuration is silently removed to
// prevent upstream API errors.
//
// Parameters:
//   - body: Original request body JSON
//   - provider: Provider name (determines which fields to strip)
//
// Returns:
//   - Modified request body JSON with thinking configuration removed
//   - Original body is returned unchanged if:
//   - body is empty or invalid JSON
//   - provider is unknown
//   - no thinking configuration found
func StripThinkingConfig(body []byte, provider string) []byte {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return body
	}

	var paths []string
	switch provider {
	case "claude":
		paths = []string{"thinking", "output_config.effort"}
	case "gemini":
		paths = []string{"generationConfig.thinkingConfig"}
	case "gemini-cli", "antigravity":
		paths = []string{"request.generationConfig.thinkingConfig"}
	case "openai":
		paths = []string{"reasoning_effort"}
	case "kimi":
		paths = []string{
			"reasoning_effort",
			"thinking",
		}
	case "codex":
		paths = []string{"reasoning.effort"}
	case "iflow":
		paths = []string{
			"chat_template_kwargs.enable_thinking",
			"chat_template_kwargs.clear_thinking",
			"reasoning_split",
			"reasoning_effort",
		}
	default:
		return body
	}

	result := body
	for _, path := range paths {
		result, _ = sjson.DeleteBytes(result, path)
	}

	// Avoid leaving an empty output_config object for Claude when effort was the only field.
	if provider == "claude" {
		if oc := gjson.GetBytes(result, "output_config"); oc.Exists() && oc.IsObject() && len(oc.Map()) == 0 {
			result, _ = sjson.DeleteBytes(result, "output_config")
		}
	}
	return result
}

// StripInvalidContentBlocks removes content blocks that would fail Claude API validation:
//   - text blocks with empty "text" field
//   - tool_use blocks with empty "name" field
//
// Operates on messages[].content[] in a Claude API request body.
// On invalid JSON or missing messages, the original body is returned unchanged.
func StripInvalidContentBlocks(body []byte) []byte {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return body
	}

	messages := gjson.GetBytes(body, "messages")
	if !messages.Exists() || !messages.IsArray() {
		return body
	}

	result := body
	messages.ForEach(func(mi, msg gjson.Result) bool {
		content := msg.Get("content")
		if !content.Exists() || !content.IsArray() {
			return true
		}

		var toDelete []int
		content.ForEach(func(ci, part gjson.Result) bool {
			switch part.Get("type").String() {
			case "text":
				if strings.TrimSpace(part.Get("text").String()) == "" {
					toDelete = append(toDelete, int(ci.Int()))
				}
			case "tool_use":
				if strings.TrimSpace(part.Get("name").String()) == "" {
					toDelete = append(toDelete, int(ci.Int()))
				}
			}
			return true
		})

		for i := len(toDelete) - 1; i >= 0; i-- {
			idx := toDelete[i]
			path := fmt.Sprintf("messages.%d.content.%d", int(mi.Int()), idx)
			result, _ = sjson.DeleteBytes(result, path)
		}
		return true
	})

	return result
}

// StripInvalidThinkingBlocks removes thinking blocks with empty or missing signatures
// from messages[].content[] in a Claude API request body.
// Only thinking blocks are affected — text, tool_use, tool_result, redacted_thinking
// and all other content types are preserved as-is.
// On invalid JSON or missing messages, the original body is returned unchanged.
func StripInvalidThinkingBlocks(body []byte) []byte {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return body
	}

	messages := gjson.GetBytes(body, "messages")
	if !messages.Exists() || !messages.IsArray() {
		return body
	}

	result := body
	messages.ForEach(func(mi, msg gjson.Result) bool {
		content := msg.Get("content")
		if !content.Exists() || !content.IsArray() {
			return true
		}

		var toDelete []int
		content.ForEach(func(ci, part gjson.Result) bool {
			if part.Get("type").String() == "thinking" {
				sig := strings.TrimSpace(part.Get("signature").String())
				if sig == "" {
					toDelete = append(toDelete, int(ci.Int()))
				}
			}
			return true
		})

		for i := len(toDelete) - 1; i >= 0; i-- {
			idx := toDelete[i]
			path := fmt.Sprintf("messages.%d.content.%d", int(mi.Int()), idx)
			result, _ = sjson.DeleteBytes(result, path)
		}
		return true
	})

	return result
}
