package main

import (
	"encoding/json"
	"fmt"
)

// JSON-RPC 2.0 + MCP message types (protocol version 2024-11-05).

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"` // absent on notifications
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

const (
	errParse      = -32700
	errInvalidReq = -32600
	errMethod     = -32601
	errInvalidParams = -32602
	errInternal   = -32603
)

type Server struct {
	Root string
}

func (s *Server) HandleLine(line []byte) *Response {
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return &Response{
			JSONRPC: "2.0",
			ID:      nil,
			Error:   &RPCError{Code: errParse, Message: "parse error"},
		}
	}
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		return s.errorResponse(req.ID, errInvalidReq, "jsonrpc must be 2.0")
	}

	// Notifications have no id and must not get a response.
	isNotification := req.ID == nil || string(req.ID) == "null"

	result, err := s.dispatch(req.Method, req.Params)
	if isNotification {
		return nil
	}
	if err != nil {
		if rpc, ok := err.(*RPCError); ok {
			return &Response{JSONRPC: "2.0", ID: req.ID, Error: rpc}
		}
		return s.errorResponse(req.ID, errInternal, err.Error())
	}
	return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func (s *Server) errorResponse(id json.RawMessage, code int, msg string) *Response {
	return &Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	}
}

func (s *Server) dispatch(method string, params json.RawMessage) (any, error) {
	switch method {
	case "initialize":
		return s.handleInitialize(params)
	case "notifications/initialized":
		return nil, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(params)
	case "resources/list":
		return s.handleResourcesList()
	case "resources/read":
		return s.handleResourcesRead(params)
	default:
		return nil, &RPCError{Code: errMethod, Message: fmt.Sprintf("method not found: %s", method)}
	}
}

func (s *Server) handleInitialize(_ json.RawMessage) (any, error) {
	return map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]any{
			"tools":     map[string]any{},
			"resources": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "filesystem-mcp",
			"version": "1.0.0",
		},
	}, nil
}

func (e *RPCError) Error() string {
	return e.Message
}
