package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Message roles mirror a typical chat completion API.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"` // tool name when RoleTool
}

type ToolDef struct {
	Name        string
	Description string
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]any
}

type CompletionRequest struct {
	Messages []Message
	Tools    []ToolDef
}

type CompletionResponse struct {
	Content   string
	ToolCalls []ToolCall
}

// Model is what a real LLM API would implement.
type Model interface {
	Complete(req CompletionRequest) (CompletionResponse, error)
}

// FakeModel is a rule-based stand-in for an LLM.
// It "decides" tool calls from simple prompt patterns, then summarizes tool results.
type FakeModel struct {
	callSeq int
}

func NewFakeModel() *FakeModel {
	return &FakeModel{}
}

func (m *FakeModel) Complete(req CompletionRequest) (CompletionResponse, error) {
	// If the last message(s) are tool results, produce a final answer.
	if hasToolResults(req.Messages) {
		return CompletionResponse{
			Content: summarizeToolResults(req.Messages),
		}, nil
	}

	user := lastUserContent(req.Messages)
	if user == "" {
		return CompletionResponse{Content: "I need a user message to work with."}, nil
	}

	lower := strings.ToLower(user)
	available := toolSet(req.Tools)

	// Pattern → tool call(s). Order matters: more specific first.
	switch {
	case strings.Contains(lower, "create") || strings.Contains(lower, "write") || strings.Contains(lower, "save"):
		if !available["create_file"] {
			return CompletionResponse{Content: "create_file tool is not available."}, nil
		}
		filename, content := parseCreate(user)
		m.callSeq++
		return CompletionResponse{
			ToolCalls: []ToolCall{{
				ID:   fmt.Sprintf("call_%d", m.callSeq),
				Name: "create_file",
				Arguments: map[string]any{
					"filename": filename,
					"content":  content,
				},
			}},
		}, nil

	case strings.Contains(lower, "search") || strings.Contains(lower, "find") || strings.Contains(lower, "look for"):
		if !available["search_file"] {
			return CompletionResponse{Content: "search_file tool is not available."}, nil
		}
		keyword := parseKeyword(user)
		m.callSeq++
		return CompletionResponse{
			ToolCalls: []ToolCall{{
				ID:   fmt.Sprintf("call_%d", m.callSeq),
				Name: "search_file",
				Arguments: map[string]any{
					"keyword": keyword,
				},
			}},
		}, nil

	case strings.Contains(lower, "list") && strings.Contains(lower, "resource"):
		// Host exposes resources via MCP directly; fake model asks host to list via a pseudo-step.
		// For tools-only loop we answer in text and let host optionally enrich.
		return CompletionResponse{
			Content: "I would list MCP resources next. Ask the host to call resources/list, or say: search for Hello",
		}, nil

	default:
		return CompletionResponse{
			Content: fmt.Sprintf(
				"Fake model received: %q\nTry: \"search for Hello\" or \"create notes.txt with hello world\"",
				user,
			),
		}, nil
	}
}

func hasToolResults(msgs []Message) bool {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == RoleTool {
			return true
		}
		if msgs[i].Role == RoleUser || msgs[i].Role == RoleSystem {
			break
		}
	}
	return false
}

func lastUserContent(msgs []Message) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == RoleUser {
			return msgs[i].Content
		}
	}
	return ""
}

func toolSet(tools []ToolDef) map[string]bool {
	m := make(map[string]bool, len(tools))
	for _, t := range tools {
		m[t.Name] = true
	}
	return m
}

func summarizeToolResults(msgs []Message) string {
	var b strings.Builder
	b.WriteString("Fake model final answer (from tool results):\n")
	for _, msg := range msgs {
		if msg.Role != RoleTool {
			continue
		}
		name := msg.Name
		if name == "" {
			name = "tool"
		}
		b.WriteString(fmt.Sprintf("\n• %s → %s\n", name, strings.TrimSpace(msg.Content)))
	}
	return b.String()
}

var (
	reCreateQuoted = regexp.MustCompile(`(?i)(?:create|write|save)\s+(\S+?)(?:\s+with\s+|\s*:\s*|\s+)(.+)$`)
	reKeyword      = regexp.MustCompile(`(?i)(?:search|find|look for)\s+(?:for\s+)?["']?(.+?)["']?\s*$`)
)

func parseCreate(user string) (filename, content string) {
	filename = "untitled.txt"
	content = user

	if m := reCreateQuoted.FindStringSubmatch(user); len(m) == 3 {
		filename = strings.Trim(m[1], `"'`)
		content = strings.TrimSpace(m[2])
		content = strings.Trim(content, `"'`)
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		return filename, content
	}
	return filename, content + "\n"
}

func parseKeyword(user string) string {
	if m := reKeyword.FindStringSubmatch(user); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	// fallback: last word
	parts := strings.Fields(user)
	if len(parts) == 0 {
		return user
	}
	return parts[len(parts)-1]
}
