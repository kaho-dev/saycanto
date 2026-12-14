package dictionary

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	seed := []Entry{
		{
			ID:           "m4-goi1",
			English:      []string{"thank you", "please", "excuse me"},
			Jyutping:     "m4 goi1",
			Traditional:  "唔該",
			Simplified:   "唔该",
			PartOfSpeech: "expression",
			Register:     "spoken",
			Examples:     []Example{{Jyutping: "m4 goi1", Cantonese: "唔該", English: "Please"}},
		},
		{
			ID:           "seoi2",
			English:      []string{"water"},
			Jyutping:     "seoi2",
			Traditional:  "水",
			Simplified:   "水",
			PartOfSpeech: "noun",
			Register:     "both",
			Classifier:   "bui1 (杯)",
		},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatalf("insert entries: %v", err)
	}
	return db
}

func TestSQLiteRepositorySearchAndGetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Search English phrase
	entries, err := repo.Search(ctx, SearchQuery{Query: "thank", Limit: 10})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "m4-goi1" {
		t.Fatalf("expected m4-goi1, got %+v", entries)
	}

	// Search Jyutping prefix with register filter
	entries, err = repo.Search(ctx, SearchQuery{Query: "seoi", Register: "spoken", Limit: 10})
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "seoi2" {
		t.Fatalf("expected seoi2 (register 'both' matches 'spoken'), got %+v", entries)
	}

	// Sanitized FTS characters should not fail
	entries, err = repo.Search(ctx, SearchQuery{Query: `"thank"* (you):`, Limit: 10})
	if err != nil {
		t.Fatalf("sanitized search error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	// GetByID found
	got, err := repo.GetByID(ctx, "m4-goi1")
	if err != nil {
		t.Fatalf("GetByID error: %v", err)
	}
	if got.Jyutping != "m4 goi1" || len(got.Examples) != 1 {
		t.Fatalf("unexpected entry: %+v", got)
	}

	// GetByID not found
	_, err = repo.GetByID(ctx, "non-existent")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSQLiteRepositoryList(t *testing.T) {
	db := setupTestDB(t)
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// List all with deterministic order (spoken first, then both)
	entries, total, err := repo.List(ctx, ListQuery{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	if total != 2 || len(entries) != 2 {
		t.Fatalf("expected total=2 and 2 entries, got total=%d len=%d", total, len(entries))
	}
	if entries[0].ID != "m4-goi1" || entries[1].ID != "seoi2" {
		t.Fatalf("unexpected order: %+v", entries)
	}

	// Pagination with limit & offset
	entries, total, err = repo.List(ctx, ListQuery{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("list pagination error: %v", err)
	}
	if total != 2 || len(entries) != 1 || entries[0].ID != "seoi2" {
		t.Fatalf("expected total=2 and seoi2, got total=%d entries=%+v", total, entries)
	}

	// Register filter
	entries, total, err = repo.List(ctx, ListQuery{Register: "spoken", Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("list register error: %v", err)
	}
	if total != 2 || len(entries) != 2 {
		t.Fatalf("expected spoken+both to match 2 entries, got total=%d len=%d", total, len(entries))
	}

	entries, total, err = repo.List(ctx, ListQuery{Register: "formal", Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("list formal error: %v", err)
	}
	if total != 1 || len(entries) != 1 || entries[0].ID != "seoi2" {
		t.Fatalf("expected formal+both to match seoi2, got total=%d entries=%+v", total, entries)
	}
}

func TestSQLiteRepositorySearchRanking(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	seed := []Entry{
		{ID: "zai3-seoi2", English: []string{"water restriction", "water rationing"}, Jyutping: "zai3 seoi2", Traditional: "制水", Simplified: "制水", Register: "spoken"},
		{ID: "zeng2-seoi2", English: []string{"water from a water well"}, Jyutping: "zeng2 seoi2", Traditional: "井水", Simplified: "井水", Register: "spoken"},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both"},
		{ID: "sik6-maan5-faan6", English: []string{"to have supper dinner"}, Jyutping: "sik6 maan5 faan6", Traditional: "食晚飯", Simplified: "食晚饭", Register: "spoken"},
		{ID: "sik6-je5", English: []string{"to eat"}, Jyutping: "sik6 je5", Traditional: "食嘢", Simplified: "食嘢", Register: "spoken"},
		{ID: "gong2-sik6", English: []string{"formal eating"}, Jyutping: "gong2 sik6", Traditional: "講食", Simplified: "讲食", Register: "formal"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatalf("insert: %v", err)
	}
	repo := NewSQLiteRepository(db)

	cases := []struct{ query, wantFirst string }{
		{"water", "seoi2"},       // exact gloss beats spoken partial matches
		{"  Water ", "seoi2"},    // case and whitespace insensitive
		{"eat", "sik6-je5"},      // "to eat" counts as exact for verbs
		{"seoi2", "seoi2"},       // exact Jyutping
		{"水", "seoi2"},           // exact headword
		{"sik6 je5", "sik6-je5"}, // exact multi-syllable Jyutping
	}
	for _, c := range cases {
		got, err := repo.Search(context.Background(), SearchQuery{Query: c.query, Limit: 10})
		if err != nil {
			t.Fatalf("%q: %v", c.query, err)
		}
		if len(got) == 0 || got[0].ID != c.wantFirst {
			ids := make([]string, len(got))
			for i, e := range got {
				ids[i] = e.ID
			}
			t.Errorf("%q: want %s first, got %v", c.query, c.wantFirst, ids)
		}
	}
}

// Compact and tone-less Jyutping queries, normalised by the service, find the
// same entry as their spaced form, without touching English searches.
func TestServiceNormalizesCompactJyutpingEndToEnd(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "m4-goi1", English: []string{"thank you", "please", "excuse me"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken", WordTypes: []string{"expression"}},
		{ID: "nei5-hou2", English: []string{"hello"}, Jyutping: "nei5 hou2", Traditional: "你好", Simplified: "你好", Register: "spoken", WordTypes: []string{"interjection"}},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both", WordTypes: []string{"noun"}},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewSQLiteRepository(db))
	ctx := context.Background()

	cases := []struct {
		query     string
		wordType  string
		wantID    string
		wantTotal int
		wantType  string
	}{
		{"mgoi", "", "m4-goi1", 1, "expression"},
		{"m4goi1", "", "m4-goi1", 1, "expression"},
		{"m4 goi1", "", "m4-goi1", 1, "expression"},
		{"m goi", "", "m4-goi1", 1, "expression"},
		{"mgoi", "expression", "m4-goi1", 1, "expression"},
		{"m goi", "expression", "m4-goi1", 1, "expression"},
		{"neihou", "", "nei5-hou2", 1, "interjection"},
		{"nei hou", "", "nei5-hou2", 1, "interjection"},
		{"nei5 hou2", "", "nei5-hou2", 1, "interjection"},
		{"water", "", "seoi2", 1, "noun"},
		// A single-syllable prefix query stays unchanged: "goi" prefix-matches the
		// stored "goi1" in the entry list, but whole-word counting (as before) finds none.
		{"goi", "", "m4-goi1", 0, ""},
		// Ambiguous English words must not enter the Jyutping retry, so they
		// return nothing instead of surfacing unrelated Cantonese entries.
		{"bean", "", "", 0, ""},
		{"doze", "", "", 0, ""},
	}
	for _, c := range cases {
		res, err := svc.Search(ctx, SearchQuery{Query: c.query, WordType: c.wordType, Limit: 10})
		if err != nil {
			t.Fatalf("%q: %v", c.query, err)
		}
		if c.wantID == "" {
			if len(res.Entries) != 0 {
				ids := make([]string, len(res.Entries))
				for i, e := range res.Entries {
					ids[i] = e.ID
				}
				t.Errorf("%q: want no entries, got %v", c.query, ids)
			}
		} else if len(res.Entries) == 0 || res.Entries[0].ID != c.wantID {
			ids := make([]string, len(res.Entries))
			for i, e := range res.Entries {
				ids[i] = e.ID
			}
			t.Errorf("%q: want %s first, got %v", c.query, c.wantID, ids)
		}
		if res.Total != c.wantTotal {
			t.Errorf("%q: total = %d, want %d", c.query, res.Total, c.wantTotal)
		}
		if c.wantType != "" && res.TypeCounts[c.wantType] != c.wantTotal {
			t.Errorf("%q: typeCounts[%q] = %d, want %d (counts %v)", c.query, c.wantType, res.TypeCounts[c.wantType], c.wantTotal, res.TypeCounts)
		}
	}
}

func TestSQLiteRepositorySearchCuratedBoost(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "hek3", English: []string{"to eat", "to consume"}, Jyutping: "hek3", Traditional: "吃", Simplified: "吃", Register: "spoken", Source: SourceCCCanto},
		{ID: "sik6-faan6", English: []string{"eat", "have a meal", "dine"}, Jyutping: "sik6 faan6", Traditional: "食飯", Simplified: "食饭", Register: "spoken", Source: SourceCustom},
		{ID: "sik6-maan5-faan6", English: []string{"to have supper dinner"}, Jyutping: "sik6 maan5 faan6", Traditional: "食晚飯", Simplified: "食晚饭", Register: "spoken", Source: SourceCCCanto},
		{ID: "sik6-je5", English: []string{"to eat"}, Jyutping: "sik6 je5", Traditional: "食嘢", Simplified: "食嘢", Register: "spoken", Source: SourceCCCanto},
		{ID: "zou2-san4", English: []string{"good morning"}, Jyutping: "zou2 san4", Traditional: "早晨", Simplified: "早晨", Register: "spoken", Source: SourceCustom},
		{ID: "faan6", English: []string{"rice", "meal"}, Jyutping: "faan6", Traditional: "飯", Simplified: "饭", Register: "spoken", Source: SourceCCCanto},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatalf("insert: %v", err)
	}
	repo := NewSQLiteRepository(db)

	ids := func(q string) []string {
		got, err := repo.Search(context.Background(), SearchQuery{Query: q, Limit: 10})
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		out := make([]string, len(got))
		for i, e := range got {
			out[i] = e.ID
		}
		return out
	}

	// Among exact matches, the curated entry comes first.
	if got := ids("eat"); got[0] != "sik6-faan6" {
		t.Errorf("eat: want curated sik6-faan6 first, got %v", got)
	}
	// An exact CC-Canto match still beats a curated partial match ("faan6" is in sik6-faan6's Jyutping).
	if got := ids("faan6"); got[0] != "faan6" || got[1] != "sik6-faan6" {
		t.Errorf("faan6: want [faan6 sik6-faan6 ...], got %v", got)
	}
	// Source survives the round trip.
	e, err := repo.GetByID(context.Background(), "zou2-san4")
	if err != nil || e.Source != SourceCustom {
		t.Errorf("GetByID source: got %+v, err %v", e, err)
	}
}

// A database built before the source column existed is upgraded in place.
func TestInitSchemaAddsSourceColumnToOldDatabase(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE entries (id TEXT PRIMARY KEY, english_json TEXT NOT NULL, jyutping TEXT NOT NULL,
		traditional TEXT NOT NULL, simplified TEXT NOT NULL, part_of_speech TEXT NOT NULL DEFAULT '',
		register TEXT NOT NULL DEFAULT '', classifier TEXT NOT NULL DEFAULT '', notes TEXT NOT NULL DEFAULT '',
		examples_json TEXT NOT NULL DEFAULT '[]');
		INSERT INTO entries (id, english_json, jyutping, traditional, simplified) VALUES ('seoi2', '["water"]', 'seoi2', '水', '水');`); err != nil {
		t.Fatalf("create old schema: %v", err)
	}
	for i := 0; i < 2; i++ { // idempotent
		if err := InitSchema(db); err != nil {
			t.Fatalf("InitSchema run %d: %v", i+1, err)
		}
	}
	e, err := NewSQLiteRepository(db).GetByID(context.Background(), "seoi2")
	if err != nil || e.Source != "" {
		t.Fatalf("old row after upgrade: %+v, err %v", e, err)
	}
}

func setupEmptyDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

// Starter words (the unfiltered list) show curated entries before bulk CC-Canto ones.
func TestSQLiteRepositoryListCuratedFirst(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "1-mok1", English: []string{"filefish"}, Jyutping: "1 mok1", Traditional: "1剝", Simplified: "1剥", Register: "spoken", Source: SourceCCCanto},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both", Source: SourceCustom},
		{ID: "aa1", English: []string{"oh"}, Jyutping: "aa1", Traditional: "吖", Simplified: "吖", Register: "spoken", Source: SourceCCCanto},
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken", Source: SourceCustom},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatalf("insert: %v", err)
	}
	got, total, err := NewSQLiteRepository(db).List(context.Background(), ListQuery{Limit: 10})
	if err != nil || total != 4 {
		t.Fatalf("list: total %d, err %v", total, err)
	}
	want := []string{"m4-goi1", "seoi2", "1-mok1", "aa1"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("position %d: want %s, got %s", i, id, got[i].ID)
		}
	}
}

func TestSQLiteRepositoryWordTypes(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "tung4", English: []string{"and", "with"}, Jyutping: "tung4", Traditional: "同", Simplified: "同", Register: "spoken", WordTypes: []string{"preposition", "conjunction"}},
		{ID: "tung4-maai4", English: []string{"and"}, Jyutping: "tung4 maai4", Traditional: "同埋", Simplified: "同埋", Register: "spoken", WordTypes: []string{"conjunction"}},
		{ID: "kap6", English: []string{"and", "to reach"}, Jyutping: "kap6", Traditional: "及", Simplified: "及", Register: "formal", WordTypes: []string{"verb", "conjunction"}},
		{ID: "wo4", English: []string{"and", "harmony"}, Jyutping: "wo4", Traditional: "和", Simplified: "和", Register: "formal"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	got, err := repo.Search(ctx, SearchQuery{Query: "and", WordType: "conjunction", Limit: 10})
	if err != nil || len(got) != 3 {
		t.Fatalf("conjunction filter: %d results, err %v", len(got), err)
	}
	e, _ := repo.GetByID(ctx, "tung4")
	if !reflect.DeepEqual(e.WordTypes, []string{"preposition", "conjunction"}) {
		t.Errorf("round trip word types = %v", e.WordTypes)
	}
	if w, _ := repo.GetByID(ctx, "wo4"); w.WordTypes != nil {
		t.Errorf("untyped entry = %v", w.WordTypes)
	}

	counts, err := repo.CountTypes(ctx, SearchQuery{Query: "and", WordType: "verb"})
	if err != nil {
		t.Fatal(err)
	}
	want := TypeCounts{Total: 4, Untyped: 1, ByType: map[string]int{"conjunction": 3, "preposition": 1, "verb": 1}}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("counts = %+v, want %+v", counts, want)
	}
	if c, _ := repo.CountTypes(ctx, SearchQuery{Query: "and", Register: "formal"}); c.Total != 2 {
		t.Errorf("formal total = %d", c.Total)
	}
	if c, _ := repo.CountTypes(ctx, SearchQuery{Query: "  "}); c.Total != 0 {
		t.Errorf("empty query total = %d", c.Total)
	}

	list, total, err := repo.List(ctx, ListQuery{WordType: "conjunction", Register: "spoken", Limit: 10})
	if err != nil || total != 2 || len(list) != 2 {
		t.Errorf("list: total %d len %d err %v", total, len(list), err)
	}
}

func TestAddColumnIfMissing(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// A table with two columns; jyutping already exists.
	if _, err := db.Exec(`CREATE TABLE entries (id TEXT PRIMARY KEY, jyutping TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}

	columnCount := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('entries')`).Scan(&n); err != nil {
			t.Fatalf("count columns: %v", err)
		}
		return n
	}

	// A column that already exists is left alone: no error, count unchanged.
	if err := addColumnIfMissing(db, "entries", "jyutping", "TEXT"); err != nil {
		t.Fatalf("existing column: %v", err)
	}
	if n := columnCount(); n != 2 {
		t.Fatalf("existing column count = %d, want 2", n)
	}

	// A missing column is added.
	if err := addColumnIfMissing(db, "entries", "freq", "REAL NOT NULL DEFAULT 0"); err != nil {
		t.Fatalf("add missing column: %v", err)
	}
	if n := columnCount(); n != 3 {
		t.Fatalf("after add column count = %d, want 3", n)
	}

	// The new column is real and queryable.
	var name string
	if err := db.QueryRow(`SELECT name FROM pragma_table_info('entries') WHERE name = 'freq'`).Scan(&name); err != nil {
		t.Fatalf("query new column: %v", err)
	}
	if name != "freq" {
		t.Fatalf("new column name = %q, want freq", name)
	}

	// Adding a column to a table that does not exist fails.
	if err := addColumnIfMissing(db, "nope", "col", "TEXT"); err == nil {
		t.Fatal("addColumnIfMissing on a missing table returned nil error")
	}

	// A database that is closed surfaces the query error instead of panicking.
	closed, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open second db: %v", err)
	}
	if err := closed.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
	if err := addColumnIfMissing(closed, "entries", "col", "TEXT"); err == nil {
		t.Fatal("addColumnIfMissing on a closed database returned nil error")
	}
}

func TestInsertEntriesCancelledContext(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = InsertEntries(ctx, db, []Entry{{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水"}})
	if err == nil {
		t.Fatal("InsertEntries with a cancelled context returned nil error")
	}
}

func TestInsertEntriesMissingTable(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// No InitSchema call, so neither the entries nor the entries_fts table exists.
	err = InsertEntries(context.Background(), db, []Entry{{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水"}})
	if err == nil {
		t.Fatal("InsertEntries without a schema returned nil error")
	}
}

func TestSQLiteRepositoryHanContainSearch(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "goi1", English: []string{"should"}, Jyutping: "goi1", Traditional: "該", Simplified: "该", Register: "formal"},
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken", WordTypes: []string{"expression"}},
		{ID: "jing1-goi1", English: []string{"ought to"}, Jyutping: "jing1 goi1", Traditional: "應該", Simplified: "应该", Register: "spoken", WordTypes: []string{"verb"}},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// A single character returns its exact/prefix headword first, then words
	// containing it below.
	got, err := repo.Search(ctx, SearchQuery{Query: "該", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != "goi1" {
		t.Fatalf("該: want [goi1 ...contained...] (3), got %+v", idsOf(got))
	}
	seen := map[string]bool{}
	for _, e := range got[1:] {
		seen[e.ID] = true
	}
	if !seen["m4-goi1"] || !seen["jing1-goi1"] {
		t.Fatalf("該: containment missing 唔該/應該: %+v", idsOf(got))
	}

	// A multi-character Han query still ranks the exact word first.
	got, err = repo.Search(ctx, SearchQuery{Query: "唔該", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "m4-goi1" {
		t.Fatalf("唔該: want [m4-goi1], got %+v", idsOf(got))
	}

	// Non-Han queries keep their FTS-only behaviour.
	if got, _ := repo.Search(ctx, SearchQuery{Query: "water", Limit: 10}); len(got) != 1 || got[0].ID != "seoi2" {
		t.Fatalf("water: want [seoi2], got %+v", idsOf(got))
	}

	// The count reflects containment matches too.
	counts, err := repo.CountTypes(ctx, SearchQuery{Query: "該"})
	if err != nil || counts.Total != 3 {
		t.Fatalf("該 count = %+v err %v", counts, err)
	}
}

// Quoting and special characters are bound as parameters in the fallback, so
// they cannot inject SQL or break the query.
func TestSQLiteRepositoryHanContainParameterized(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	for _, q := range []string{`該`, `該' OR '1'='1`, `該" OR "x"="x`, `該; DROP TABLE entries;--`, `該%_`} {
		if _, err := repo.Search(context.Background(), SearchQuery{Query: q, Limit: 10}); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		if _, err := repo.CountTypes(context.Background(), SearchQuery{Query: q}); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
	}
}

func idsOf(entries []Entry) []string {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	return ids
}

func TestCountTypesIgnoresPrefixMatches(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "so2-ji5", English: []string{"so", "therefore"}, Jyutping: "so2 ji5", Traditional: "所以", Simplified: "所以", WordTypes: []string{"conjunction"}},
		{ID: "di1", English: []string{"some"}, Jyutping: "di1", Traditional: "啲", Simplified: "啲", WordTypes: []string{"classifier"}},
		{ID: "je5", English: []string{"thing"}, Jyutping: "je5", Traditional: "嘢", Simplified: "嘢"},
		{ID: "je5-jam2", English: []string{"drinks"}, Jyutping: "je5 jam2", Traditional: "嘢飲", Simplified: "嘢饮"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	c, err := repo.CountTypes(context.Background(), SearchQuery{Query: "so"})
	if err != nil || c.Total != 1 || c.ByType["conjunction"] != 1 || c.ByType["classifier"] != 0 {
		t.Errorf("so: %+v err %v", c, err)
	}
	// Chinese characters still match as a prefix: 嘢 counts 嘢 and 嘢飲.
	if c, _ := repo.CountTypes(context.Background(), SearchQuery{Query: "嘢"}); c.Total != 2 || c.Untyped != 2 {
		t.Errorf("嘢: %+v", c)
	}
	// With a type filter the list uses whole words too, so it agrees with the count.
	if got, _ := repo.Search(context.Background(), SearchQuery{Query: "so", WordType: "classifier", Limit: 10}); len(got) != 0 {
		t.Errorf("so + classifier should not list 啲 (some): %+v", got)
	}
	if got, _ := repo.Search(context.Background(), SearchQuery{Query: "so", Limit: 10}); len(got) != 2 {
		t.Errorf("unfiltered so should still prefix-match some: %d", len(got))
	}
	if got := buildFTSWholeWordQuery(`m4 "goi1" 唔`); got != `"m4" "goi1" "唔"*` {
		t.Errorf("whole-word FTS = %s", got)
	}
}

// searchExact matches only entries whose meaning exactly equals the query, so a
// short common word ("so", "and") skips the huge prefix/whole-word scan that
// makes it slow.
func TestSQLiteRepositorySearchExact(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "so2-ji5", English: []string{"so", "therefore"}, Jyutping: "so2 ji5", Traditional: "所以", Simplified: "所以", WordTypes: []string{"conjunction"}},
		{ID: "di1", English: []string{"some"}, Jyutping: "di1", Traditional: "啲", Simplified: "啲", WordTypes: []string{"classifier"}},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水"},
		{ID: "tung4", English: []string{"and"}, Jyutping: "tung4", Traditional: "同", Simplified: "同"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// "so" exact-matches only the entry glossed "so", not "some".
	if got, _ := repo.Search(ctx, SearchQuery{Query: "so", ExactOnly: true, Limit: 10}); len(got) != 1 || got[0].ID != "so2-ji5" {
		t.Errorf("so: want [so2-ji5], got %+v", idsOf(got))
	}
	// "some" exact-matches 啲.
	if got, _ := repo.Search(ctx, SearchQuery{Query: "some", ExactOnly: true, Limit: 10}); len(got) != 1 || got[0].ID != "di1" {
		t.Errorf("some: want [di1], got %+v", idsOf(got))
	}
	// "and" exact-matches 同.
	if got, _ := repo.Search(ctx, SearchQuery{Query: "and", ExactOnly: true, Limit: 10}); len(got) != 1 || got[0].ID != "tung4" {
		t.Errorf("and: want [tung4], got %+v", idsOf(got))
	}
	// "wa" has no exact meaning.
	if got, _ := repo.Search(ctx, SearchQuery{Query: "wa", ExactOnly: true, Limit: 10}); len(got) != 0 {
		t.Errorf("wa: want no entries, got %+v", idsOf(got))
	}
	// Exact search honours the register filter.
	if got, _ := repo.Search(ctx, SearchQuery{Query: "and", ExactOnly: true, Register: "formal", Limit: 10}); len(got) != 0 {
		t.Errorf("and formal: want no entries (tung4 is untyped register), got %+v", idsOf(got))
	}
}

// A 1-2 character English query returns its exact meanings and skips the
// type-count breakdown, deriving the breakdown from the entries it returned, so
// the list, total and counts stay fast and consistent with each other. A short
// query with no exact meaning falls back to prefix matching, while a 3+ character
// query keeps the full whole-word type count.
func TestShortQueryCountConsistency(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "dou3", English: []string{"to", "until"}, Jyutping: "dou3", Traditional: "到", Simplified: "到", WordTypes: []string{"preposition"}},
		{ID: "heoi3", English: []string{"to go", "go"}, Jyutping: "heoi3", Traditional: "去", Simplified: "去", WordTypes: []string{"verb"}},
		{ID: "gam1-jat6", English: []string{"today"}, Jyutping: "gam1 jat6", Traditional: "今日", Simplified: "今日", WordTypes: []string{"noun"}},
		{ID: "tung4", English: []string{"and"}, Jyutping: "tung4", Traditional: "同", Simplified: "同", WordTypes: []string{"conjunction"}},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", WordTypes: []string{"noun"}},
		{ID: "di1", English: []string{"some"}, Jyutping: "di1", Traditional: "啲", Simplified: "啲", WordTypes: []string{"classifier"}},
		{ID: "jat1", English: []string{"a"}, Jyutping: "jat1", Traditional: "一", Simplified: "一"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewSQLiteRepository(db))
	ctx := context.Background()

	// "to" is short: only the exact meaning "to" matches, so "to go" stays out and
	// the breakdown is derived from the returned entry.
	res, err := svc.Search(ctx, SearchQuery{Query: "to", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "dou3" {
		t.Errorf("to: want [dou3], got %+v", idsOf(res.Entries))
	}
	if res.Total != 1 || res.TypeCounts["preposition"] != 1 || res.Untyped != 0 {
		t.Errorf("to: total/typeCounts/untyped = %d/%v/%d, want 1/{preposition:1}/0", res.Total, res.TypeCounts, res.Untyped)
	}

	// "a" is a 1-character short query: exact match, derived breakdown, untyped.
	res, err = svc.Search(ctx, SearchQuery{Query: "a", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "jat1" {
		t.Errorf("a: want [jat1], got %+v", idsOf(res.Entries))
	}
	if res.Total != 1 || res.Untyped != 1 || len(res.TypeCounts) != 0 {
		t.Errorf("a: total/typeCounts/untyped = %d/%v/%d, want 1/{}/1", res.Total, res.TypeCounts, res.Untyped)
	}

	// "and" is 3 characters, so it keeps the full whole-word type count.
	res, err = svc.Search(ctx, SearchQuery{Query: "and", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "tung4" || res.Total != 1 || res.TypeCounts["conjunction"] != 1 {
		t.Errorf("and: want [tung4] total 1 conjunction 1, got %+v total %d counts %v", idsOf(res.Entries), res.Total, res.TypeCounts)
	}

	// A short query with no exact meaning falls back to prefix matching.
	res, err = svc.Search(ctx, SearchQuery{Query: "wa", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "seoi2" || res.Total != 1 || res.TypeCounts["noun"] != 1 {
		t.Errorf("wa: want [seoi2] total 1 noun 1 via prefix fallback, got %+v total %d", idsOf(res.Entries), res.Total)
	}

	// A single-syllable Jyutping query keeps prefix behaviour, so "di" finds the
	// stored toned form "di1" instead of whole-word matching to nothing.
	res, err = svc.Search(ctx, SearchQuery{Query: "di", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ID != "di1" || res.Total != 1 || res.TypeCounts["classifier"] != 1 {
		t.Errorf("di: want [di1] total 1 classifier 1 via prefix fallback, got %+v total %d", idsOf(res.Entries), res.Total)
	}
}

// A toned single-syllable Jyutping query is not a short English query, so it keeps
// prefix matching: a standalone entry ("m4") must not shadow the longer words that
// start with it ("m4 goi1").
func TestTonedJyutpingKeepsPrefixMatching(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "m4", English: []string{"not"}, Jyutping: "m4", Traditional: "唔", Simplified: "唔", WordTypes: []string{"adverb"}},
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", WordTypes: []string{"expression"}},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewSQLiteRepository(db))
	ctx := context.Background()

	res, err := svc.Search(ctx, SearchQuery{Query: "m4", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 || res.Entries[0].ID != "m4" || res.Entries[1].ID != "m4-goi1" {
		t.Errorf("m4: want [m4 m4-goi1], got %+v", idsOf(res.Entries))
	}
	if res.Total != 2 || res.TypeCounts["adverb"] != 1 || res.TypeCounts["expression"] != 1 {
		t.Errorf("m4: counts = total %d %v, want total 2 with adverb 1 and expression 1", res.Total, res.TypeCounts)
	}

	// The tone-less form "m" is short, has no exact meaning, so it prefix-matches
	// the same entries.
	res, err = svc.Search(ctx, SearchQuery{Query: "m", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 || res.Entries[0].ID != "m4" || res.Entries[1].ID != "m4-goi1" {
		t.Errorf("m: want [m4 m4-goi1], got %+v", idsOf(res.Entries))
	}
}
