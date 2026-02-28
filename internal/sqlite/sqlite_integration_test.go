package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRunQuerySelectsRows(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "sample.db")
	seedTestDB(t, dbPath)

	rows, err := RunQuery(context.Background(), root, QueryArgs{
		DBPath: "sample.db",
		Query:  "SELECT id, name FROM items ORDER BY id;",
	})
	if err != nil {
		t.Fatalf("RunQuery failed: %v", err)
	}

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}

	if rows[0]["id"] != int64(1) || rows[0]["name"] != "alpha" {
		t.Fatalf("unexpected first row: %#v", rows[0])
	}

	if rows[1]["id"] != int64(2) || rows[1]["name"] != "beta" {
		t.Fatalf("unexpected second row: %#v", rows[1])
	}
}

func seedTestDB(t *testing.T, dbFile string) {
	t.Helper()

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	defer db.Close()

	statements := []string{
		"CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL);",
		"INSERT INTO items (name) VALUES ('alpha');",
		"INSERT INTO items (name) VALUES ('beta');",
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("exec statement %q: %v", stmt, err)
		}
	}
}
