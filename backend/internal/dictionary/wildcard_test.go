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
		{"?ater", true},
		{"n?i5", true},
		{"nei? hou*", true},
		{"???", true},
		{"what?", false},
		{"how are you?", false},
		{"what? why?", false},
		{"wate?", false},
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
		{"m4 goi*", "m4_goi%", true},             // a space also lets U+00A0 through
		{"100%*", "100\\%%", true},               // literal % is escaped, * becomes a real %
		{"say_c?nto", "say\\_c_nto", true},       // literal _ is escaped
		{`say\*`, `say\\%`, true},                // literal backslash is escaped
		{`he said "hi"*`, `he_said_"hi"%`, true}, // quotes are literal
		{"*", "", false},
		{"?*", "", false},
		{"**", "", false},
		{"???", "", false},
		{"? ?", "", false}, // spaces are not literal characters
		{"* *", "", false},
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

func TestMatchWildcard(t *testing.T) {
	cases := []struct {
		pattern, text string
		whole, want   bool
	}{
		{"w?t", "wet wipes", false, true},
		{"w?t", "wet wipes", true, false},
		{"w?t", "swat", false, false},
		{"w*s", "wet bus", false, false}, // does not cross a space
		{"w*r", "well-mannered", false, false},
		{"wet w*", "wet wipes", true, true},
		{"wa*", "a glass of water.", false, true},
		{"wa*er", "water", true, true},
		{"w??t", "wet", false, false},
		{"h?llo", "say 'hello' twice", false, true},
		{"don*", "don't", true, true},
		{"don?t", "don't", false, true},
		{"hello?", "'hello'", false, false},
		{"maa1?3", "maa1*3", true, true},
		{"maa1", "maa1*3", false, false},
		{"100%*", "100% done", false, true},
		{"100%*", "1000 done", false, false},
		{"*%", "100%sure", false, true},
		{"say_c?nto", "say_canto", true, true},
		{"say_c?nto", "say canto", false, false},
		{`"h*"`, `he said "hi"`, false, true},
		{"*a*a*a*a*a*a*a*a*b", strings.Repeat("a", 500), false, false},
		{"a burnt dog*", "a\u00a0burnt\u00a0dog\u00a0dreads", false, true},
		{"burnt?dog", "burnt\u00a0dog", false, false}, // ? is still a word character only
		// 64 characters, the most allowed: the last one decides.
		{strings.Repeat("?", 63) + "z", strings.Repeat("a", 63) + "z", true, true},
		{strings.Repeat("?", 63) + "z", strings.Repeat("a", 63) + "y", true, false},
	}
	for _, c := range cases {
		if got := matchWildcard([]rune(c.pattern), []rune(c.text), c.whole); got != c.want {
			t.Errorf("matchWildcard(%q, %q, %v) = %v, want %v", c.pattern, c.text, c.whole, got, c.want)
		}
	}
}
