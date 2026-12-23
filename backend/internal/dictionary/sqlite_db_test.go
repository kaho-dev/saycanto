package dictionary

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// openFileDB returns a pool on a temp-file database holding n entries, and its path.
func openFileDB(t *testing.T, n int) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dictionary.db")
	db, err := OpenDB(path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	entries := make([]Entry, n)
	for i := range entries {
		entries[i] = Entry{ID: fmt.Sprintf("w%d", i), English: []string{"common word"}, Jyutping: "zi6",
			Traditional: "字", Simplified: "字", WordTypes: []string{"noun"}}
	}
	if err := InsertEntries(context.Background(), db, entries); err != nil {
		t.Fatalf("insert entries: %v", err)
	}
	return db, path
}

func TestCancelledQueriesReleaseReadLock(t *testing.T) {
	// Short queries put more of the calls close to the moment one returns.
	db, path := openFileDB(t, 200)
	repo := NewSQLiteRepository(db)
	q := SearchQuery{Query: "word"}

	const samples = 50
	start := time.Now()
	for range samples {
		if _, err := repo.CountTypes(context.Background(), q); err != nil {
			t.Fatalf("count types: %v", err)
		}
	}
	queryTime := time.Since(start) / samples

	const calls = 750
	cancelled := 0
	for i := range calls {
		// Deadlines sweep 80% to 120% of the query time, around the moment it returns.
		ctx, cancel := context.WithTimeout(context.Background(), queryTime*time.Duration(80+i%41)/100)
		_, err := repo.CountTypes(ctx, q)
		if err != nil {
			if ctx.Err() == nil {
				t.Fatalf("count types: %v", err)
			}
			cancelled++
		}
		cancel()
	}
	t.Logf("query time %v, %d of %d calls cancelled", queryTime, cancelled, calls)
	if cancelled == 0 {
		t.Fatal("no call was cancelled, so nothing was tested")
	}

	// An exclusive lock is only granted when no connection still holds a read lock.
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(1000)")
	if err != nil {
		t.Fatalf("open second handle: %v", err)
	}
	defer other.Close()
	conn, err := other.Conn(context.Background())
	if err != nil {
		t.Fatalf("second handle connection: %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("read lock still held after cancelled queries: %v", err)
	}
	if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("rollback: %v", err)
	}
}

func TestOpenDBSettings(t *testing.T) {
	db, _ := openFileDB(t, 1)
	if got := db.Stats().MaxOpenConnections; got != 12 {
		t.Fatalf("max open connections = %d, want 12", got)
	}
	var conns []*sql.Conn
	for range 12 {
		conn, err := db.Conn(context.Background())
		if err != nil {
			t.Fatalf("connection: %v", err)
		}
		conns = append(conns, conn)
		var timeout int
		if err := conn.QueryRowContext(context.Background(), "PRAGMA busy_timeout").Scan(&timeout); err != nil {
			t.Fatalf("read busy_timeout: %v", err)
		}
		if timeout != 5000 {
			t.Fatalf("busy_timeout = %d, want 5000", timeout)
		}
	}
	for _, conn := range conns {
		if err := conn.Close(); err != nil {
			t.Fatalf("release connection: %v", err)
		}
	}
	if got := db.Stats().Idle; got != 12 {
		t.Fatalf("idle connections = %d, want 12", got)
	}
}

// Every repository read path at once, so one that holds rows while asking the pool
// for another connection would hit the deadline.
func TestOpenDBConcurrentSearches(t *testing.T) {
	db, _ := openFileDB(t, 200)
	repo := NewSQLiteRepository(db)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	reads := []func() error{
		func() error { _, err := repo.Search(ctx, SearchQuery{Query: "word", Limit: 20}); return err },
		func() error { _, err := repo.CountTypes(ctx, SearchQuery{Query: "word"}); return err },
		func() error { _, err := repo.Search(ctx, SearchQuery{Query: "字", Limit: 20}); return err },
		func() error {
			_, _, err := repo.SearchWildcard(ctx, SearchQuery{Query: "wor*", WildcardPattern: "wor%", Limit: 20})
			return err
		},
		func() error { _, _, err := repo.List(ctx, ListQuery{Limit: 20}); return err },
	}

	var wg sync.WaitGroup
	release := make(chan struct{})
	for i := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-release
			if err := reads[i%len(reads)](); err != nil {
				t.Errorf("concurrent read %d: %v", i, err)
			}
		}()
	}
	close(release)
	wg.Wait()
}
