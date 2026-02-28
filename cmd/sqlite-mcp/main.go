package main

import (
	"context"
	"log"
	"os"

	"github.com/example/sqlite-mcp/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	root := os.Getenv("MCP_DB_ROOT")
	if root == "" {
		log.Fatal("MCP_DB_ROOT is required")
	}

	s, err := server.New(server.Config{DBRoot: root})
	if err != nil {
		log.Fatalf("failed to create MCP server: %v", err)
	}

	if err := s.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
