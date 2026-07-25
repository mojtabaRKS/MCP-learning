package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Host owns the agent loop: user → model → (optional MCP tool calls) → model → answer.
type Host struct {
	Client *Client
	Model  Model
	Tools  []ToolDef
	Log    func(format string, args ...any)
}

func (h *Host) logf(format string, args ...any) {
	if h.Log != nil {
		h.Log(format, args...)
	}
}

// Connect performs the MCP handshake and loads tool definitions from the server.
func (h *Host) Connect() error {
	if _, err := h.Client.Initialize(); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	if err := h.Client.Initialized(); err != nil {
		return fmt.Errorf("initialized: %w", err)
	}

	raw, err := h.Client.ListTools()
	if err != nil {
		return fmt.Errorf("tools/list: %w", err)
	}
	tools, err := parseTools(raw)
	if err != nil {
		return err
	}
	h.Tools = tools
	h.logf("connected; %d tools from server", len(h.Tools))
	for _, t := range h.Tools {
		h.logf("  - %s: %s", t.Name, t.Description)
	}
	return nil
}

// Run turns a user prompt into a final answer, executing tool calls via MCP.
func (h *Host) Run(userPrompt string) (string, error) {
	messages := []Message{
		{Role: RoleSystem, Content: "You are a helpful assistant with filesystem MCP tools."},
		{Role: RoleUser, Content: userPrompt},
	}

	const maxRounds = 5
	for round := 0; round < maxRounds; round++ {
		h.logf("--- model round %d ---", round+1)
		resp, err := h.Model.Complete(CompletionRequest{
			Messages: messages,
			Tools:    h.Tools,
		})
		if err != nil {
			return "", err
		}

		if len(resp.ToolCalls) == 0 {
			h.logf("model finished (text only)")
			return resp.Content, nil
		}

		// Record assistant turn with tool calls.
		messages = append(messages, Message{
			Role:      RoleAssistant,
			Content:   resp.Content,
			ToolCalls: resp.ToolCalls,
		})

		for _, tc := range resp.ToolCalls {
			h.logf("model requested tool %s(%v)", tc.Name, tc.Arguments)
			result, err := h.Client.CallTool(tc.Name, tc.Arguments)
			content := ""
			if err != nil {
				content = fmt.Sprintf("error: %v", err)
				h.logf("tool error: %v", err)
			} else {
				content = extractToolText(result)
				h.logf("tool result: %s", truncate(content, 200))
			}
			messages = append(messages, Message{
				Role:       RoleTool,
				Name:       tc.Name,
				ToolCallID: tc.ID,
				Content:    content,
			})
		}
	}
	return "", fmt.Errorf("exceeded %d model rounds", maxRounds)
}

func parseTools(raw json.RawMessage) ([]ToolDef, error) {
	var wrapped struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, fmt.Errorf("parse tools: %w", err)
	}
	out := make([]ToolDef, 0, len(wrapped.Tools))
	for _, t := range wrapped.Tools {
		out = append(out, ToolDef{Name: t.Name, Description: t.Description})
	}
	return out, nil
}

func extractToolText(raw json.RawMessage) string {
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return string(raw)
	}
	var parts []string
	for _, c := range result.Content {
		parts = append(parts, c.Text)
	}
	text := strings.Join(parts, "\n")
	if result.IsError {
		return "tool error: " + text
	}
	return text
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func defaultLogger(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[host] "+format+"\n", args...)
}
