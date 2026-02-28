package sqlite

import "testing"

func TestValidateSelectQueryRejectsNonSelect(t *testing.T) {
	tests := []string{
		"",
		"   ",
		"INSERT INTO t VALUES (1)",
		"UPDATE t SET x = 1",
		"DELETE FROM t",
		"PRAGMA table_info(t)",
	}

	for _, tc := range tests {
		if err := ValidateSelectQuery(tc); err == nil {
			t.Fatalf("expected error for query %q", tc)
		}
	}
}

func TestValidateSelectQueryAcceptsSelect(t *testing.T) {
	if err := ValidateSelectQuery("  select 1;"); err != nil {
		t.Fatalf("expected valid select query, got error: %v", err)
	}
}
