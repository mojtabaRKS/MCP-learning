# Filesystem MCP Client (Go)

A minimal MCP **client** that spawns the sibling server and speaks JSON-RPC 2.0 over its stdin/stdout. Same educational style as the server — no SDK.

## Protocol role

```
Client (this)                    Server (../server)
  |                                  |
  |-- spawn: go run . -root data --->|
  |----- initialize ---------------->|
  |<---- capabilities ---------------|
  |----- notifications/initialized -->|
  |----- tools/list / tools/call --->|
  |----- resources/list / read ----->|
```

## Run

From this directory:

```bash
cd filesystem/go/client
go run .
```

Flags:

| Flag | Default | Meaning |
|------|---------|---------|
| `-server-dir` | `../server` | Directory of the MCP server module |
| `-root` | `data` | Passed through to the server as `-root` |

## Code map

| File | Role |
|------|------|
| `client.go` | Spawn process, `Call` / `Notify`, MCP helpers |
| `main.go` | Demo walkthrough of the full handshake + tools + resources |

### `Client` API

```go
c, _ := Start("go", []string{"run", ".", "-root", "data"}, serverDir)
defer c.Close()

c.Initialize()
c.Initialized()
c.ListTools()
c.CallTool("search_file", map[string]any{"keyword": "Hello"})
c.ListResources()
c.ReadResource("file:///hello.txt")
```

Server log lines are forwarded to this process's stderr prefixed with `[server]`.
