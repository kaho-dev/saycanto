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
		// stored "goi1" in the entry list. Whole-word counting finds none, so the
		// total falls back to the number of entries returned.
		{"goi", "", "m4-goi1", 1, ""},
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

func TestSQLiteRepositoryWildcardSearch(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both", Source: SourceCustom, WordTypes: []string{"noun"}},
		{ID: "sap1", English: []string{"wet"}, Jyutping: "sap1", Traditional: "食", Simplified: "食", Register: "spoken", Source: SourceCustom, WordTypes: []string{"adjective"}},
		{ID: "wui2", English: []string{"wet wipes"}, Jyutping: "wui2", Traditional: "飯", Simplified: "饭", Register: "formal", Source: SourceCCCanto, WordTypes: []string{"noun"}, Frequency: 5.0},
		{ID: "pct", English: []string{"100% done"}, Jyutping: "pct", Traditional: "啲", Simplified: "啲", Register: "spoken", WordTypes: []string{"adverb"}},
		{ID: "underscore", English: []string{"say_canto"}, Jyutping: "under", Traditional: "嘢", Simplified: "嘢", Register: "spoken"},
		{ID: "quoted", English: []string{`he said "hi"`}, Jyutping: "quoted", Traditional: "同", Simplified: "同", Register: "formal", WordTypes: []string{"verb"}},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewSQLiteRepository(db))
	ctx := context.Background()

	t.Run("question mark matches exactly one character", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "w?t", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"sap1", "wui2"}) {
			t.Errorf("w?t = %v, want [sap1 wui2]", got)
		}
		if res.Total != 2 {
			t.Errorf("w?t total = %d, want 2", res.Total)
		}
		res, err = svc.Search(ctx, SearchQuery{Query: "w??t", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Entries) != 0 {
			t.Errorf("w??t = %v, want none", idsOf(res.Entries))
		}
	})

	t.Run("star matches zero or more characters", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "wa*r", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"seoi2"}) {
			t.Errorf("wa*r = %v, want [seoi2]", got)
		}
		res, err = svc.Search(ctx, SearchQuery{Query: "water*", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"seoi2"}) {
			t.Errorf("water* = %v, want [seoi2]", got)
		}
	})

	t.Run("literal percent underscore and quotes are matched literally", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "100%*", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"pct"}) {
			t.Errorf("100%%* = %v, want [pct]", got)
		}
		res, err = svc.Search(ctx, SearchQuery{Query: "say_c?nto", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"underscore"}) {
			t.Errorf("say_c?nto = %v, want [underscore]", got)
		}
		res, err = svc.Search(ctx, SearchQuery{Query: `*"hi"*`, Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"quoted"}) {
			t.Errorf("quote pattern = %v, want [quoted]", got)
		}
	})

	t.Run("deterministic order favours curated then frequency", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "wet*", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"sap1", "wui2"}) {
			t.Errorf("wet* = %v, want [sap1 wui2]", got)
		}
	})

	t.Run("register and word type filters apply", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "wet*", Register: "formal", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"wui2"}) {
			t.Errorf("wet* formal = %v, want [wui2]", got)
		}
		res, err = svc.Search(ctx, SearchQuery{Query: "wet*", WordType: "noun", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"wui2"}) {
			t.Errorf("wet* noun = %v, want [wui2]", got)
		}
	})

	t.Run("type counts agree with results", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "wet*", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if res.Total != 2 || res.TypeCounts["noun"] != 1 || res.TypeCounts["adjective"] != 1 {
			t.Errorf("wet* result = total %d counts %v", res.Total, res.TypeCounts)
		}
	})

	t.Run("closed database returns an error", func(t *testing.T) {
		closed := setupEmptyDB(t)
		closed.Close()
		_, _, err := NewSQLiteRepository(closed).SearchWildcard(ctx, SearchQuery{Query: "w*", WildcardPattern: "w%", Limit: 5})
		if err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("Han and plain queries are unchanged", func(t *testing.T) {
		res, err := svc.Search(ctx, SearchQuery{Query: "water", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, []string{"seoi2"}) {
			t.Errorf("water = %v, want [seoi2]", got)
		}
		if _, err := svc.Search(ctx, SearchQuery{Query: "水", Limit: 50}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSQLiteRepositoryWildcardRanking(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "inside", English: []string{"a cold zorb here"}, Jyutping: "aa1", Source: SourceCustom, Frequency: 6},
		{ID: "curated", English: []string{"zorb"}, Jyutping: "bb1", Source: SourceCustom, Register: "formal", WordTypes: []string{"noun"}},
		{ID: "buried", English: []string{"x; y; zorb"}, Jyutping: "cc1", Frequency: 4.5, Register: "spoken", WordTypes: []string{"noun"}},
		{ID: "main", English: []string{"Zorb"}, Jyutping: "dd1", Frequency: 4, Register: "both", WordTypes: []string{"verb"}},
		{ID: "tie-b", English: []string{"zorb"}, Jyutping: "ee1", Frequency: 2},
		{ID: "tie-a", English: []string{"zorb"}, Jyutping: "ff1", Frequency: 2},
		{ID: "reading", English: []string{"other"}, Jyutping: "zorb6", Frequency: 1},
		{ID: "syllable", English: []string{"other"}, Jyutping: "gam1 zorb6", Frequency: 7},
		{ID: "crossing", English: []string{"zo rb"}, Jyutping: "gg1"},
		{ID: "nbsp", English: []string{"A\u00a0burnt\u00a0dog\u00a0dreads"}, Jyutping: "hh1\u00a0ii2"},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewSQLiteRepository(db))
	cases := []struct {
		q     SearchQuery
		want  []string
		total int
	}{
		{SearchQuery{Query: "z?rb*"}, []string{"curated", "main", "buried", "tie-a", "tie-b", "reading", "inside", "syllable"}, 8},
		{SearchQuery{Query: "z?rb*", Limit: 2}, []string{"curated", "main"}, 8},
		{SearchQuery{Query: "z?rb*", WordType: "noun"}, []string{"curated", "buried"}, 2},
		{SearchQuery{Query: "z?rb*", Register: "spoken"}, []string{"main", "buried"}, 2},
		{SearchQuery{Query: "z?rb*", Common: true}, []string{"buried", "inside", "syllable"}, 3},
		{SearchQuery{Query: "gam? zo*"}, []string{"syllable"}, 1},
		{SearchQuery{Query: "a burnt dog*"}, []string{"nbsp"}, 1},
		{SearchQuery{Query: "hh? ii2*"}, []string{"nbsp"}, 1},
		{SearchQuery{Query: "z***?rb**"}, []string{"curated", "main", "buried", "tie-a", "tie-b", "reading", "inside", "syllable"}, 8},
	}
	for _, c := range cases {
		res, err := svc.Search(context.Background(), c.q)
		if err != nil {
			t.Fatal(err)
		}
		if got := idsOf(res.Entries); !reflect.DeepEqual(got, c.want) || res.Total != c.total {
			t.Errorf("%+v = %v (total %d), want %v (total %d)", c.q, got, res.Total, c.want, c.total)
		}
		if c.q == cases[0].q && (res.TypeCounts["noun"] != 2 || res.TypeCounts["verb"] != 1 || res.Untyped != 5) {
			t.Errorf("counts = %v, untyped %d", res.TypeCounts, res.Untyped)
		}
	}
}

func TestSQLiteRepositoryWildcardBadRows(t *testing.T) {
	for name, column := range map[string]string{
		"unreadable candidate": "freq",         // fails the scan
		"unreadable match":     "english_json", // fails loading the full row
	} {
		t.Run(name, func(t *testing.T) {
			db := setupEmptyDB(t)
			if err := InsertEntries(context.Background(), db, []Entry{{ID: "a", English: []string{"zorb"}}}); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE entries SET ` + column + ` = 'broken'`); err != nil {
				t.Fatal(err)
			}
			_, _, err := NewSQLiteRepository(db).SearchWildcard(context.Background(), SearchQuery{Query: "zor*", WildcardPattern: "zor%", Limit: 5})
			if err == nil {
				t.Fatal("expected an error")
			}
		})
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

func TestFrequencyBand(t *testing.T) {
	cases := []struct {
		freq float64
		want string
	}{
		{0, "unknown"},
		{-1, "unknown"},
		{1.0, "rare"},
		{2.9, "rare"},
		{3.0, "uncommon"},
		{4.49, "uncommon"},
		{4.5, "common"},
		{6.0, "common"},
	}
	for _, c := range cases {
		if got := frequencyBand(c.freq); got != c.want {
			t.Errorf("frequencyBand(%v) = %q, want %q", c.freq, got, c.want)
		}
	}
}

func TestSQLiteRepositoryFrequencyBand(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both", Frequency: 5.5},
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken", Frequency: 4.2},
		{ID: "jing1-goi1", English: []string{"ought to"}, Jyutping: "jing1 goi1", Traditional: "應該", Simplified: "应该", Register: "spoken", Frequency: 2.0},
		{ID: "gong2-sik6", English: []string{"formal eating"}, Jyutping: "gong2 sik6", Traditional: "講食", Simplified: "讲食", Register: "formal", Frequency: 0},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	if got, _ := repo.Search(ctx, SearchQuery{Query: "water", Limit: 10}); len(got) != 1 || got[0].FrequencyBand != "common" {
		t.Errorf("search band = %+v, want common", got)
	}
	if got, _ := repo.GetByID(ctx, "m4-goi1"); got.FrequencyBand != "uncommon" {
		t.Errorf("get band = %q, want uncommon", got.FrequencyBand)
	}
	if got, _ := repo.GetByID(ctx, "jing1-goi1"); got.FrequencyBand != "rare" {
		t.Errorf("get band = %q, want rare", got.FrequencyBand)
	}
	if got, _ := repo.GetByID(ctx, "gong2-sik6"); got.FrequencyBand != "unknown" {
		t.Errorf("get band = %q, want unknown", got.FrequencyBand)
	}

	list, _, err := repo.List(ctx, ListQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	bands := map[string]string{}
	for _, e := range list {
		bands[e.ID] = e.FrequencyBand
	}
	want := map[string]string{
		"seoi2":      "common",
		"m4-goi1":    "uncommon",
		"jing1-goi1": "rare",
		"gong2-sik6": "unknown",
	}
	if !reflect.DeepEqual(bands, want) {
		t.Errorf("list bands = %v, want %v", bands, want)
	}
}

func TestSearchCommonOnly(t *testing.T) {
	db := setupEmptyDB(t)
	seed := []Entry{
		{ID: "zai3-seoi2", English: []string{"water restriction", "water rationing"}, Jyutping: "zai3 seoi2", Traditional: "制水", Simplified: "制水", Register: "spoken", Frequency: 5.0, WordTypes: []string{"noun"}},
		{ID: "zeng2-seoi2", English: []string{"water from a water well"}, Jyutping: "zeng2 seoi2", Traditional: "井水", Simplified: "井水", Register: "spoken", Frequency: 5.1, WordTypes: []string{"noun"}},
		{ID: "seoi2", English: []string{"water"}, Jyutping: "seoi2", Traditional: "水", Simplified: "水", Register: "both", Frequency: 4.0, WordTypes: []string{"noun"}},
		{ID: "goi1", English: []string{"should"}, Jyutping: "goi1", Traditional: "該", Simplified: "该", Register: "formal", Frequency: 5.0},
		{ID: "m4-goi1", English: []string{"thank you"}, Jyutping: "m4 goi1", Traditional: "唔該", Simplified: "唔该", Register: "spoken", Frequency: 1.0, WordTypes: []string{"expression"}},
		{ID: "jing1-goi1", English: []string{"ought to"}, Jyutping: "jing1 goi1", Traditional: "應該", Simplified: "应该", Register: "spoken", Frequency: 5.2, WordTypes: []string{"verb"}},
	}
	if err := InsertEntries(context.Background(), db, seed); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// English query: common entries only, matching the count.
	got, err := repo.Search(ctx, SearchQuery{Query: "water", Common: true, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(got); !reflect.DeepEqual(ids, []string{"zai3-seoi2", "zeng2-seoi2"}) {
		t.Errorf("water common entries = %v, want [zai3-seoi2 zeng2-seoi2]", ids)
	}
	counts, err := repo.CountTypes(ctx, SearchQuery{Query: "water", Common: true})
	if err != nil {
		t.Fatal(err)
	}
	if counts.Total != 2 || counts.ByType["noun"] != 2 || counts.Untyped != 0 {
		t.Errorf("water common counts = %+v, want total 2 noun 2 untyped 0", counts)
	}

	// Han query: the common filter also applies to the containment fallback.
	got, err = repo.Search(ctx, SearchQuery{Query: "該", Common: true, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(got); !reflect.DeepEqual(ids, []string{"goi1", "jing1-goi1"}) {
		t.Errorf("該 common entries = %v, want [goi1 jing1-goi1]", ids)
	}
	counts, err = repo.CountTypes(ctx, SearchQuery{Query: "該", Common: true})
	if err != nil {
		t.Fatal(err)
	}
	if counts.Total != 2 {
		t.Errorf("該 common count = %d, want 2", counts.Total)
	}

	// Without common, the filter is not applied and behaviour is unchanged.
	got, err = repo.Search(ctx, SearchQuery{Query: "water", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Errorf("water unfiltered entries = %d, want 3", len(got))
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
