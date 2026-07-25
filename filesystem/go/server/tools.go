package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type TextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type CallToolResult struct {
	Content []TextContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func (s *Server) handleToolsList() (any, error) {
	return map[string]any{
		"tools": []ToolDef{
			{
				Name:        "create_file",
				Description: "Create or overwrite a file under the server root directory",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"filename": map[string]any{
							"type":        "string",
							"description": "Path relative to the root directory",
						},
						"content": map[string]any{
							"type":        "string",
							"description": "File contents to write",
						},
					},
					"required": []string{"filename", "content"},
				},
			},
			{
				Name:        "search_file",
				Description: "Search files under the root directory for a keyword",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"keyword": map[string]any{
							"type":        "string",
							"description": "Text to search for (case-sensitive)",
						},
					},
					"required": []string{"keyword"},
				},
			},
		},
	}, nil
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolsCall(params json.RawMessage) (any, error) {
	var p callToolParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &RPCError{Code: errInvalidParams, Message: "invalid tools/call params"}
	}

	switch p.Name {
	case "create_file":
		return s.toolCreateFile(p.Arguments)
	case "search_file":
		return s.toolSearchFile(p.Arguments)
	default:
		return nil, &RPCError{Code: errInvalidParams, Message: fmt.Sprintf("unknown tool: %s", p.Name)}
	}
}

func (s *Server) toolCreateFile(args json.RawMessage) (any, error) {
	var in struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return toolErr("invalid create_file arguments"), nil
	}
	if in.Filename == "" {
		return toolErr("filename is required"), nil
	}

	path, err := s.safePath(in.Filename)
	if err != nil {
		return toolErr(err.Error()), nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return toolErr(fmt.Sprintf("mkdir: %v", err)), nil
	}
	if err := os.WriteFile(path, []byte(in.Content), 0o644); err != nil {
		return toolErr(fmt.Sprintf("write: %v", err)), nil
	}
	rel, _ := filepath.Rel(s.Root, path)
	return toolOK(fmt.Sprintf("created %s (%d bytes)", filepath.ToSlash(rel), len(in.Content))), nil
}

func (s *Server) toolSearchFile(args json.RawMessage) (any, error) {
	var in struct {
		Keyword string `json:"keyword"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return toolErr("invalid search_file arguments"), nil
	}
	if in.Keyword == "" {
		return toolErr("keyword is required"), nil
	}

	var matches []string
	err := filepath.WalkDir(s.Root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		rel, _ := filepath.Rel(s.Root, path)
		rel = filepath.ToSlash(rel)
		scanner := bufio.NewScanner(f)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if strings.Contains(line, in.Keyword) {
				matches = append(matches, fmt.Sprintf("%s:%d: %s", rel, lineNum, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	if err != nil {
		return toolErr(fmt.Sprintf("walk: %v", err)), nil
	}

	if len(matches) == 0 {
		return toolOK(fmt.Sprintf("no matches for %q", in.Keyword)), nil
	}
	return toolOK(strings.Join(matches, "\n")), nil
}

func toolOK(text string) CallToolResult {
	return CallToolResult{Content: []TextContent{{Type: "text", Text: text}}}
}

func toolErr(text string) CallToolResult {
	return CallToolResult{
		Content: []TextContent{{Type: "text", Text: text}},
		IsError: true,
	}
}

// safePath joins name under Root and rejects path traversal.
func (s *Server) safePath(name string) (string, error) {
	clean := filepath.Clean("/" + name) // force absolute-style clean, then strip
	clean = strings.TrimPrefix(clean, "/")
	if clean == "" || clean == "." {
		return "", fmt.Errorf("invalid filename")
	}
	full := filepath.Join(s.Root, clean)
	rel, err := filepath.Rel(s.Root, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes root directory")
	}
	return full, nil
}
