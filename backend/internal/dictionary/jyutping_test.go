package dictionary

import (
	"reflect"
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
