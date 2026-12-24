package dictionary

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type mockRepo struct {
	wildcardFn   func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error)
	searchFn     func(ctx context.Context, q SearchQuery) ([]Entry, error)
	getByIDFn    func(ctx context.Context, id string) (*Entry, error)
	listFn       func(ctx context.Context, q ListQuery) ([]Entry, int, error)
	countFn      func(ctx context.Context, q SearchQuery) (TypeCounts, error)
	meaningsFn   func(words []string) ([]MeaningCount, error)
	defaultTotal int
}

// CountTypes defaults to TotalFromSearch, which the service treats like any count; tests that
// check totals set countFn.
func (m *mockRepo) CountTypes(ctx context.Context, q SearchQuery) (TypeCounts, error) {
	if m.countFn != nil {
		return m.countFn(ctx, q)
	}
	return TypeCounts{Total: m.defaultTotal}, nil
}

func (m *mockRepo) CountMeanings(_ context.Context, words []string) ([]MeaningCount, error) {
	if m.meaningsFn != nil {
		return m.meaningsFn(words)
	}
	return make([]MeaningCount, len(words)), nil
}

func (m *mockRepo) Search(ctx context.Context, q SearchQuery) ([]Entry, error) {
	return m.searchFn(ctx, q)
}

func (m *mockRepo) SearchWildcard(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
	return m.wildcardFn(ctx, q)
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*Entry, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockRepo) List(ctx context.Context, q ListQuery) ([]Entry, int, error) {
	return m.listFn(ctx, q)
}

func TestServiceSearch(t *testing.T) {
	t.Run("empty query returns empty result without calling repo", func(t *testing.T) {
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				t.Fatal("repo should not be called on empty query")
				return nil, nil
			},
		})
		res, err := svc.Search(context.Background(), SearchQuery{Query: "   "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Total != 0 || len(res.Entries) != 0 {
			t.Fatalf("expected empty result, got %+v", res)
		}
	})

	t.Run("normalizes query, clamps limit, and validates register", func(t *testing.T) {
		var captured SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				captured = q
				return []Entry{{ID: "m4-goi1", Jyutping: "m4 goi1"}}, nil
			},
			defaultTotal: 1,
		})
		res, err := svc.Search(context.Background(), SearchQuery{
			Query:    "  thank you ",
			Register: " SPOKEN ",
			Limit:    999,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if captured.Query != "thank you" || captured.Register != "spoken" || captured.Limit != maxSearchLimit {
			t.Fatalf("unexpected normalized query: %+v", captured)
		}
		if res.Total != 1 || res.Entries[0].ID != "m4-goi1" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("defaults limit when <= 0 and handles nil slice from repo", func(t *testing.T) {
		var captured SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				captured = q
				return nil, nil
			},
		})
		res, err := svc.Search(context.Background(), SearchQuery{Query: "water", Limit: -5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if captured.Limit != defaultSearchLimit {
			t.Fatalf("expected default limit %d, got %d", defaultSearchLimit, captured.Limit)
		}
		if res.Entries == nil {
			t.Fatalf("expected non-nil empty slice")
		}
	})

	t.Run("rejects invalid register", func(t *testing.T) {
		svc := NewService(&mockRepo{})
		_, err := svc.Search(context.Background(), SearchQuery{Query: "water", Register: "invalid"})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("propagates repo error", func(t *testing.T) {
		repoErr := errors.New("db down")
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				return nil, repoErr
			},
		})
		_, err := svc.Search(context.Background(), SearchQuery{Query: "water"})
		if !errors.Is(err, repoErr) {
			t.Fatalf("expected %v, got %v", repoErr, err)
		}
	})
}

func TestServiceSearchNormalizesCompactJyutping(t *testing.T) {
	t.Run("retries with segmented Jyutping when the raw query finds nothing", func(t *testing.T) {
		var queries []string
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				queries = append(queries, q.Query)
				if q.Query == "mgoi" {
					return nil, nil
				}
				return []Entry{{ID: "m4-goi1", Jyutping: "m4 goi1"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				return TypeCounts{Total: 1, ByType: map[string]int{}}, nil
			},
		})
		res, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi", Limit: 10})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(queries) != 2 || queries[0] != "mgoi" || queries[1] != "m goi" {
			t.Fatalf("expected queries [mgoi, m goi], got %v", queries)
		}
		if len(res.Entries) != 1 || res.Entries[0].ID != "m4-goi1" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("keeps the raw query when it already finds results", func(t *testing.T) {
		var queries []string
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				queries = append(queries, q.Query)
				return []Entry{{ID: "seoi2"}}, nil
			},
			defaultTotal: 1,
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "water"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(queries) != 1 || queries[0] != "water" {
			t.Fatalf("expected a single 'water' query, got %v", queries)
		}
	})

	t.Run("counts the effective query when the raw query found nothing", func(t *testing.T) {
		var counted string
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				if q.Query == "mgoi" {
					return nil, nil
				}
				return []Entry{{ID: "m4-goi1", Jyutping: "m4 goi1"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				counted = q.Query
				return TypeCounts{Total: 1, ByType: map[string]int{}}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if counted != "m goi" {
			t.Fatalf("expected count for 'm goi', got %q", counted)
		}
	})
}

func TestServiceSearchJyutpingPrefix(t *testing.T) {
	t.Run("compact tone-less retry passes the prefix flag", func(t *testing.T) {
		var queries []SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				queries = append(queries, q)
				if q.Query == "mgoi" {
					return nil, nil
				}
				return []Entry{{ID: "m4-goi1"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				return TypeCounts{Total: 1, ByType: map[string]int{"expression": 1}}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi"}); err != nil {
			t.Fatal(err)
		}
		if len(queries) != 2 {
			t.Fatalf("want 2 search calls, got %d", len(queries))
		}
		if queries[0].Query != "mgoi" || queries[0].JyutpingPrefix {
			t.Fatalf("first search = %+v, want raw 'mgoi' without prefix", queries[0])
		}
		if queries[1].Query != "m goi" || !queries[1].JyutpingPrefix {
			t.Fatalf("retry search = %+v, want 'm goi' with prefix", queries[1])
		}
	})

	t.Run("spaced tone-less query counts with the prefix flag", func(t *testing.T) {
		var counted SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				return []Entry{{ID: "nei5-hou2"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				counted = q
				return TypeCounts{Total: 1, ByType: map[string]int{"interjection": 1}}, nil
			},
		})
		res, err := svc.Search(context.Background(), SearchQuery{Query: "nei hou"})
		if err != nil {
			t.Fatal(err)
		}
		if counted.Query != "nei hou" || !counted.JyutpingPrefix {
			t.Fatalf("count query = %+v, want 'nei hou' with prefix", counted)
		}
		if res.Total != 1 || res.TypeCounts["interjection"] != 1 {
			t.Fatalf("result = %+v", res)
		}
	})

	t.Run("type-filtered tone-less query keeps the prefix flag", func(t *testing.T) {
		var searched SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				searched = q
				if q.Query == "mgoi" {
					return nil, nil
				}
				return []Entry{{ID: "m4-goi1"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				return TypeCounts{Total: 1, ByType: map[string]int{"expression": 1}}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi", WordType: "expression"}); err != nil {
			t.Fatal(err)
		}
		if searched.Query != "m goi" || searched.WordType != "expression" || !searched.JyutpingPrefix {
			t.Fatalf("search query = %+v", searched)
		}
	})

	t.Run("toned spaced query keeps whole-word matching", func(t *testing.T) {
		var counted SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				return []Entry{{ID: "m4-goi1"}}, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				counted = q
				return TypeCounts{Total: 1}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "m4 goi1"}); err != nil {
			t.Fatal(err)
		}
		if counted.Query != "m4 goi1" || counted.JyutpingPrefix {
			t.Fatalf("count query = %+v, want 'm4 goi1' without prefix", counted)
		}
	})
}

func TestServiceSearchDoesNotRetryAmbiguousEnglish(t *testing.T) {
	for _, q := range []string{"bean", "doze", "water", "thank you"} {
		var queries []SearchQuery
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				queries = append(queries, q)
				return nil, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				return TypeCounts{}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: q}); err != nil {
			t.Fatal(err)
		}
		if len(queries) != 1 || queries[0].Query != q || queries[0].JyutpingPrefix {
			t.Fatalf("%q: want a single raw search without the Jyutping prefix, got %+v", q, queries)
		}
	}
}

func TestServiceSearchCommonOnly(t *testing.T) {
	var gotSearch, gotCount SearchQuery
	repo := &mockRepo{
		searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
			gotSearch = q
			return []Entry{{ID: "seoi2"}}, nil
		},
		countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
			gotCount = q
			return TypeCounts{Total: 1, ByType: map[string]int{"noun": 1}}, nil
		},
	}
	svc := NewService(repo)

	res, err := svc.Search(context.Background(), SearchQuery{Query: "water", Common: true})
	if err != nil {
		t.Fatal(err)
	}
	if !gotSearch.Common {
		t.Errorf("search query Common = false, want true")
	}
	if !gotCount.Common {
		t.Errorf("count query Common = false, want true")
	}
	if res.Total != 1 || res.TypeCounts["noun"] != 1 {
		t.Errorf("result = %+v", res)
	}

	// Without common the flag stays false.
	res, err = svc.Search(context.Background(), SearchQuery{Query: "water"})
	if err != nil {
		t.Fatal(err)
	}
	if gotSearch.Common || gotCount.Common {
		t.Errorf("unfiltered search set Common: search %v count %v", gotSearch.Common, gotCount.Common)
	}
}

func TestServiceSearchWildcard(t *testing.T) {
	t.Run("routes wildcard query with translated pattern and filters", func(t *testing.T) {
		var got SearchQuery
		svc := NewService(&mockRepo{
			wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
				got = q
				return []Entry{{ID: "seoi2"}}, TypeCounts{Total: 1, ByType: map[string]int{"noun": 1}}, nil
			},
		})
		res, err := svc.Search(context.Background(), SearchQuery{
			Query: "Wa?er  c*", Register: " spoken ", WordType: " noun ", Common: true, Limit: 10,
		})
		if err != nil {
			t.Fatal(err)
		}
		want := SearchQuery{Query: "wa?er c*", WildcardPattern: "wa_er_c%", Register: "spoken", WordType: "noun", Common: true, Limit: 10}
		if got != want {
			t.Fatalf("repo query = %+v, want %+v", got, want)
		}
		if res.Total != 1 || res.TypeCounts["noun"] != 1 {
			t.Fatalf("result = %+v", res)
		}
	})

	t.Run("collapses a star run before the repository sees it", func(t *testing.T) {
		var got SearchQuery
		svc := NewService(&mockRepo{
			wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
				got = q
				return nil, TypeCounts{}, nil
			},
		})
		typed := strings.Repeat("*", 63) + "a" // exactly 64 characters as typed
		res, err := svc.Search(context.Background(), SearchQuery{Query: typed})
		if err != nil {
			t.Fatal(err)
		}
		if got.Query != "*a" || got.WildcardPattern != "%a" || res.Query != typed {
			t.Fatalf("repo got %q / %q, response query %q", got.Query, got.WildcardPattern, res.Query)
		}
	})

	t.Run("wraps repository errors", func(t *testing.T) {
		boom := errors.New("boom")
		svc := NewService(&mockRepo{
			wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
				return nil, TypeCounts{}, boom
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: "wa*"}); !errors.Is(err, boom) {
			t.Fatalf("want wrapped boom, got %v", err)
		}
	})

	t.Run("rejects patterns with no literal character or over length", func(t *testing.T) {
		svc := NewService(&mockRepo{
			wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
				t.Fatal("repo should not be called for invalid patterns")
				return nil, TypeCounts{}, nil
			},
		})
		for _, q := range []string{"*", "?*", "**", "???", strings.Repeat("a", 65) + "*", strings.Repeat("*", 64) + "a"} {
			_, err := svc.Search(context.Background(), SearchQuery{Query: q})
			if !errors.Is(err, ErrInvalidPattern) {
				t.Errorf("%q: want ErrInvalidPattern, got %v", q, err)
			}
		}
	})

	t.Run("Han and plain queries stay on the normal path", func(t *testing.T) {
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				return []Entry{{ID: "seoi2"}}, nil
			},
			defaultTotal: 1,
			wildcardFn: func(ctx context.Context, q SearchQuery) ([]Entry, TypeCounts, error) {
				t.Errorf("%q: expected non-wildcard path", q.Query)
				return nil, TypeCounts{}, nil
			},
		})
		for _, q := range []string{"water", "水*", "*水", "thank you"} {
			if _, err := svc.Search(context.Background(), SearchQuery{Query: q}); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestServiceSearchQuestionsStayOrdinary(t *testing.T) {
	long := "how do you politely ask somebody where the nearest railway station is?"
	for _, q := range []string{"what?", "how are you?", "what? why?", long} {
		var got string
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, sq SearchQuery) ([]Entry, error) {
				got = sq.Query
				return []Entry{{ID: "a"}}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: q}); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		if got != q {
			t.Errorf("%q: ordinary search got %q", q, got)
		}
	}
}

func TestServiceGetByID(t *testing.T) {
	t.Run("rejects blank id", func(t *testing.T) {
		svc := NewService(&mockRepo{})
		_, err := svc.GetByID(context.Background(), "  ")
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("trims id and delegates to repo", func(t *testing.T) {
		svc := NewService(&mockRepo{
			getByIDFn: func(ctx context.Context, id string) (*Entry, error) {
				if id != "seoi2" {
					t.Fatalf("expected trimmed id 'seoi2', got %q", id)
				}
				return &Entry{ID: id, Jyutping: "seoi2"}, nil
			},
		})
		entry, err := svc.GetByID(context.Background(), " seoi2 ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if entry.ID != "seoi2" {
			t.Fatalf("unexpected entry: %+v", entry)
		}
	})
}

func TestServiceListWords(t *testing.T) {
	t.Run("clamps limit and negative offset, normalizes register", func(t *testing.T) {
		var captured ListQuery
		svc := NewService(&mockRepo{
			listFn: func(ctx context.Context, q ListQuery) ([]Entry, int, error) {
				captured = q
				return []Entry{{ID: "m4-goi1", Jyutping: "m4 goi1"}}, 10, nil
			},
		})
		res, err := svc.ListWords(context.Background(), ListQuery{
			Register: " SPOKEN ",
			Limit:    999,
			Offset:   -5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if captured.Limit != maxSearchLimit || captured.Offset != 0 || captured.Register != "spoken" {
			t.Fatalf("unexpected normalized query: %+v", captured)
		}
		if res.Total != 10 || res.Limit != maxSearchLimit || res.Offset != 0 || len(res.Entries) != 1 {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("defaults limit when <= 0 and converts nil slice to empty slice", func(t *testing.T) {
		var captured ListQuery
		svc := NewService(&mockRepo{
			listFn: func(ctx context.Context, q ListQuery) ([]Entry, int, error) {
				captured = q
				return nil, 0, nil
			},
		})
		res, err := svc.ListWords(context.Background(), ListQuery{Limit: 0, Offset: 2})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if captured.Limit != defaultSearchLimit || captured.Offset != 2 {
			t.Fatalf("unexpected query: %+v", captured)
		}
		if res.Entries == nil || len(res.Entries) != 0 {
			t.Fatalf("expected non-nil empty slice, got %+v", res.Entries)
		}
	})

	t.Run("rejects invalid register", func(t *testing.T) {
		svc := NewService(&mockRepo{})
		_, err := svc.ListWords(context.Background(), ListQuery{Register: "invalid"})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("propagates repo error", func(t *testing.T) {
		repoErr := errors.New("db down")
		svc := NewService(&mockRepo{
			listFn: func(ctx context.Context, q ListQuery) ([]Entry, int, error) {
				return nil, 0, repoErr
			},
		})
		_, err := svc.ListWords(context.Background(), ListQuery{Limit: 10})
		if !errors.Is(err, repoErr) {
			t.Fatalf("expected %v, got %v", repoErr, err)
		}
	})
}

func TestServiceSearchWordTypes(t *testing.T) {
	var gotSearch, gotCount SearchQuery
	repo := &mockRepo{
		searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
			gotSearch = q
			return []Entry{{ID: "daan6-hai6"}}, nil
		},
		countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
			gotCount = q
			return TypeCounts{Total: 40, ByType: map[string]int{"conjunction": 3, "noun": 5}, Untyped: 30}, nil
		},
	}
	svc := NewService(repo)

	res, err := svc.Search(context.Background(), SearchQuery{Query: "but", WordType: " Conjunction "})
	if err != nil {
		t.Fatal(err)
	}
	if gotSearch.WordType != "conjunction" || gotCount.WordType != "" {
		t.Errorf("search type %q, count type %q", gotSearch.WordType, gotCount.WordType)
	}
	if res.Total != 3 || res.TypeCounts["noun"] != 5 || res.Untyped != 30 {
		t.Errorf("result = %+v", res)
	}

	res, _ = svc.Search(context.Background(), SearchQuery{Query: "but"})
	if res.Total != 40 {
		t.Errorf("unfiltered total = %d, want 40", res.Total)
	}

	if _, err := svc.Search(context.Background(), SearchQuery{Query: "but", WordType: "gerund"}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("want ErrInvalidInput, got %v", err)
	}
	if _, err := svc.ListWords(context.Background(), ListQuery{WordType: "gerund"}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("list: want ErrInvalidInput, got %v", err)
	}

	repo.countFn = func(ctx context.Context, q SearchQuery) (TypeCounts, error) { return TypeCounts{}, errors.New("boom") }
	if _, err := svc.Search(context.Background(), SearchQuery{Query: "but"}); err == nil {
		t.Error("want count error")
	}
}

func TestServiceSearchLengthLimits(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		wantErr error
	}{
		{"200 characters", strings.Repeat("a", 200), nil},
		{"201 characters", strings.Repeat("a", 201), ErrInvalidInput},
		{"200 Han characters", strings.Repeat("水", 200), nil},
		{"201 Han characters", strings.Repeat("水", 201), ErrInvalidInput},
		{"padding is trimmed first", "   " + strings.Repeat("a", 200) + "   ", nil},
		{"25 words", strings.Repeat("go ", 25), nil},
		{"26 words", strings.Repeat("go ", 26), ErrInvalidInput},
		{"26 hyphen-joined words", strings.Repeat("go-", 26), ErrInvalidInput},
		{"wildcard keeps its own limit", strings.Repeat("a", 64) + "*", ErrInvalidPattern},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			svc := NewService(&mockRepo{
				searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
					calls++
					return nil, nil
				},
			})
			_, err := svc.Search(context.Background(), SearchQuery{Query: c.query})
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr != nil && calls != 0 {
				t.Errorf("repo called %d times for a rejected query", calls)
			}
		})
	}
}

func TestServiceSearchSkipsLongJyutpingRetry(t *testing.T) {
	for _, c := range []struct {
		syllables int
		wantRetry bool
	}{{25, true}, {26, false}} {
		raw := strings.Repeat("nei", c.syllables)
		var searched []SearchQuery
		var counted SearchQuery
		want, calls := raw, 1
		if c.wantRetry {
			want, calls = strings.TrimSpace(strings.Repeat("nei ", c.syllables)), 2
		}
		svc := NewService(&mockRepo{
			searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
				searched = append(searched, q)
				if len(searched) == calls { // an empty result is not counted
					return []Entry{{ID: "nei5"}}, nil
				}
				return nil, nil
			},
			countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
				counted = q
				return TypeCounts{}, nil
			},
		})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: raw}); err != nil {
			t.Fatalf("%d syllables: %v", c.syllables, err)
		}
		if len(searched) != calls {
			t.Fatalf("%d syllables: %d searches, want %d", c.syllables, len(searched), calls)
		}
		if last := searched[len(searched)-1]; last.Query != want || last.JyutpingPrefix != c.wantRetry {
			t.Errorf("%d syllables: searched %+v", c.syllables, last)
		}
		if counted.Query != want || counted.JyutpingPrefix != c.wantRetry {
			t.Errorf("%d syllables: counted %+v", c.syllables, counted)
		}
	}
}

func TestServiceSearchTotalCoversEntries(t *testing.T) {
	cases := []struct {
		name     string
		wordType string
		count    int
		want     int
	}{
		{"count below entries", "", 0, 2},
		{"count equal to entries", "", 2, 2},
		{"count above entries", "", 7, 7},
		{"type filter uses the type count", "noun", 7, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := NewService(&mockRepo{
				searchFn: func(ctx context.Context, q SearchQuery) ([]Entry, error) {
					return []Entry{{ID: "a"}, {ID: "b"}}, nil
				},
				countFn: func(ctx context.Context, q SearchQuery) (TypeCounts, error) {
					return TypeCounts{Total: c.count, ByType: map[string]int{"noun": 1}}, nil
				},
			})
			res, err := svc.Search(context.Background(), SearchQuery{Query: "water", WordType: c.wordType})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Total != c.want {
				t.Errorf("total = %d, want %d", res.Total, c.want)
			}
		})
	}
}

func TestServiceSearchTypeCountsLikeList(t *testing.T) {
	for _, c := range []struct {
		name, query, wordType string
		firstEmpty            bool
		wantQuery             string
		wantPrefix            bool
	}{
		{"first search with a type", "so so", "noun", false, "so so", false},
		{"first search without a type", "so so", "", false, "so so", true},
		{"retry with a type", "nei hou", "noun", true, "nei hou", true},
		{"compact retry with a type", "mgoi", "noun", true, "m goi", true},
		{"toned with a type", "nei5 hou2", "noun", false, "nei5 hou2", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var counted SearchQuery
			searches := 0
			svc := NewService(&mockRepo{
				searchFn: func(context.Context, SearchQuery) ([]Entry, error) {
					if searches++; searches == 1 && c.firstEmpty {
						return nil, nil
					}
					return []Entry{{ID: "x"}}, nil
				},
				countFn: func(_ context.Context, q SearchQuery) (TypeCounts, error) {
					counted = q
					return TypeCounts{Total: 1}, nil
				},
			})
			q := SearchQuery{Query: c.query, WordType: c.wordType, Register: "spoken", Common: true}
			if _, err := svc.Search(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			want := SearchQuery{Query: c.wantQuery, Register: "spoken", Common: true, JyutpingPrefix: c.wantPrefix}
			if counted != want {
				t.Errorf("counted %+v, want %+v", counted, want)
			}
		})
	}
}
