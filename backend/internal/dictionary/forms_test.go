package dictionary

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func typed(e Entry, types ...string) Entry {
	e.WordTypes = types
	return e
}

func spoken(e Entry) Entry {
	e.Register = "spoken"
	return e
}

// wordFormsService is seeded with copies of existing dictionary entries.
func wordFormsService(t *testing.T) Service {
	return NewService(seededRepo(t,
		fixture("ping4-gwo2", "ping4 gwo2", "蘋果", 5.0, SourceCEDICT, "Apple (American tech company)", "apple"),
		typed(fixture("faa3-zong1-sat1", "faa3 zong1 sat1", "化妝室", 2.08, SourceCEDICT, "dressing room", "powder room", "(Tw) toilets"), "noun"),
		typed(fixture("ci3-so2-2", "ci3 so2", "廁所", 4.7, SourceCEDICT, "toilet; lavatory"), "noun"),
		spoken(typed(fixture("ci3-5", "ci3", "廁", 3.22, SourceCCCanto, "rest-room", "toilet", "lavatory", "to mingle with"), "verb")),
		fixture("jing1-ji4", "jing1 ji4", "嬰兒", 4.59, SourceCEDICT, "infant", "baby"),
		fixture("lou5-paang4", "lou5 paang4", "老棚", 0, SourceCCCanto, "associates; friends [colloquial]"),
		fixture("saam1-pang4-sei3-jau5", "saam1 pang4 sei3 jau5", "三朋四友", 0, SourceCEDICT, "friends; cronies"),
		fixture("pang4-jau5", "pang4 jau5", "朋友", 5.62, SourceCEDICT, "friend"),
		fixture("haang4-2", "haang4", "行", 5.76, SourceCCCanto, "to walk", "to go", "to travel"),
		fixture("san1-man4", "san1 man4", "新聞", 5.58, SourceCEDICT, "news"),
		fixture("seon3-sik1", "seon3 sik1", "信息", 5.48, SourceCEDICT, "information; news; message"),
		fixture("siu1-sik1", "siu1 sik1", "消息", 5.25, SourceCEDICT, "(piece of) news; information", "message"),
		fixture("san1-7", "san1", "新", 6.09, SourceCCCanto, "new", "newly"),
		fixture("seoi2", "seoi2", "水", 5.3, SourceCustom, "water"),
		fixture("coeng3-4", "coeng3", "唱", 5.09, SourceCCCanto, "to sing", "singing part of a performance"),
		fixture("gwok3-wong4", "gwok3 wong4", "國王", 4.89, SourceCEDICT, "king"),
		fixture("do1-ze6", "do1 ze6", "多謝", 5.09, SourceCustom, "thank you", "thanks"),
		fixture("baau1", "baau1", "包", 5.11, SourceCCCanto, "(food) bun", "to cover"),
		fixture("siu2-min6-baau1", "siu2 min6 baau1", "小麵包", 1.7, SourceCEDICT, "bread roll", "bun"),
		fixture("bun6-sing1", "bun6 sing1", "伴星", 2.31, SourceCEDICT, "(astronomy) companion star"),
	))
}

func search(t *testing.T, svc Service, q SearchQuery) SearchResult {
	t.Helper()
	res, err := svc.Search(context.Background(), q)
	if err != nil {
		t.Fatalf("search %+v: %v", q, err)
	}
	return res
}

func TestServiceSearchBaseForm(t *testing.T) {
	svc := wordFormsService(t)
	for _, c := range []struct {
		query, base, word string
		within            int
	}{
		{"apples", "apple", "蘋果", 1}, {"Apples!", "apple", "蘋果", 1}, {"toilets", "toilet", "廁所", 3},
		{"babies", "baby", "嬰兒", 5}, {"friends", "friend", "朋友", 5}, {"walked", "walk", "行", 5},
		{query: "news"}, {query: "water"}, {query: "sing"}, {query: "thank you"},
	} {
		res := search(t, svc, SearchQuery{Query: c.query})
		if res.BaseForm != c.base {
			t.Errorf("%q: base %q, want %q", c.query, res.BaseForm, c.base)
		}
		if at := slices.IndexFunc(res.Entries, func(e Entry) bool { return e.Traditional == c.word }); c.word != "" && (at < 0 || at >= c.within) {
			t.Errorf("%q: %s at %d in %v", c.query, c.word, at, ids(res.Entries))
		}
	}
}

func TestServiceBaseFormTypeFilter(t *testing.T) {
	svc := wordFormsService(t)
	all := search(t, svc, SearchQuery{Query: "toilets"})
	for _, wordType := range []string{"noun", "verb"} {
		res := search(t, svc, SearchQuery{Query: "toilets", WordType: wordType})
		if res.Total != all.TypeCounts[wordType] || res.Total != len(res.Entries) || res.Total == 0 {
			t.Errorf("%s: total %d, chip %d, entries %v", wordType, res.Total, all.TypeCounts[wordType], ids(res.Entries))
		}
		for _, e := range res.Entries {
			if !slices.Contains(e.WordTypes, wordType) {
				t.Errorf("%s: got %s %v", wordType, e.ID, e.WordTypes)
			}
		}
	}
}

func TestServiceBaseFormStableAcrossFilters(t *testing.T) {
	svc := wordFormsService(t)
	for _, q := range []SearchQuery{{Limit: 1}, {WordType: "adverb"}, {Register: "formal"}, {Common: true}} {
		q.Query = "toilets"
		if res := search(t, svc, q); res.BaseForm != "toilet" {
			t.Errorf("%+v: base %q", q, res.BaseForm)
		}
	}
}

// Both queries split into tone-less Jyutping and have a base form with a meaning;
// only "singing" is also mentioned in one.
func TestServiceBaseFormKeepsJyutping(t *testing.T) {
	svc := wordFormsService(t)
	for query, want := range map[string]string{"kinging": "", "singing": "sing"} {
		if _, _, isJyutping := classifyJyutping(query); !isJyutping {
			t.Fatalf("%q is not read as Jyutping", query)
		}
		if res := search(t, svc, SearchQuery{Query: query}); res.BaseForm != want {
			t.Errorf("%q: base %q, want %q", query, res.BaseForm, want)
		}
	}
}

func TestServiceBaseFormAppliesFilters(t *testing.T) {
	svc := wordFormsService(t)
	for _, c := range []struct {
		q        SearchQuery
		id, kind string
	}{
		{SearchQuery{Register: "spoken"}, "ci3-5", "verb"},
		{SearchQuery{Common: true}, "ci3-so2-2", "noun"},
	} {
		c.q.Query = "toilets"
		res := search(t, svc, c.q)
		if !slices.Equal(ids(res.Entries), []string{c.id}) || res.Total != 1 ||
			!maps.Equal(res.TypeCounts, map[string]int{c.kind: 1}) {
			t.Errorf("%+v: entries %v, total %d, types %v", c.q, ids(res.Entries), res.Total, res.TypeCounts)
		}
	}
}

func TestServiceBaseFormSkipsVeryCommonBase(t *testing.T) {
	for mentions, want := range map[int]string{maxBaseMentions: "baby", maxBaseMentions + 1: "babie"} {
		svc := NewService(&mockRepo{
			searchFn: func(context.Context, SearchQuery) ([]Entry, error) { return nil, nil },
			meaningsFn: func(words []string) ([]MeaningCount, error) {
				// "babies" offers baby, then babie.
				return []MeaningCount{{}, {Exact: 1, Mentions: mentions}, {Exact: 1, Mentions: 1}, {}}[:len(words)], nil
			},
		})
		if res := search(t, svc, SearchQuery{Query: "babies"}); res.BaseForm != want {
			t.Errorf("%d mentions: base %q, want %q", mentions, res.BaseForm, want)
		}
	}
}

func TestServiceBaseFormErrors(t *testing.T) {
	boom := errors.New("boom")
	found := func([]string) ([]MeaningCount, error) { return []MeaningCount{{}, {Exact: 1}, {}}, nil }
	noSearch := func(context.Context, SearchQuery) ([]Entry, error) { return nil, nil }
	for name, repo := range map[string]*mockRepo{
		"meanings": {meaningsFn: func([]string) ([]MeaningCount, error) { return nil, boom }},
		"search": {meaningsFn: found,
			searchFn: func(context.Context, SearchQuery) ([]Entry, error) { return nil, boom }},
		"count": {meaningsFn: found, searchFn: noSearch,
			countFn: func(context.Context, SearchQuery) (TypeCounts, error) { return TypeCounts{}, boom }},
	} {
		if _, err := NewService(repo).Search(context.Background(), SearchQuery{Query: "walked"}); !errors.Is(err, boom) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestBaseForms(t *testing.T) {
	for key, want := range map[string]string{
		"apples": "apple appl", "babies": "baby babie babi", "boxes": "boxe box", "glass": "", "gas": "", "beds": "bed",
		"putting": "put putt putte", "digged": "dig digg digge", "falling": "fall fal falle", "hissed": "hiss his hisse",
		"hoping": "hope hop", "cared": "care car", "used": "use", "noted": "note not",
		"singing": "sing singe", "casted": "cast caste", "suited": "suit suite",
		"being": "", "doing": "", "lying": "", "seeing": "see", "sing": "", "bring": "", "walked": "walk walke",
		"does": "", "james": "", "ganges": "", "hayes": "",
		"herring": "", "hives": "", "outing": "", "earring": "", "cried": "", "shilling": "", "changling": "",
		"yining": "", "baoding": "", "theses": "", "moped": "", "pants": "", "greed": "",
		"friend's": "", "two apples": "", "蘋果s": "", "mp3s": "", "Apples": "",
	} {
		if got := strings.Join(baseForms(key), " "); got != want {
			t.Errorf("baseForms(%q) = %q, want %q", key, got, want)
		}
	}
	// The three-letter minimum for bases hides this limit from baseForms' results.
	if formWordRe.MatchString("gas") || !formWordRe.MatchString("beds") {
		t.Error("typed words need at least four letters")
	}
}

func TestSearchBaseFormOrder(t *testing.T) {
	word := func(id string, freq float64, english ...string) Entry {
		return Entry{ID: id, Frequency: freq, English: english}
	}
	repo := seededRepo(t,
		Entry{ID: "rest", Frequency: 7, Source: SourceCustom, English: []string{"zorbsy"}},
		// Curated, so it would lead the base matches if they had no tier of their own.
		Entry{ID: "words", Frequency: 6, Source: SourceCustom, English: []string{"a zorb ball"}},
		word("base-buried", 5, "ball", "zorb"),
		word("base-main", 4.8, "zorb"),
		word("typed", 1, "zorbs"),
		word("both", 0.5, "zorbs", "zorb"),
	)
	want := []string{"typed", "both", "base-main", "base-buried", "words", "rest"}
	for _, limit := range []int{10, 3} {
		got, err := repo.Search(context.Background(), SearchQuery{Query: "zorbs", BaseForm: "zorb", Limit: limit})
		if err != nil {
			t.Fatal(err)
		}
		if n := min(limit, len(want)); !slices.Equal(ids(got), want[:n]) {
			t.Errorf("limit %d: got %v, want %v", limit, ids(got), want[:n])
		}
	}
}

func TestCountTypesBaseForm(t *testing.T) {
	repo := seededRepo(t,
		typed(Entry{ID: "both", English: []string{"zorbs", "zorb"}}, "noun"),
		typed(Entry{ID: "base", English: []string{"zorb"}}, "verb"),
		Entry{ID: "prefix", English: []string{"zorby"}},
	)
	got, err := repo.CountTypes(context.Background(), SearchQuery{Query: "zorbs", BaseForm: "zorb"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.ByType["noun"] != 1 || got.ByType["verb"] != 1 || got.Untyped != 0 {
		t.Errorf("counts %+v", got)
	}
}

func TestCountMeanings(t *testing.T) {
	repo := seededRepo(t,
		Entry{ID: "a", English: []string{"zorb"}},
		Entry{ID: "b", English: []string{"a zorb ball"}},
		Entry{ID: "c", English: []string{"to quux"}},
		Entry{ID: "d", English: []string{"(zorb) other"}},
	)
	got, err := repo.CountMeanings(context.Background(), []string{"quux", "zorb", "none"})
	want := []MeaningCount{{Exact: 1, Mentions: 1}, {Exact: 1, Mentions: 2}, {}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	if got, err := repo.CountMeanings(context.Background(), nil); err != nil || len(got) != 0 {
		t.Errorf("no words: %+v, %v", got, err)
	}
}

func TestControllerSearchBaseForm(t *testing.T) {
	r := chi.NewRouter()
	NewController(wordFormsService(t)).RegisterRoutes(r)
	for query, want := range map[string]bool{"apples": true, "water": false} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/search?q="+query, nil))
		got := strings.Contains(rec.Body.String(), `"baseForm":"apple"`)
		if rec.Code != http.StatusOK || got != want || !want && strings.Contains(rec.Body.String(), "baseForm") {
			t.Errorf("%s: %d %s", query, rec.Code, rec.Body)
		}
	}
}
