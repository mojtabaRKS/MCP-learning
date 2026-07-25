package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	serverDir := flag.String("server-dir", "", "path to MCP server module (default: ../server)")
	root := flag.String("root", "data", "server -root directory")
	prompt := flag.String("prompt", "", "single prompt (if empty, interactive REPL)")
	flag.Parse()

	dir := *serverDir
	if dir == "" {
		cwd, err := os.Getwd()
		must(err)
		dir = filepath.Join(cwd, "..", "server")
	}
	dir, err := filepath.Abs(dir)
	must(err)

	fmt.Fprintf(os.Stderr, "host starting server in %s\n", dir)

	client, err := StartMCP("go", []string{"run", ".", "-root", *root}, dir)
	must(err)
	defer client.Close()

	h := &Host{
		Client: client,
		Model:  NewFakeModel(),
		Log:    defaultLogger,
	}
	must(h.Connect())

	if *prompt != "" {
		runOnce(h, *prompt)
		return
	}

	fmt.Println("Filesystem MCP Host (fake model). Commands: /quit")
	fmt.Println(`Try: search for Hello`)
	fmt.Println(`Try: create demo.txt with hello from host`)
	fmt.Println()

	sc := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if line == "/quit" || line == "/exit" {
			break
		}
		runOnce(h, line)
		fmt.Println()
	}
}

func runOnce(h *Host, prompt string) {
	answer, err := h.Run(prompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Println("--- answer ---")
	fmt.Println(answer)
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
