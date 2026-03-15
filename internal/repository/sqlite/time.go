package sqlite

import "time"

// All timestamps are stored as ISO 8601 / RFC 3339 strings in UTC.
// This ensures SQLite string comparisons, datetime() functions, and
// future database migrations all work correctly.

func fmtTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func fmtNullTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}
