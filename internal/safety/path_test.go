package safety

import (
	"path/filepath"
	"testing"
)

func TestSafeJoinRejectsAbsolutePath(t *testing.T) {
	root := t.TempDir()
	absTarget := filepath.Join(root, "db.sqlite")

	_, err := SafeJoin(root, absTarget)
	if err == nil {
		t.Fatal("expected error for absolute path")
	}
}

func TestSafeJoinRejectsTraversal(t *testing.T) {
	root := t.TempDir()

	_, err := SafeJoin(root, filepath.Join("..", "outside.db"))
	if err == nil {
		t.Fatal("expected error for path traversal")
	}
}

func TestSafeJoinAllowsRelativeInsideRoot(t *testing.T) {
	root := t.TempDir()

	got, err := SafeJoin(root, filepath.Join("nested", "db.sqlite"))
	if err != nil {
		t.Fatalf("expected valid path, got error: %v", err)
	}

	if filepath.Dir(got) != filepath.Join(root, "nested") {
		t.Fatalf("unexpected joined path: %s", got)
	}
}
