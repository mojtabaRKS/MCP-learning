package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

type ResourceContents struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text"`
}

func (s *Server) handleResourcesList() (any, error) {
	var resources []Resource
	err := filepath.WalkDir(s.Root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(s.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		resources = append(resources, Resource{
			URI:         fileURI(rel),
			Name:        rel,
			Description: "File under MCP root",
			MimeType:    "text/plain",
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if resources == nil {
		resources = []Resource{}
	}
	return map[string]any{"resources": resources}, nil
}

type readResourceParams struct {
	URI string `json:"uri"`
}

func (s *Server) handleResourcesRead(params json.RawMessage) (any, error) {
	var p readResourceParams
	if err := json.Unmarshal(params, &p); err != nil || p.URI == "" {
		return nil, &RPCError{Code: errInvalidParams, Message: "uri is required"}
	}

	rel, err := uriToRel(p.URI)
	if err != nil {
		return nil, &RPCError{Code: errInvalidParams, Message: err.Error()}
	}
	path, err := s.safePath(rel)
	if err != nil {
		return nil, &RPCError{Code: errInvalidParams, Message: err.Error()}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &RPCError{Code: errInvalidParams, Message: "resource not found"}
		}
		return nil, err
	}

	return map[string]any{
		"contents": []ResourceContents{{
			URI:      p.URI,
			MimeType: "text/plain",
			Text:     string(data),
		}},
	}, nil
}

func fileURI(rel string) string {
	return "file:///" + strings.TrimPrefix(filepath.ToSlash(rel), "/")
}

func uriToRel(uri string) (string, error) {
	const prefix = "file:///"
	if !strings.HasPrefix(uri, prefix) {
		return "", fmt.Errorf("unsupported uri scheme (want file:///...)")
	}
	rel := strings.TrimPrefix(uri, prefix)
	if rel == "" {
		return "", fmt.Errorf("empty resource path")
	}
	return rel, nil
}
