/**
 * Line-range annotations for the interactive docs.
 * Ranges are inclusive 1-based line numbers matching the current source files.
 */
export const packages = {
  server: {
    title: "Server",
    blurb: "JSON-RPC MCP server over stdio. Handles initialize, tools, and resources against a jail root.",
    files: {
      "main.go": [
        { id: "srv-main-pkg", lines: [1, 11], title: "Package & imports", body: "Stdlib only: stdin scanning, JSON, flags, logging, and path helpers. No MCP SDK — the protocol is handwritten." },
        { id: "srv-main-flags", lines: [13, 15], title: "Root flag", body: "`-root` chooses the directory tools/resources may touch (default `data`). Everything is confined under this path." },
        { id: "srv-main-abs", lines: [17, 23], title: "Resolve & create root", body: "Turn the flag into an absolute path and ensure the directory exists so later writes never fail on a missing folder." },
        { id: "srv-main-server", lines: [25, 27], title: "Construct Server", body: "Build the `Server` with the jail root. Logs go to stderr so stdout stays pure newline-delimited JSON-RPC." },
        { id: "srv-main-scan", lines: [29, 31], title: "Stdin scanner", body: "One JSON-RPC message per line. Buffer is enlarged so `create_file` can carry large contents." },
        { id: "srv-main-loop", lines: [33, 48], title: "Read → handle → write", body: "For each line: skip blanks, call `HandleLine`, skip nil (notifications), marshal the response, print one JSON line to stdout." },
        { id: "srv-main-err", lines: [49, 51], title: "Scanner failure", body: "If stdin itself errors (not just EOF), the process exits fatally." },
      ],
      "protocol.go": [
        { id: "srv-proto-types", lines: [10, 27], title: "Request / Response / Error", body: "JSON-RPC 2.0 shapes. `id` is `RawMessage` so notifications can omit it. Responses carry either `result` or `error`." },
        { id: "srv-proto-codes", lines: [29, 35], title: "Error codes", body: "Standard JSON-RPC codes: parse, invalid request, method not found, invalid params, internal error." },
        { id: "srv-proto-server", lines: [37, 39], title: "Server state", body: "The only runtime state is `Root` — the filesystem jail used by tools and resources." },
        { id: "srv-proto-handle", lines: [41, 52], title: "Parse & validate", body: "`HandleLine` unmarshals the NDJSON line. Bad JSON → -32700. Wrong `jsonrpc` version → -32600." },
        { id: "srv-proto-notif", lines: [54, 60], title: "Notifications", body: "No `id` (or null) means notification. After dispatch, return `nil` so main writes nothing — MCP `notifications/initialized` is the common case." },
        { id: "srv-proto-result", lines: [61, 67], title: "Wrap result or error", body: "Typed `*RPCError` becomes JSON-RPC error; other errors become internal. Success echoes the request id with `result`." },
        { id: "srv-proto-dispatch", lines: [78, 97], title: "Method switch", body: "Routes MCP methods to handlers. Unknown methods return -32601. This is the entire protocol surface of the server." },
        { id: "srv-proto-init", lines: [99, 111], title: "initialize", body: "Advertises protocol `2024-11-05`, empty `tools`/`resources` capability objects, and `serverInfo` name/version." },
        { id: "srv-proto-erroriface", lines: [113, 115], title: "error interface", body: "`RPCError` implements `error` so `HandleLine` can type-assert and preserve the JSON-RPC code." },
      ],
      "tools.go": [
        { id: "srv-tools-types", lines: [12, 26], title: "Tool result types", body: "`CallToolResult` is MCP’s tool payload: text content blocks plus optional `isError` for business failures (still a valid RPC result)." },
        { id: "srv-tools-list", lines: [28, 65], title: "tools/list", body: "Advertises `create_file` and `search_file` with JSON Schema `inputSchema` so hosts/models know the arguments." },
        { id: "srv-tools-call", lines: [67, 86], title: "tools/call router", body: "Parse `{name, arguments}` and switch to the tool implementation. Unknown tool names are invalid params." },
        { id: "srv-tools-create", lines: [88, 112], title: "create_file", body: "Validate args → `safePath` → mkdir parents → write file → return confirmation text. Failures use `toolErr` (`isError: true`)." },
        { id: "srv-tools-search", lines: [114, 160], title: "search_file", body: "Walk the root, scan each file line-by-line for the keyword, collect `path:line: snippet` matches." },
        { id: "srv-tools-helpers", lines: [162, 171], title: "toolOK / toolErr", body: "Helpers that build MCP content. Distinguishes protocol errors from tool-level errors the model can read." },
        { id: "srv-tools-safe", lines: [173, 186], title: "safePath jail", body: "Clean the relative name, join under Root, reject any path that escapes via `..`. Shared by tools and resources." },
      ],
      "resources.go": [
        { id: "srv-res-types", lines: [11, 22], title: "Resource shapes", body: "List entries (`uri`, `name`, …) and read payloads (`contents` with `text`)." },
        { id: "srv-res-list", lines: [24, 53], title: "resources/list", body: "Walk Root; each regular file becomes `file:///<rel>`. Empty root returns `[]`, not null." },
        { id: "srv-res-read", lines: [55, 89], title: "resources/read", body: "Parse URI → relative path → `safePath` → `ReadFile` → return text/plain contents." },
        { id: "srv-res-uri", lines: [91, 105], title: "URI helpers", body: "`fileURI` builds `file:///…`; `uriToRel` only accepts that scheme and strips the prefix." },
      ],
    },
  },
  client: {
    title: "Client",
    blurb: "Spawns the server as a child process and speaks JSON-RPC over its stdin/stdout. Demo walks the full handshake.",
    files: {
      "client.go": [
        { id: "cli-struct", lines: [14, 23], title: "Client struct", body: "Holds the child process, stdin writer, stdout scanner, stderr pipe, monotonic request ids, and a mutex so calls stay sequential on the pipe." },
        { id: "cli-start", lines: [25, 51], title: "Start / spawn", body: "`exec.Command` with pipes for stdin/stdout/stderr. Sets working directory so `go run .` finds the server module." },
        { id: "cli-buffer", lines: [53, 56], title: "Stdout scanner", body: "Large scanner buffer mirrors the server — big tool results still fit on one NDJSON line." },
        { id: "cli-stderr", lines: [58, 64], title: "Drain stderr", body: "Background goroutine prints server logs prefixed with `[server]`. Prevents the child from blocking on a full stderr pipe." },
        { id: "cli-rpc-types", lines: [69, 90], title: "RPC wire types", body: "Outgoing requests use int64 ids. Incoming responses keep `result` as `RawMessage` for the caller to decode." },
        { id: "cli-call", lines: [92, 123], title: "Call", body: "Lock → allocate id → write request line → read one response line → surface RPC errors. This is the core client loop." },
        { id: "cli-notify", lines: [125, 138], title: "Notify", body: "Same write path but no `id` and no read — used for `notifications/initialized`." },
        { id: "cli-write", lines: [140, 148], title: "write", body: "Marshal to JSON and append a newline — NDJSON framing matching the server." },
        { id: "cli-close", lines: [150, 158], title: "Close", body: "Close stdin (server sees EOF), wait for the process, close stderr." },
        { id: "cli-helpers", lines: [160, 198], title: "MCP helpers", body: "Thin wrappers: `Initialize`, `Initialized`, `ListTools`, `CallTool`, `ListResources`, `ReadResource`, `Ping`." },
      ],
      "main.go": [
        { id: "cli-main-flags", lines: [11, 14], title: "CLI flags", body: "`-server-dir` points at the server module; `-root` is forwarded to the server." },
        { id: "cli-main-dir", lines: [16, 27], title: "Resolve server path", body: "Default to `../server` relative to the current working directory, then absolutize." },
        { id: "cli-main-start", lines: [29, 35], title: "Spawn server", body: "`go run . -root …` inside the server directory. `defer Close()` tears it down." },
        { id: "cli-main-show", lines: [37, 42], title: "Pretty printer", body: "Helper that numbers each demo step and pretty-prints JSON results." },
        { id: "cli-main-hs", lines: [44, 51], title: "Handshake demo", body: "`initialize` then `notifications/initialized` — the required MCP session start." },
        { id: "cli-main-tools", lines: [53, 67], title: "Tools demo", body: "List tools, search for Hello, create `from-client.txt` — exercises `tools/list` and `tools/call`." },
        { id: "cli-main-res", lines: [69, 80], title: "Resources + ping", body: "List resources, read `file:///hello.txt`, then `ping` for a health check." },
      ],
    },
  },
  host: {
    title: "Host",
    blurb: "Owns the agent loop: user prompt → fake model → MCP tool calls → model summary. No real LLM API required.",
    files: {
      "main.go": [
        { id: "host-main-flags", lines: [12, 16], title: "Flags", body: "`-prompt` runs one shot; empty prompt opens a REPL. Server dir and root mirror the client." },
        { id: "host-main-wire", lines: [18, 38], title: "Wire host", body: "Spawn MCP server, build `Host` with `FakeModel` and stderr logger, then `Connect()` for handshake + tools/list." },
        { id: "host-main-oneshot", lines: [40, 43], title: "One-shot mode", body: "If `-prompt` is set, run once and exit — handy for scripts and demos." },
        { id: "host-main-repl", lines: [45, 65], title: "REPL", body: "Read lines from stdin until `/quit`. Each line is a user prompt through `Host.Run`." },
        { id: "host-main-runonce", lines: [68, 76], title: "Print answer", body: "Calls `h.Run` and prints the final model text under `--- answer ---`." },
      ],
      "host.go": [
        { id: "host-struct", lines: [10, 16], title: "Host struct", body: "Holds MCP client, model, discovered tools, and an optional logger. This is the orchestrator Cursor-like apps play." },
        { id: "host-connect", lines: [24, 47], title: "Connect", body: "MCP handshake (`initialize` + `initialized`), then `tools/list` parsed into `ToolDef`s the fake model can see." },
        { id: "host-run-setup", lines: [49, 56], title: "Run: seed messages", body: "Start the chat with a system message and the user prompt. Cap at 5 model rounds to avoid infinite tool loops." },
        { id: "host-run-model", lines: [57, 70], title: "Ask the model", body: "Each round: `Model.Complete`. If there are no tool calls, return the text as the final answer." },
        { id: "host-run-tools", lines: [72, 96], title: "Execute tool calls", body: "Append assistant tool_calls, then for each call invoke MCP `CallTool`, push a `tool` role message with the text result." },
        { id: "host-parse", lines: [101, 116], title: "parseTools", body: "Decode the MCP tools/list JSON into the slim `ToolDef` list the model needs (name + description)." },
        { id: "host-extract", lines: [118, 138], title: "extractToolText", body: "Pull text out of MCP `content[]` blocks; prefix when `isError` is set so the model sees failures clearly." },
      ],
      "model.go": [
        { id: "host-model-roles", lines: [9, 23], title: "Chat message shape", body: "Roles mirror OpenAI-style chats: system/user/assistant/tool, with optional `tool_calls` on assistant turns." },
        { id: "host-model-iface", lines: [25, 49], title: "Model interface", body: "`Complete(req) → text and/or tool_calls`. Swap `FakeModel` for a real LLM client without changing the host loop." },
        { id: "host-fake", lines: [51, 59], title: "FakeModel", body: "Rule-based stand-in. Tracks a call id sequence so tool_call ids look realistic (`call_1`, …)." },
        { id: "host-complete-sum", lines: [61, 67], title: "Summarize tool results", body: "If the transcript already has tool messages, skip calling tools again and write a final answer from those results." },
        { id: "host-complete-pat", lines: [69, 126], title: "Pattern → tools", body: "Keyword rules: create/write/save → `create_file`; search/find → `search_file`; otherwise a helpful text hint." },
        { id: "host-helpers", lines: [129, 205], title: "Parsers & helpers", body: "`hasToolResults`, `parseCreate`, `parseKeyword` extract arguments from natural-language prompts via regex." },
      ],
      "mcp.go": [
        { id: "host-mcp-start", lines: [14, 63], title: "StartMCP", body: "Same stdio client pattern as `../client`, named for the host. Spawns the sibling server and drains stderr." },
        { id: "host-mcp-call", lines: [88, 129], title: "Call / Notify / write", body: "Identical NDJSON request/response mechanics: lock, id, write line, read line." },
        { id: "host-mcp-helpers", lines: [136, 168], title: "MCP helpers", body: "Host identifies as `filesystem-mcp-host` on initialize; exposes the same tool/resource helpers the demo client uses." },
      ],
    },
  },
};
