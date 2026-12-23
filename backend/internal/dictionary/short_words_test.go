package dictionary

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestBuildFTSShortWords(t *testing.T) {
	for _, c := range []struct {
		name, raw string
		whole     bool
		want      string
	}{
		{"five short words stay prefixes", "gau p o w e r", false, `"gau"* "p"* "o"* "w"* "e"* "r"*`},
		{"six short words match whole", "a b c d e f water", false, `"a" "b" "c" "d" "e" "f" "water"*`},
		{"joined words count by their last word", "x,a y,b z,c d e f a,to", false, `"x,a" "y,b" "z,c" "d" "e" "f" "a,to"*`},
		{"accented single letters count", "á é ö b\u0301 c d", false, `"á" "é" "ö" "b́" "c" "d"`},
		{"accented two-letter words are not short", "tö tè a b c d e", false, `"tö"* "tè"* "a"* "b"* "c"* "d"* "e"*`},
		{"single letters of other scripts count", "б в г д ж з", false, `"б" "в" "г" "д" "ж" "з"`},
		{"punctuation alone does not count", "gau p o w e r . , &", false, `"gau"* "p"* "o"* "w"* "e"* "r"* "."* ","* "&"*`},
		{"punctuation alone is never dropped", ". . . . water", false, `"."* "."* "."* "."* "water"*`},
		{"Han words stay prefixes", "我 你 佢 水 火 山 a b c d e f", false, `"我"* "你"* "佢"* "水"* "火"* "山"* "a" "b" "c" "d" "e" "f"`},
		{"copies count before they are dropped", "a a a a a a", false, `"a" "a" "a"`},
		{"whole-word mode", "a b c d e f water é 我", true, `"a" "b" "c" "d" "e" "f" "water" "é" "我"*`},
	} {
		if got := buildFTS(c.raw, c.whole); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestBuildFTSRepeatedWords(t *testing.T) {
	for _, c := range []struct{ name, raw, want string }{
		{"three copies are kept", "so so so", `"so"* "so"* "so"*`},
		{"a fourth copy is dropped", "so so so so", `"so"* "so"* "so"*`},
		{"case and punctuation variants", "Water water, WATER! water. ice", `"Water"* "water,"* "WATER!"* "ice"*`},
		{"accented spellings of one word", "to tö tó tò water", `"to"* "tö"* "tó"* "water"*`},
		{"different accented words are kept", "tö tö tö tè né nà nî nü", `"tö"* "tö"* "tö"* "tè"* "né"* "nà"* "nî"* "nü"*`},
		{"different joined words are kept", "a,to a,so a,do a,go", `"a,to"* "a,so"* "a,do"* "a,go"*`},
	} {
		if got := buildFTSQuery(c.raw); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestIndexKey(t *testing.T) {
	for raw, want := range map[string]string{
		"Water":              "water",
		"cafe\u0301":         "cafe",
		"ca\u0301fe":         "cafe",
		"CAF\u00c9":          "cafe",
		"t\u00f6":            "to",
		"t\u00e8":            "te",
		"t\u1ed9":            "t\u1ed9", // the index keeps this letter
		"a,to":               "a to",
		"'s!":                "s",
		"\u043a\u043e\u0442": "\u043a\u043e\u0442",
		"唔該":                 "唔該",
		"a\u00b7to":          "a to",
		"...":                "",
		"\u3002":             "",
	} {
		if got := indexKey(raw); got != want {
			t.Errorf("indexKey(%q) = %q, want %q", raw, got, want)
		}
	}
}

// Tokens that share a key must be read as the same words by the index.
func TestIndexKeyAgreesWithTokenizer(t *testing.T) {
	db := setupEmptyDB(t)
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE VIRTUAL TABLE probe_terms USING fts5vocab(entries_fts, instance)`); err != nil {
		t.Fatalf("create vocabulary: %v", err)
	}
	var tokens []string
	for r := rune(1); r <= unicode.MaxRune; r++ {
		// Every symbol, mark and separator and every low or Latin letter; other letters are sampled.
		if utf8.ValidRune(r) && (r < 0x3100 || r%97 == 0 ||
			unicode.In(r, unicode.Latin, unicode.P, unicode.S, unicode.Z, unicode.M, unicode.Cc, unicode.Cf)) {
			tokens = append(tokens, string(r), "q"+string(r)+"q")
		}
	}
	for mark := rune(0x300); mark < 0x370; mark++ {
		for _, base := range []string{"a", "E", "\u00f6", "\u0438", "\u03b1", "1", "水"} {
			tokens = append(tokens, base+string(mark), base+string(mark)+"q")
		}
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	insert, err := tx.Prepare(`INSERT INTO entries_fts (rowid, english_text) VALUES (?, ?)`)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	for i, token := range tokens {
		if _, err := insert.Exec(i, token); err != nil {
			t.Fatalf("insert %q: %v", token, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	rows, err := db.Query(`SELECT doc, term FROM probe_terms ORDER BY doc, offset`)
	if err != nil {
		t.Fatalf("query vocabulary: %v", err)
	}
	defer rows.Close()
	words := make([]string, len(tokens))
	for rows.Next() {
		var doc int
		var term string
		if err := rows.Scan(&doc, &term); err != nil {
			t.Fatalf("scan: %v", err)
		}
		words[doc] = strings.TrimSpace(words[doc] + " " + term)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read vocabulary: %v", err)
	}

	first := map[string]int{}
	failures := 0
	for i, token := range tokens {
		key := indexKey(token)
		j, seen := first[key]
		if !seen {
			first[key] = i
		}
		switch {
		case key == "" && words[i] != "":
			t.Errorf("%+q has no key but the index reads %+q", token, words[i])
		case seen && words[i] != words[j]:
			t.Errorf("%+q and %+q share key %+q; the index reads %+q and %+q", token, tokens[j], key, words[i], words[j])
		default:
			continue
		}
		if failures++; failures == 20 {
			t.FailNow()
		}
	}
}

func TestSearchRepeatedWordsKeepMatches(t *testing.T) {
	repo := NewSQLiteRepository(setupTestDB(t))
	search := func(query string) []Entry {
		got, err := repo.Search(context.Background(), SearchQuery{Query: query, Limit: 10})
		if err != nil {
			t.Fatalf("%q: %v", query, err)
		}
		return got
	}
	want := search("thank you")
	if len(want) == 0 {
		t.Fatal("no matches for the plain query")
	}
	if got := search("thank thank thank thank you"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestServiceSearchRejectsNUL(t *testing.T) {
	svc := NewService(&mockRepo{
		searchFn: func(context.Context, SearchQuery) ([]Entry, error) {
			t.Error("repository searched")
			return nil, nil
		},
		wildcardFn: func(context.Context, SearchQuery) ([]Entry, TypeCounts, error) {
			t.Error("repository searched")
			return nil, TypeCounts{}, nil
		},
	})
	for _, query := range []string{"\x00water", "wa\x00ter", "water\x00", "\x00", " \x00 ", "wat*\x00", "水\x00"} {
		if _, err := svc.Search(context.Background(), SearchQuery{Query: query}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%q: err = %v, want ErrInvalidInput", query, err)
		}
	}
}

func TestServiceSearchSkipsIdenticalJyutpingRetry(t *testing.T) {
	for _, c := range []struct {
		query, wordType string
		searches        int
	}{
		{"m goi", "", 1},
		{"M4   Goi1", "", 1},
		{"mgoi", "", 2},
		{"m goi", "noun", 2},
	} {
		var searched []SearchQuery
		svc := NewService(&mockRepo{searchFn: func(_ context.Context, q SearchQuery) ([]Entry, error) {
			searched = append(searched, q)
			return nil, nil
		}})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: c.query, WordType: c.wordType}); err != nil {
			t.Fatalf("%q: %v", c.query, err)
		}
		if len(searched) != c.searches {
			t.Errorf("%q type %q: %d searches, want %d", c.query, c.wordType, len(searched), c.searches)
		}
	}
}

func TestServiceSearchSkipsCountWhenEmpty(t *testing.T) {
	counted := 0
	svc := NewService(&mockRepo{
		searchFn: func(context.Context, SearchQuery) ([]Entry, error) { return nil, nil },
		countFn: func(context.Context, SearchQuery) (TypeCounts, error) {
			counted++
			return TypeCounts{Total: 3, ByType: map[string]int{"noun": 3}}, nil
		},
		listFn: func(context.Context, ListQuery) ([]Entry, int, error) { return nil, 7, nil },
	})

	got, err := svc.Search(context.Background(), SearchQuery{Query: "zzz"})
	want := SearchResult{Query: "zzz", Entries: []Entry{}, TypeCounts: map[string]int{}}
	if err != nil || counted != 0 || !reflect.DeepEqual(got, want) {
		t.Errorf("unfiltered: %+v, %d counts, err %v", got, counted, err)
	}

	got, err = svc.Search(context.Background(), SearchQuery{Query: "zzz", WordType: "noun"})
	if err != nil || counted != 1 || got.Total != 3 {
		t.Errorf("type filter: %+v, %d counts, err %v", got, counted, err)
	}

	page, err := svc.ListWords(context.Background(), ListQuery{Offset: 100})
	if err != nil || page.Total != 7 || len(page.Entries) != 0 {
		t.Errorf("paging past the end: %+v, err %v", page, err)
	}
}
