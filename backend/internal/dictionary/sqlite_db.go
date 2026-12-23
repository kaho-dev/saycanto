package dictionary

import (
	"database/sql"
	"fmt"
)

const (
	// maxDBConns bounds memory, as each connection has its own page cache, while leaving
	// enough connections that short searches are not stuck behind broad ones.
	maxDBConns = 8
	// busyTimeoutMillis is how long a connection waits for a lock before SQLITE_BUSY.
	busyTimeoutMillis = 5000
)

// OpenDB opens the dictionary database file with a bounded connection pool.
// The "sqlite" driver must be registered by the caller's imports.
func OpenDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", fmt.Sprintf("%s?_pragma=busy_timeout(%d)", path, busyTimeoutMillis))
	if err != nil {
		return nil, fmt.Errorf("opening sqlite database %s: %w", path, err)
	}
	db.SetMaxOpenConns(maxDBConns)
	db.SetMaxIdleConns(maxDBConns)
	return db, nil
}
