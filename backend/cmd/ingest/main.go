package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// ingest posts a trace JSON file (OTLP or normalized format) to a running
// agentviz backend. Usage: ingest -api http://localhost:8080 trace.json
func main() {
	apiBase := flag.String("api", envOr("AGENTVIZ_API", "http://localhost:8080"), "backend base URL")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatal("usage: ingest [flags] <trace.json> [more.json ...]")
	}

	client := &http.Client{}
	for _, path := range flag.Args() {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("skip %s: %v", path, err)
			continue
		}
		resp, err := client.Post(*apiBase+"/v1/traces", "application/json", bytes.NewReader(data))
		if err != nil {
			log.Printf("post %s: %v", path, err)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			log.Printf("%s: %s -> %s", path, resp.Status, string(body))
			continue
		}
		fmt.Printf("%s: %s %s\n", path, resp.Status, string(body))
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
