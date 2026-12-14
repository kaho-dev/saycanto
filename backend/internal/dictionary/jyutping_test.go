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
		{"bean", []string{"be", "an"}},
	}
	for _, c := range cases {
		got := segmentJyutping(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("segmentJyutping(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestNormalizeJyutping(t *testing.T) {
	cases := []struct{ in, want string }{
		{"mgoi", "m goi"},
		{"m4goi1", "m4 goi1"},
		{"neihou", "nei hou"},
		{"nei5hou2", "nei5 hou2"},
		// English and already-spaced or single-syllable input stay unchanged.
		{"water", "water"},
		{"thank you", "thank you"},
		{"m4 goi1", "m4 goi1"},
		{"m goi", "m goi"},
		{"nei hou", "nei hou"},
		{"goi", "goi"},
		{"seoi2", "seoi2"},
		{"ding", "ding"},
		{"水", "水"},
		{"", ""},
	}
	for _, c := range cases {
		if got := normalizeJyutping(c.in); got != c.want {
			t.Errorf("normalizeJyutping(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
