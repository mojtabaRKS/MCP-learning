package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
)

// Client talks MCP JSON-RPC 2.0 over a child process's stdin/stdout.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	stderr io.ReadCloser

	nextID atomic.Int64
	mu     sync.Mutex // serialize request/response on the pipe
}

// Start spawns command (e.g. "go", ["run", ".", "-root", "data"]) with optional cwd.
func Start(command string, args []string, dir string) (*Client, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = dir

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		stdin.Close()
		stdout.Close()
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		stderr.Close()
		return nil, err
	}

	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	c := &Client{cmd: cmd, stdin: stdin, stdout: sc, stderr: stderr}

	// Drain server logs so the stderr pipe never blocks the child.
	go func() {
		s := bufio.NewScanner(stderr)
		for s.Scan() {
			fmt.Fprintln(os.Stderr, "[server]", s.Text())
		}
	}()

	return c, nil
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("rpc %d: %s", e.Code, e.Message)
}

// Call sends a JSON-RPC request and waits for the matching response.
func (c *Client) Call(method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.nextID.Add(1)
	req := rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}
	if err := c.write(req); err != nil {
		return nil, err
	}

	if !c.stdout.Scan() {
		if err := c.stdout.Err(); err != nil {
			return nil, fmt.Errorf("read response: %w", err)
		}
		return nil, fmt.Errorf("server closed stdout")
	}

	var resp rpcResponse
	if err := json.Unmarshal(c.stdout.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if resp.Error != nil {
		return nil, resp.Error
	}
	return resp.Result, nil
}

// Notify sends a JSON-RPC notification (no id, no response expected).
func (c *Client) Notify(method string, params any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	req := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	return c.write(req)
}

func (c *Client) write(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = c.stdin.Write(b)
	return err
}

// Close shuts down the pipes and waits for the server process to exit.
func (c *Client) Close() error {
	_ = c.stdin.Close()
	err := c.cmd.Wait()
	if c.stderr != nil {
		_ = c.stderr.Close()
	}
	return err
}

// --- Convenience MCP helpers ---

func (c *Client) Initialize() (json.RawMessage, error) {
	return c.Call("initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "filesystem-mcp-client",
			"version": "1.0.0",
		},
	})
}

func (c *Client) Initialized() error {
	return c.Notify("notifications/initialized", nil)
}

func (c *Client) ListTools() (json.RawMessage, error) {
	return c.Call("tools/list", map[string]any{})
}

func (c *Client) CallTool(name string, arguments map[string]any) (json.RawMessage, error) {
	return c.Call("tools/call", map[string]any{
		"name":      name,
		"arguments": arguments,
	})
}

func (c *Client) ListResources() (json.RawMessage, error) {
	return c.Call("resources/list", map[string]any{})
}

func (c *Client) ReadResource(uri string) (json.RawMessage, error) {
	return c.Call("resources/read", map[string]any{"uri": uri})
}

func (c *Client) Ping() (json.RawMessage, error) {
	return c.Call("ping", map[string]any{})
}
