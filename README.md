# sqlite-mcp

Minimal, production-ish MCP server in Go that exposes one tool: `sql_query`.

- Transport: STDIO
- Database: SQLite (`modernc.org/sqlite`, pure Go, no CGO)
- Guardrails: relative db path only, root escape prevention, SELECT-only queries

## Prerequisites

- Go 1.23+ (tested with newer versions)

## Install

If published as a module:

```bash
go install github.com/example/sqlite-mcp/cmd/sqlite-mcp@latest
```

Build locally:

```bash
make build
```

This creates `./bin/sqlite-mcp`.

## Run

`MCP_DB_ROOT` is required and must point to the directory that contains your SQLite files.

```bash
MCP_DB_ROOT=/absolute/path/to/db-root ./bin/sqlite-mcp
```

The server communicates over STDIO and writes logs/errors to STDERR.

## Tool

### `sql_query`

Arguments JSON:

```json
{
  "dbPath": "relative/path/to.db",
  "query": "SELECT id, name FROM users ORDER BY id;"
}
```

Rules:

- `dbPath` must be relative.
- `dbPath` must stay inside `MCP_DB_ROOT` after clean + absolute resolution.
- `query` must be non-empty.
- `query` must start with `SELECT` after trim and uppercase normalization.

Response content is JSON text containing an array of objects (one object per row). Empty results return `[]`.

## Generic STDIO client config examples

Single command style:

```json
{
  "command": "./bin/sqlite-mcp",
  "env": {
    "MCP_DB_ROOT": "/absolute/path/to/db-root"
  }
}
```

Split command/args style:

```json
{
  "command": "sqlite-mcp",
  "args": [],
  "env": {
    "MCP_DB_ROOT": "/absolute/path/to/db-root"
  },
  "transport": "stdio"
}
```

## Development

```bash
make test
make vet
```

Run all checks:

```bash
make check
```

## Interactive OpenCode install (Windows / PowerShell)

This repo includes an interactive installer that:

- builds or installs `sqlite-mcp`
- asks for your SQLite root directory
- creates a launcher script that sets `MCP_DB_ROOT`
- opens `opencode mcp add` so you can register the server

Run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install-opencode.ps1
```

Or via Makefile:

```bash
make install-opencode
```
