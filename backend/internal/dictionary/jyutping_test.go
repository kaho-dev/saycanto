package dictionary

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestSegmentJyutping(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"mgoi", []string{"m", "goi"}},
		{"m4goi1", []string{"m4", "goi1"}},
		{"neihou", []string{"nei", "hou"}},
		{"nei5hou2", []string{"nei5", "hou2"}},
		{"ngo5hou2", []string{"ngo5", "hou2"}},
		{"sik6maan5faan6", []string{"sik6", "maan5", "faan6"}},
		{"goi", []string{"goi"}},
		{"seoi2", []string{"seoi2"}},
		{"saam", []string{"saam"}},
		{"ding", []string{"ding"}},
		{"water", nil},
		{"thank", nil},
		// These split mechanically, but classifyJyutping rejects them as ambiguous.
		{"bean", []string{"be", "an"}},
		{"doze", []string{"do", "ze"}},
		{"", nil},
		{"MGOI", nil},
		{"m水goi", nil},
	}
	for _, c := range cases {
		got := segmentJyutping(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("segmentJyutping(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestClassifyJyutping(t *testing.T) {
	cases := []struct {
		in         string
		wantNorm   string
		wantPrefix bool
		wantOK     bool
	}{
		{"mgoi", "m goi", true, true},
		{"m4goi1", "m4 goi1", false, true},
		{"neihou", "nei hou", true, true},
		{"nei5hou2", "nei5 hou2", false, true},
		{"ngo5hou2", "ngo5 hou2", false, true},
		{"m goi", "m goi", true, true},
		{"nei hou", "nei hou", true, true},
		{"m4 goi1", "m4 goi1", false, true},
		// A compact part of a spaced phrase is split too.
		{"mgoi saai", "m goi saai", true, true},
		{"mgoi saai3", "m goi saai3", true, true},
		{"m4goi1 saai3", "m4 goi1 saai3", false, true},
		{"doze saai", "doze saai", false, false},
		{"nei water", "nei water", false, false},
		// English and single-syllable or non-segmentable input stays unchanged.
		{"water", "water", false, false},
		{"thank you", "thank you", false, false},
		{"goi", "goi", false, false},
		{"seoi2", "seoi2", false, false},
		{"ding", "ding", false, false},
		{"水", "水", false, false},
		{"", "", false, false},
		// Compact English words that happen to split into weak open syllables
		// are too ambiguous to retry as Jyutping.
		{"bean", "bean", false, false},
		{"doze", "doze", false, false},
	}
	for _, c := range cases {
		norm, prefix, ok := classifyJyutping(c.in)
		if norm != c.wantNorm || prefix != c.wantPrefix || ok != c.wantOK {
			t.Errorf("classifyJyutping(%q) = (%q, %v, %v), want (%q, %v, %v)",
				c.in, norm, prefix, ok, c.wantNorm, c.wantPrefix, c.wantOK)
		}
	}
}

// exhaustiveSegmentJyutping is the reference behaviour: it tries every split,
// longest syllable first, and keeps the first one with the fewest syllables.
func exhaustiveSegmentJyutping(s string) []string {
	var best, cur []string
	var backtrack func(pos int)
	backtrack = func(pos int) {
		if pos == len(s) {
			if best == nil || len(cur) < len(best) {
				best = append([]string(nil), cur...)
			}
			return
		}
		for end := len(s); end > pos; end-- {
			if jyutpingSyllableRe.MatchString(s[pos:end]) {
				cur = append(cur, s[pos:end])
				backtrack(end)
				cur = cur[:len(cur)-1]
			}
		}
	}
	backtrack(0)
	return best
}

func TestSegmentJyutpingMatchesExhaustive(t *testing.T) {
	check := func(in string) {
		if got, want := segmentJyutping(in), exhaustiveSegmentJyutping(in); !reflect.DeepEqual(got, want) {
			t.Fatalf("segmentJyutping(%q) = %v, want %v", in, got, want)
		}
	}

	const alphabet = "aeoungm1"
	var all func(prefix string)
	all = func(prefix string) {
		check(prefix)
		if len(prefix) < 5 {
			for _, r := range alphabet {
				all(prefix + string(r))
			}
		}
	}
	all("")

	rng := rand.New(rand.NewSource(1))
	pick := func(list []string) string { return list[rng.Intn(len(list))] }
	for i := 0; i < 1000; i++ {
		var b strings.Builder
		for n := 2 + rng.Intn(3); n > 0; n-- {
			if rng.Intn(4) > 0 {
				b.WriteString(pick(jyutpingInitials))
			}
			b.WriteString(pick(jyutpingFinals))
			if rng.Intn(2) == 0 {
				b.WriteString(pick([]string{"1", "2", "3", "4", "5", "6"}))
			}
		}
		check(b.String())
	}
}

func TestSegmentJyutpingLongInput(t *testing.T) {
	in := strings.Repeat("m", 200)
	if got := strings.Join(segmentJyutping(in), ""); got != in {
		t.Errorf("split does not rejoin to the input: got %d bytes, want %d", len(got), len(in))
	}
}
