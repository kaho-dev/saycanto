package dictionary

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

// countingConnector counts the queries sent through a pool. beforeQuery, if set,
// runs ahead of each one with its number.
type countingConnector struct {
	driver      driver.Driver
	path        string
	queries     atomic.Int64
	beforeQuery func(n int64)
}

func (c *countingConnector) Driver() driver.Driver { return c.driver }

func (c *countingConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.path)
	if err != nil {
		return nil, err
	}
	return &countingConn{Conn: conn, counter: c}, nil
}

type countingConn struct {
	driver.Conn
	counter *countingConnector
}

func (c *countingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	n := c.counter.queries.Add(1)
	if c.counter.beforeQuery != nil {
		c.counter.beforeQuery(n)
	}
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
}

func TestSearchWildcardLoadsHitsInOneQuery(t *testing.T) {
	db, path := openFileDB(t, 60)
	counter := &countingConnector{driver: db.Driver(), path: path}
	counted := sql.OpenDB(counter)
	t.Cleanup(func() { _ = counted.Close() })
	repo := NewSQLiteRepository(counted)
	plain := NewSQLiteRepository(db)
	ctx := context.Background()

	for _, limit := range []int{1, 50} {
		counter.queries.Store(0)
		entries, counts, err := repo.SearchWildcard(ctx, SearchQuery{Query: "wor*", WildcardPattern: "wor%", Limit: limit})
		if err != nil {
			t.Fatalf("limit %d: %v", limit, err)
		}
		if len(entries) != limit || counts.Total != 60 {
			t.Fatalf("limit %d: got %d entries of %d", limit, len(entries), counts.Total)
		}
		if got := counter.queries.Load(); got != 2 {
			t.Fatalf("limit %d: %d pool queries, want 2 (scan and load)", limit, got)
		}
		// All entries tie on rank, so they come back in ID order, loaded in full.
		for i, e := range entries {
			want, err := plain.GetByID(ctx, e.ID)
			if err != nil {
				t.Fatalf("get %s: %v", e.ID, err)
			}
			if !reflect.DeepEqual(e, *want) || (i > 0 && entries[i-1].ID >= e.ID) {
				t.Fatalf("limit %d: entry %d is %+v, want %+v in ID order", limit, i, e, *want)
			}
		}
	}

	// An entry removed between the scan and the load is reported as not found.
	counter.queries.Store(0)
	counter.beforeQuery = func(n int64) {
		if n == 2 {
			if _, err := db.Exec(`DELETE FROM entries WHERE id = 'w0'`); err != nil {
				t.Errorf("delete: %v", err)
			}
		}
	}
	_, _, err := repo.SearchWildcard(ctx, SearchQuery{Query: "wor*", WildcardPattern: "wor%", Limit: 5})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
