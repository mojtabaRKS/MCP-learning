package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", "data", "directory exposed by tools and resources")
	flag.Parse()

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		log.Fatalf("resolve root: %v", err)
	}
	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		log.Fatalf("create root: %v", err)
	}

	server := &Server{Root: absRoot}
	log.SetOutput(os.Stderr)
	log.Printf("mcp filesystem server root=%s", absRoot)

	scanner := bufio.NewScanner(os.Stdin)
	// Allow large file contents in tool args / resource bodies.
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		resp := server.HandleLine(line)
		if resp == nil {
			continue // notification — no response
		}
		out, err := json.Marshal(resp)
		if err != nil {
			log.Printf("marshal response: %v", err)
			continue
		}
		fmt.Println(string(out))
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("read stdin: %v", err)
	}
}
