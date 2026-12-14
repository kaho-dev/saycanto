package dictionary

import (
	"strings"
	"testing"
)

func TestIsWildcardQuery(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"go*", true},
		{"wa?er", true},
		{"*", true},
		{"?", true},
		{"m4 goi*", true},
		{"water", false},
		{"", false},
		{"水*", false},   // Han characters keep the existing path
		{"*水*", false},  // Han characters keep the existing path
		{"100%", false}, // no wildcard operator
		{"thank you", false},
	}
	for _, c := range cases {
		if got := isWildcardQuery(c.in); got != c.want {
			t.Errorf("isWildcardQuery(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestTranslateWildcard(t *testing.T) {
	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"wa?er", "wa_er", true},
		{"go*", "go%", true},
		{"*go*", "%go%", true},
		{"w?t*r", "w_t%r", true},
		{"m4 goi*", "m4 goi%", true},
		{"100%*", "100\\%%", true},               // literal % is escaped, * becomes a real %
		{"say_c?nto", "say\\_c_nto", true},       // literal _ is escaped
		{`say\*`, `say\\%`, true},                // literal backslash is escaped
		{`he said "hi"*`, `he said "hi"%`, true}, // quotes are literal
		{"*", "", false},
		{"?*", "", false},
		{"**", "", false},
		{"???", "", false},
		{strings.Repeat("a", 64) + "*", "", false}, // over the length bound
		{strings.Repeat("a", 63) + "*", strings.Repeat("a", 63) + "%", true},
	}
	for _, c := range cases {
		got, ok := translateWildcard(c.in)
		if ok != c.wantOK || got != c.want {
			t.Errorf("translateWildcard(%q) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.wantOK)
		}
	}
}
