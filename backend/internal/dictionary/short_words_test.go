package dictionary

import (
	"context"
	"errors"
	"reflect"
	"testing"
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
		{"accented words count", "á é tö b\u0301 c d", false, `"á" "é" "tö" "b́" "c" "d"`},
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
		{"different joined words are kept", "a,to a,so a,do a,go", `"a,to"* "a,so"* "a,do"* "a,go"*`},
	} {
		if got := buildFTSQuery(c.raw); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestIndexKey(t *testing.T) {
	for raw, want := range map[string]string{
		"Water":      "water",
		"cafe\u0301": "cafe",
		"Café":       "caf?",
		"tö":         "t?",
		"a,to":       "a to",
		"'s!":        "s",
		"кот":        "?",
		"唔該":         "唔該",
		"...":        "",
	} {
		if got := indexKey(raw); got != want {
			t.Errorf("indexKey(%q) = %q, want %q", raw, got, want)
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
