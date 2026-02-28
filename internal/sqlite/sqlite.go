package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/example/sqlite-mcp/internal/safety"
)

var ErrQueryMustBeSelect = errors.New("query must start with SELECT")

const queryTimeout = 10 * time.Second

type QueryArgs struct {
	DBPath string
	Query  string
}

func ValidateSelectQuery(query string) error {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return errors.New("query is required")
	}
	if !strings.HasPrefix(strings.ToUpper(trimmed), "SELECT") {
		return ErrQueryMustBeSelect
	}
	return nil
}

func RunQuery(ctx context.Context, root string, args QueryArgs) ([]map[string]any, error) {
	dbFile, err := safety.SafeJoin(root, args.DBPath)
	if err != nil {
		return nil, err
	}
	if err := ValidateSelectQuery(args.Query); err != nil {
		return nil, err
	}
	return ExecuteSelect(ctx, dbFile, args.Query)
}

func ExecuteSelect(ctx context.Context, dbFile string, query string) ([]map[string]any, error) {
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}
	defer db.Close()

	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := db.QueryContext(queryCtx, query)
	if err != nil {
		return nil, fmt.Errorf("run query: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("get columns: %w", err)
	}

	results := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		scanTargets := make([]any, len(columns))
		for i := range values {
			scanTargets[i] = &values[i]
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		row := make(map[string]any, len(columns))
		for i, col := range columns {
			row[col] = normalizeSQLValue(values[i])
		}

		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	if len(results) == 0 {
		return []map[string]any{}, nil
	}

	return results, nil
}

func normalizeSQLValue(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}
