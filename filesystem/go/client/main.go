package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	serverDir := flag.String("server-dir", "", "path to the MCP server module (default: ../server)")
	root := flag.String("root", "data", "root directory passed to the server (-root)")
	flag.Parse()

	dir := *serverDir
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			fatal(err)
		}
		dir = filepath.Join(cwd, "..", "server")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		fatal(err)
	}

	fmt.Fprintf(os.Stderr, "starting server in %s\n", dir)

	client, err := Start("go", []string{"run", ".", "-root", *root}, dir)
	if err != nil {
		fatal(err)
	}
	defer client.Close()

	step := 0
	show := func(title string, raw json.RawMessage) {
		step++
		pretty, _ := json.MarshalIndent(raw, "", "  ")
		fmt.Printf("\n=== %d. %s ===\n%s\n", step, title, pretty)
	}

	// 1. Handshake
	initResult, err := client.Initialize()
	must(err)
	show("initialize", initResult)

	must(client.Initialized())
	step++
	fmt.Printf("\n=== %d. notifications/initialized ===\n(no response)\n", step)

	// 2. Tools
	tools, err := client.ListTools()
	must(err)
	show("tools/list", tools)

	search, err := client.CallTool("search_file", map[string]any{"keyword": "Hello"})
	must(err)
	show("tools/call search_file", search)

	created, err := client.CallTool("create_file", map[string]any{
		"filename": "from-client.txt",
		"content":  "written by the Go MCP client\n",
	})
	must(err)
	show("tools/call create_file", created)

	// 3. Resources
	resources, err := client.ListResources()
	must(err)
	show("resources/list", resources)

	hello, err := client.ReadResource("file:///hello.txt")
	must(err)
	show("resources/read file:///hello.txt", hello)

	pong, err := client.Ping()
	must(err)
	show("ping", pong)

	fmt.Fprintln(os.Stderr, "\ndone")
}

func must(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
