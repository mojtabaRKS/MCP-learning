# Filesystem MCP Server (Go)

A minimal MCP server that speaks **JSON-RPC 2.0 over stdio**. No SDK — every protocol step is visible in the code.

## What it does

| Capability | Methods | Details |
|------------|---------|---------|
| Tools | `tools/list`, `tools/call` | `create_file`, `search_file` |
| Resources | `resources/list`, `resources/read` | Files under `-root` (default `./data`) |

## Protocol flow

```
Client                         Server
  |                              |
  |----- initialize ------------>|
  |<---- capabilities -----------|
  |----- notifications/initialized (no reply)
  |----- tools/list ------------>|
  |<---- create_file, search_file|
  |----- tools/call ------------>|
  |<---- content text -----------|
  |----- resources/list -------->|
  |<---- file:///... ------------|
  |----- resources/read -------->|
  |<---- file contents ----------|
```

## Run

```bash
cd filesystem/go/codebase
go run . -root data
```

The process reads one JSON-RPC object per line from **stdin** and writes responses to **stdout**. Logs go to **stderr**.

### Smoke test

```bash
cd filesystem/go/codebase
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"cli","version":"0"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_file","arguments":{"keyword":"Hello"}}}' \
  '{"jsonrpc":"2.0","id":4,"method":"resources/list"}' \
  '{"jsonrpc":"2.0","id":5,"method":"resources/read","params":{"uri":"file:///hello.txt"}}' \
  | go run . -root data
```

### Example: `tools/call` create_file

Request:

```json
{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"create_file","arguments":{"filename":"notes.txt","content":"hello mcp"}}}
```

Response:

```json
{"jsonrpc":"2.0","id":10,"result":{"content":[{"type":"text","text":"created notes.txt (9 bytes)"}]}}
```

### Example: `resources/read`

Request:

```json
{"jsonrpc":"2.0","id":11,"method":"resources/read","params":{"uri":"file:///hello.txt"}}
```

Response:

```json
{"jsonrpc":"2.0","id":11,"result":{"contents":[{"uri":"file:///hello.txt","mimeType":"text/plain","text":"Hello from the MCP filesystem server.\n..."}]}}
```

## Cursor MCP config

Add to your Cursor MCP settings (adjust the absolute path):

```json
{
  "mcpServers": {
    "filesystem-go": {
      "command": "go",
      "args": ["run", ".", "-root", "data"],
      "cwd": "/Users/moji/workspace/other/mcp/filesystem/go/codebase"
    }
  }
}
```

Or build once and point at the binary:

```bash
go build -o filesystem-mcp .
```

```json
{
  "mcpServers": {
    "filesystem-go": {
      "command": "/Users/moji/workspace/other/mcp/filesystem/go/codebase/filesystem-mcp",
      "args": ["-root", "/Users/moji/workspace/other/mcp/filesystem/go/codebase/data"]
    }
  }
}
```

## Code map

| File | Role |
|------|------|
| `main.go` | Flags, stdio line loop |
| `protocol.go` | JSON-RPC types, `initialize` / `ping`, method dispatch |
| `tools.go` | `tools/list`, `tools/call`, path safety |
| `resources.go` | `resources/list`, `resources/read`, `file:///` URIs |
| `data/` | Default root directory for tools and resources |

## Tools

- **`create_file(filename, content)`** — write a file under the root
- **`search_file(keyword)`** — scan files for a keyword; return `path:line: snippet`

Paths are confined to the root directory (`..` and absolute escapes are rejected).
