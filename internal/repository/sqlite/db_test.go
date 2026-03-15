package sqlite

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpen_InMemory(t *testing.T) {
	c := require.New(t)
	db, err := Open(":memory:")
	c.NoError(err)
	defer db.Close()

	// tables exist
	for _, table := range []string{"users", "tasks", "progress"} {
		var name string
		err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name)
		c.NoError(err, "table %s should exist", table)
		c.Equal(table, name)
	}
}

func TestOpen_MigrationsIdempotent(t *testing.T) {
	c := require.New(t)
	db, err := Open(":memory:")
	c.NoError(err)
	defer db.Close()

	// additive columns exist
	var dummy string
	err = db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='tasks'`).Scan(&dummy)
	c.NoError(err)
	c.Contains(dummy, "recurrence")
	c.Contains(dummy, "reminded_at")
	c.Contains(dummy, "nag_count")
}

func TestOpen_PragmasApplied(t *testing.T) {
	c := require.New(t)
	db, err := Open(":memory:")
	c.NoError(err)
	defer db.Close()

	var fk int
	c.NoError(db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk))
	c.Equal(1, fk)

	var journal string
	c.NoError(db.QueryRow(`PRAGMA journal_mode`).Scan(&journal))
	// In-memory databases can't use WAL, so SQLite falls back to "memory"
	c.Contains([]string{"wal", "memory"}, journal)

	var timeout int
	c.NoError(db.QueryRow(`PRAGMA busy_timeout`).Scan(&timeout))
	c.Equal(5000, timeout)
}

func TestOpen_MaxOneConn(t *testing.T) {
	c := require.New(t)
	db, err := Open(":memory:")
	c.NoError(err)
	defer db.Close()

	stats := db.Stats()
	c.Equal(1, stats.MaxOpenConnections)
}

func BenchmarkOpen(b *testing.B) {
	for i := 0; i < b.N; i++ {
		db, err := Open(":memory:")
		if err != nil {
			b.Fatal(err)
		}
		db.Close()
	}
}
