package dictionary

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestServiceSearchPassesReading(t *testing.T) {
	for query, want := range map[string]string{
		"nei hou": "nei hou", "neihou": "nei hou", "NEI  Hou": "nei hou",
		"nei5 hou2": "", "nei hou2": "", "nei": "", "water": "", strings.Repeat("nei", 26): "",
	} {
		var got []string
		svc := NewService(&mockRepo{searchFn: func(_ context.Context, q SearchQuery) ([]Entry, error) {
			got = append(got, q.Reading)
			return nil, nil
		}})
		if _, err := svc.Search(context.Background(), SearchQuery{Query: query}); err != nil {
			t.Fatalf("%q: %v", query, err)
		}
		if len(got) == 0 || slices.ContainsFunc(got, func(r string) bool { return r != want }) {
			t.Errorf("%q: readings %q, want %q", query, got, want)
		}
	}
}

func TestServiceSearchSplitPartsCountAsTyped(t *testing.T) {
	var counted []SearchQuery
	svc := NewService(&mockRepo{
		searchFn: func(context.Context, SearchQuery) ([]Entry, error) { return []Entry{{ID: "m4-goi1-saai3"}}, nil },
		countFn: func(_ context.Context, q SearchQuery) (TypeCounts, error) {
			counted = append(counted, q)
			return TypeCounts{Total: 1}, nil
		},
	})
	if _, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi saai"}); err != nil {
		t.Fatal(err)
	}
	if len(counted) != 1 || counted[0].Query != "mgoi saai" || counted[0].JyutpingPrefix {
		t.Fatalf("counted %+v, want the typed words as typed", counted)
	}
}

func TestServiceSearchSplitPartsKeepFilteredEnglishEmpty(t *testing.T) {
	boom := errors.New("boom")
	filters := map[string]SearchQuery{
		"type":     {Query: "mgoi saai", WordType: "noun"},
		"common":   {Query: "mgoi saai", Common: true},
		"register": {Query: "mgoi saai", Register: "formal"},
	}
	for name, q := range filters {
		for _, c := range []struct {
			typedTotal, searches int
			err                  error
		}{{typedTotal: 3, searches: 1}, {typedTotal: 0, searches: 2}, {err: boom, searches: 1}} {
			searches := 0
			var counted []SearchQuery
			svc := NewService(&mockRepo{
				searchFn: func(context.Context, SearchQuery) ([]Entry, error) { searches++; return nil, nil },
				countFn: func(_ context.Context, got SearchQuery) (TypeCounts, error) {
					counted = append(counted, got)
					return TypeCounts{Total: c.typedTotal}, c.err
				},
			})
			_, err := svc.Search(context.Background(), q)
			if !errors.Is(err, c.err) || searches != c.searches {
				t.Errorf("%s %+v: %d searches, err %v", name, c, searches, err)
			}
			if len(counted) == 0 || counted[0] != (SearchQuery{Query: "mgoi saai", JyutpingPrefix: true}) {
				t.Errorf("%s: first count %+v, want the typed words unfiltered", name, counted)
			}
		}
	}
}

// Fixtures below copy existing dictionary entries.
func fixture(id, jyutping, word string, freq float64, source string, english ...string) Entry {
	return Entry{ID: id, Jyutping: jyutping, Traditional: word, Simplified: word, Frequency: freq, Source: source, English: english}
}

func seededRepo(t *testing.T, entries ...Entry) *SQLiteRepository {
	t.Helper()
	db := setupEmptyDB(t)
	if err := InsertEntries(context.Background(), db, entries); err != nil {
		t.Fatalf("insert: %v", err)
	}
	return NewSQLiteRepository(db)
}

func ids(entries []Entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.ID
	}
	return out
}

func TestSearchRanksTonelessReading(t *testing.T) {
	leon := fixture("lai4-ming4", "Lai4 ming4", "黎明", 4.01, SourceCCCanto, "Leon Lai (Cantonese pop singer)")
	// Marked curated here only so that it would lead if the stored capital were not matched.
	bright := fixture("ming4-lai6", "ming4 lai6", "明麗", 2.27, SourceCustom, "bright and beautiful", "(of a landscape) gorgeous")
	repo := seededRepo(t, leon, bright,
		fixture("ho2-ji5", "ho2 ji5", "可以", 6.43, SourceCCCanto, "(adjective) so so", "can; may; to be able to"),
		fixture("so1-so1", "so1 so1", "疏疏", 0, SourceCEDICT, "sparse", "blurred"),
		fixture("jan1-ci2", "jan1 ci2", "因此", 5.66, SourceCustom, "therefore", "so"),
		fixture("go1-kuk1", "go1 kuk1", "歌曲", 4.68, SourceCEDICT, "song"),
		fixture("zung6-jau5", "zung6 jau5", "仲有", 1.88, SourceCustom, "and also", "moreover"),
		fixture("zung6-jau5-2", "zung6 jau5", "重有", 4.84, SourceCCCanto, "still have"),
		fixture("zung2-jau5", "zung2 jau5", "總有", 3.97, SourceCEDICT, "inevitably there will be"),
		fixture("zung1-jau4", "zung1 jau4", "中游", 3.57, SourceCEDICT, "the middle stretches of a river", "midstream"),
		fixture("nei5-hou2", "nei5 hou2", "你好", 4.69, SourceCEDICT, "hello; hi"),
		fixture("nei5-hou2-maa1", "nei5 hou2 maa1", "你好嗎", 0, SourceCCCanto, "how are you?"),
		// Here the shorter meanings, which relevance alone favours, are the rarer words.
		fixture("hou2-hou2", "hou2 hou2", "好好", 4.92, SourceCEDICT, "in perfectly good condition; perfectly all right", "well; thoroughly; carefully; properly"),
		fixture("hou6-hou6-2", "hou6 hou6", "浩浩", 2.08, SourceCEDICT, "vast", "expansive (universe)", "torrential (floods)"),
		fixture("hou6-hou6", "hou6 hou6", "皓皓", 1.7, SourceCCCanto, "white and glistening"),
	)
	for query, want := range map[string][]string{
		"so so":    {"ho2-ji5", "so1-so1", "jan1-ci2", "go1-kuk1"},
		"zung jau": {"zung6-jau5", "zung6-jau5-2", "zung2-jau5", "zung1-jau4"},
		"nei hou":  {"nei5-hou2", "nei5-hou2-maa1"},
		"hou hou":  {"hou2-hou2", "hou6-hou6-2", "hou6-hou6", "nei5-hou2", "nei5-hou2-maa1"},
		"lai ming": {"lai4-ming4", "ming4-lai6"},
	} {
		got, err := repo.Search(context.Background(), SearchQuery{Query: query, Reading: query, Limit: 10, JyutpingPrefix: true})
		if err != nil {
			t.Fatalf("%q: %v", query, err)
		}
		if !slices.Equal(ids(got), want) {
			t.Errorf("%q: got %v, want %v", query, ids(got), want)
		}
	}
}

func TestServiceTonelessEndToEnd(t *testing.T) {
	svc := NewService(seededRepo(t,
		fixture("leon4-gaa1", "leon4 gaa1", "鄰家", 3.2, SourceCEDICT, "next-door neighbor; neighboring household"),
		fixture("nei5-hou2", "nei5 hou2", "你好", 4.69, SourceCEDICT, "hello; hi"),
		fixture("nei5-hou2-maa1", "nei5 hou2 maa1", "你好嗎", 0, SourceCCCanto, "how are you?"),
		fixture("hoi2-2", "hoi2", "海", 4.86, SourceCCCanto, "ocean", "sea M: 个gè [个]", "great number of people or things"),
		fixture("m4-hai6", "m4 hai6", "唔係", 6.93, SourceCustom, "otherwise", "or else", "is not", "no"),
		fixture("m4-goi1-saai3", "m4 goi1 saai3", "唔該晒", 1.24, SourceCCCanto, "thank you very much (for services received as opposed to gifts)"),
		fixture("ho2-ji5", "ho2 ji5", "可以", 6.43, SourceCCCanto, "(adjective) so so", "can; may; to be able to"),
		fixture("daa2-bin1-lou4-2", "daa2 bin1 lou4", "打邊爐", 4.49, SourceCEDICT, "(Cantonese) to eat hot pot", "hot pot"),
		fixture("heoi3-2", "heoi3", "去", 6.8, SourceCCCanto, "to go", "to go to (a place)"),
		fixture("seoi2", "seoi2", "水", 5.3, SourceCustom, "water"),
	))
	for query, want := range map[string]string{
		"nei hou": "你好", "neihou": "你好", "m hai": "唔係", "mhai": "唔係",
		"mgoi saai": "唔該晒", "mgoisaai": "唔該晒", "so so": "可以", "hot pot": "打邊爐",
		"to go": "去", "water": "水", "nei5 hou2": "你好",
	} {
		res, err := svc.Search(context.Background(), SearchQuery{Query: query})
		if err != nil {
			t.Fatalf("%q: %v", query, err)
		}
		if len(res.Entries) == 0 || res.Entries[0].Traditional != want {
			t.Errorf("%q: got %v, want %s first", query, ids(res.Entries), want)
		}
	}
}

// A filtered search is not retried when the typed words match only as prefixes.
func TestServiceSearchFilteredPrefixMatchSkipsRetry(t *testing.T) {
	hair := fixture("mou4", "mou4", "毛", 5.03, SourceCCCanto, "hair", "classifier for Chinese fractional monetary unit ( = 角[jiao3] )")
	hall := fixture("jat1-jin4-tong4", "jat1 jin4 tong4", "一言堂", 2.64, SourceCCCanto,
		"it is used to describe a person not listening to others, and who is undemocratic, a dictator")
	hair.WordTypes, hall.WordTypes = []string{"noun"}, []string{"noun"}
	res, err := NewService(seededRepo(t, hair, hall)).Search(context.Background(), SearchQuery{Query: "unit ji", WordType: "noun"})
	if err != nil || res.Total != 0 || len(res.Entries) != 0 {
		t.Fatalf("got %v, total %d, err %v; want nothing", ids(res.Entries), res.Total, err)
	}
}

func TestServiceSearchRetriedSplitPartsCountByPrefix(t *testing.T) {
	const thanks = "thank you very much (for services"
	svc := NewService(seededRepo(t,
		fixture("m4-goi1-saai3", "m4 goi1 saai3", "唔該晒", 1.24, SourceCCCanto, thanks+" received as opposed to gifts)"),
		fixture("m4-goi1-saai3-2", "m4 goi1 saai3", "唔該嗮", 0, SourceCCCanto, thanks, "favors rather than gifts) [colloquial]"),
		fixture("m4-goi1-saai3-nei5", "m4 goi1 saai3 nei5", "唔該嗮你", 0, SourceCCCanto, thanks, "favors rather than gifts) [colloquial]"),
		fixture("m4-goi1-saai3-nei5-2", "m4 goi1 saai3 nei5", "唔該晒你", 0, SourceCCCanto, thanks, "favors rather than gifts) [colloquial]"),
	))
	res, err := svc.Search(context.Background(), SearchQuery{Query: "mgoi saai", Limit: 1})
	if err != nil || res.Total != 4 || len(res.Entries) != 1 {
		t.Fatalf("got %v, total %d, err %v; want 1 of 4", ids(res.Entries), res.Total, err)
	}
}

func TestServiceSearchTypedTotalIgnoresPrefixMatches(t *testing.T) {
	entries := []Entry{
		fixture("ho2-ji5", "ho2 ji5", "可以", 6.43, SourceCCCanto, "so so"),
		fixture("maa4-maa2", "maa4 maa2", "麻麻", 4.1, SourceCustom, "just so so"),
		fixture("so1-faa2", "so1 faa2", "梳化", 4.5, SourceCEDICT, "sofa"),
		fixture("so1-so1", "so1 so1", "疏疏", 0, SourceCEDICT, "sparse"),
		fixture("faan1-gaan2", "faan1 gaan2", "番梘", 3.0, SourceCEDICT, "soap"),
	}
	for i := range entries {
		entries[i].WordTypes = []string{"noun"}
	}
	res, err := NewService(seededRepo(t, entries...)).Search(context.Background(), SearchQuery{Query: "so so", WordType: "noun"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 || res.Total != 2 || res.TypeCounts["noun"] != 2 {
		t.Errorf("got %v, total %d, types %v; want the 2 whole-word nouns", ids(res.Entries), res.Total, res.TypeCounts)
	}
}

// uncappedRepo lets a search list every match, so the list can be compared with the total.
type uncappedRepo struct{ Repository }

func (r uncappedRepo) Search(ctx context.Context, q SearchQuery) ([]Entry, error) {
	q.Limit = 10000
	return r.Repository.Search(ctx, q)
}

func TestServiceSearchTypedTotalMatchesList(t *testing.T) {
	syllables := strings.Fields("so do go no to me he we be hi lo mo fan pan man sung long song hong ping sing ding tong gong")
	var entries []Entry
	var phrases []string
	for i, a := range syllables {
		for j, b := range syllables {
			phrase, id := a+" "+b, fmt.Sprintf("%d-%d", i, j)
			phrases = append(phrases, phrase)
			// Every pair is a toned reading, found by the retry.
			read := fixture(id, a+"1 "+b+"1", "字"+id, 5, SourceCEDICT, "x")
			read.WordTypes = []string{"noun", "verb"}
			entries = append(entries, read)
			// Every second pair is also an English meaning, noun or verb, found by the first search.
			if (i+j)%2 == 0 {
				meant := fixture("w"+id, "zi6", "詞"+id, 5, SourceCEDICT, phrase)
				meant.WordTypes = []string{[]string{"noun", "verb"}[(i+j)/2%2]}
				entries = append(entries, meant)
			}
		}
	}
	if len(phrases) < 500 {
		t.Fatalf("only %d phrases", len(phrases))
	}
	svc := NewService(uncappedRepo{seededRepo(t, entries...)})
	first, retried := map[string]int{}, map[string]int{}
	for _, phrase := range phrases {
		if _, prefix, ok := classifyJyutping(phrase); !ok || !prefix {
			t.Fatalf("%q is not read as tone-less Jyutping", phrase)
		}
		for _, wordType := range []string{"noun", "verb"} {
			res := search(t, svc, SearchQuery{Query: phrase, WordType: wordType})
			if res.Total != len(res.Entries) || res.Total == 0 {
				t.Fatalf("%q %s: total %d, list %d", phrase, wordType, res.Total, len(res.Entries))
			}
			if strings.HasPrefix(res.Entries[0].ID, "w") {
				first[wordType]++
			} else {
				retried[wordType]++
			}
		}
	}
	for _, wordType := range []string{"noun", "verb"} {
		if first[wordType] == 0 || retried[wordType] == 0 {
			t.Errorf("%s: first search %d, retry %d; want both", wordType, first[wordType], retried[wordType])
		}
	}
}
