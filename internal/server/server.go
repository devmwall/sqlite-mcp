package server

import (
	"context"
	"errors"

	"github.com/example/sqlite-mcp/internal/encoding"
	"github.com/example/sqlite-mcp/internal/sqlite"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Config struct {
	DBRoot string
}

type sqlQueryInput struct {
	DBPath string `json:"dbPath" jsonschema:"relative path under MCP_DB_ROOT"`
	Query  string `json:"query" jsonschema:"SELECT query to execute"`
}

func New(cfg Config) (*mcp.Server, error) {
	if cfg.DBRoot == "" {
		return nil, errors.New("DBRoot is required")
	}

	s := mcp.NewServer(&mcp.Implementation{
		Name:    "sqlite-mcp",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "sql_query",
		Description: "Execute a read-only SELECT query against a SQLite database",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sqlQueryInput) (*mcp.CallToolResult, any, error) {
		rows, err := sqlite.RunQuery(ctx, cfg.DBRoot, sqlite.QueryArgs{
			DBPath: in.DBPath,
			Query:  in.Query,
		})
		if err != nil {
			return toolError(err), nil, nil
		}

		payload, err := encoding.Marshal(rows)
		if err != nil {
			return toolError(err), nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: payload}},
		}, nil, nil
	})

	return s, nil
}

func toolError(err error) *mcp.CallToolResult {
	payload, marshalErr := encoding.Marshal(map[string]string{"error": err.Error()})
	if marshalErr != nil {
		payload = `{"error":"internal error"}`
	}

	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: payload}},
	}
}
