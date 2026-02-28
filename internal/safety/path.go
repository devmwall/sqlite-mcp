package safety

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var ErrPathEscapesRoot = errors.New("dbPath escapes MCP_DB_ROOT")

func SafeJoin(root string, rel string) (string, error) {
	if rel == "" {
		return "", errors.New("dbPath is required")
	}
	if filepath.IsAbs(rel) {
		return "", errors.New("dbPath must be relative")
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve root path: %w", err)
	}

	joined := filepath.Join(absRoot, rel)
	absJoined, err := filepath.Abs(joined)
	if err != nil {
		return "", fmt.Errorf("resolve db path: %w", err)
	}

	inside, err := isWithin(absRoot, absJoined)
	if err != nil {
		return "", err
	}
	if !inside {
		return "", ErrPathEscapesRoot
	}

	return absJoined, nil
}

func isWithin(root string, target string) (bool, error) {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false, fmt.Errorf("check path relation: %w", err)
	}

	rel = filepath.Clean(rel)
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false, nil
	}
	if rel == "." {
		return true, nil
	}
	return !filepath.IsAbs(rel), nil
}
