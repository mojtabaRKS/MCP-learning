# Filesystem MCP Host (Go)

The **host** is the app that sits above MCP: it owns the conversation, talks to a **model**, and uses an MCP **client** to reach the **server**.

This host uses a **fake model** (rule-based) so you can see the full loop without an API key.

```
User prompt
    │
    ▼
┌────────── Host ──────────┐
│  FakeModel.Complete()    │
│       │                  │
│       ├─ text answer ────┼──► print
│       │                  │
│       └─ tool_calls[]    │
│              │           │
│              ▼           │
│         MCP Client ──────┼──► Server (tools/call)
│              │           │
│         tool result      │
│              │           │
│              ▼           │
│  FakeModel.Complete()    │
│       final answer       │
└──────────────────────────┘
```

## Run

```bash
cd filesystem/go/host

# one-shot
go run . -prompt "search for Hello"

# interactive
go run .
```

Flags: `-server-dir` (default `../server`), `-root` (default `data`), `-prompt`.

### Fake model patterns

| You say | Fake model does |
|---------|-----------------|
| `search for Hello` / `find MCP` | `search_file` |
| `create demo.txt with hello` | `create_file` |
| anything else | text-only hint |

After tool results come back, the fake model writes a short summary (no more tools).

## Code map

| File | Role |
|------|------|
| `main.go` | CLI / REPL |
| `host.go` | Agent loop: model ↔ MCP tools |
| `model.go` | `Model` interface + `FakeModel` |
| `mcp.go` | Stdio MCP client (same idea as `../client`) |

Swap `FakeModel` for a real LLM client later by implementing `Model.Complete`.
