package dictionary

import (
	"errors"
	"math/bits"
	"regexp"
	"strings"
	"unicode"
)

// maxWildcardPatternLen is the longest wildcard query accepted. Every wildcard
// query reads the whole database; the bound limits the matching work per entry.
const maxWildcardPatternLen = 64

// ErrInvalidPattern is returned for wildcard queries with no literal character
// or over the length bound.
var ErrInvalidPattern = errors.New("search pattern must contain at least one literal character and at most 64 characters")

// A ? is an operator only when a letter or digit follows it, or the query is nothing
// but ? and spaces; otherwise it is the punctuation of an ordinary question.
var wildcardRe = regexp.MustCompile(`\*|\?[a-zA-Z0-9]|^[? ]*\?[? ]*$`)

// starRunRe matches consecutive *, which mean the same as one.
var starRunRe = regexp.MustCompile(`\*{2,}`)

// isWildcardQuery reports whether s is a Latin/Jyutping query that requests
// explicit wildcard matching. Han-character and ordinary queries (including
// "what?") are left to the existing FTS path.
func isWildcardQuery(s string) bool {
	return isASCII(s) && wildcardRe.MatchString(s)
}

// translateWildcard turns an explicit wildcard query into a SQLite LIKE pattern:
// * becomes % (zero or more characters) and ? becomes _ (exactly one). Literal
// backslash, % and _ in the query are escaped with the backslash escape character
// so they never act as SQL wildcards. A space becomes _ so that the prefilter also
// lets a stored non-breaking space through; matchWildcard decides. ok is false
// when the pattern holds no literal character at all or is longer than
// maxWildcardPatternLen.
func translateWildcard(s string) (string, bool) {
	if len(s) > maxWildcardPatternLen {
		return "", false
	}
	var b strings.Builder
	literals := 0
	for _, r := range s {
		switch r {
		case '*':
			b.WriteByte('%')
		case '?':
			b.WriteByte('_')
		case '\\', '%', '_':
			b.WriteByte('\\')
			b.WriteRune(r)
			literals++
		case ' ':
			b.WriteByte('_')
		default:
			b.WriteRune(r)
			literals++
		}
	}
	if literals == 0 {
		return "", false
	}
	return b.String(), true
}

// isWordRune reports whether text[i] is part of a word: a letter, a digit, * (stored
// readings include "maa1*3") or an apostrophe between two letters or digits.
func isWordRune(text []rune, i int) bool {
	alnum := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	if text[i] == '\'' {
		return i > 0 && i+1 < len(text) && alnum(text[i-1]) && alnum(text[i+1])
	}
	return text[i] == '*' || alnum(text[i])
}

// matchWildcard reports whether the glob pattern matches text: ? is one word character
// and * zero or more, so neither crosses a space or punctuation. With whole set the
// pattern must cover all of text; otherwise it must start and end at word boundaries,
// except at an edge where the pattern itself has a literal non-word character.
// A space in the pattern also matches a non-breaking space (U+00A0) in text.
// Both arguments must already be lowercased, and pattern at most 64 runes.
// It tracks every live pattern position at once, so it never backtracks.
func matchWildcard(pattern, text []rune, whole bool) bool {
	if len(pattern) == 0 {
		return false
	}
	looseEdge := func(i int) bool {
		return pattern[i] != '*' && pattern[i] != '?' && !isWordRune(pattern, i)
	}
	looseStart, looseEnd := looseEdge(0), looseEdge(len(pattern)-1)
	var active uint64 // bit p set: pattern[p] is the next to match
	done := false     // the whole pattern has matched up to here
	// reach marks position p as live, and those after it that a * lets us skip to.
	reach := func(p int) {
		for ; p < len(pattern); p++ {
			if active&(1<<p) != 0 {
				return // already live, and so is everything it leads to
			}
			active |= 1 << p
			if pattern[p] != '*' {
				return
			}
		}
		done = true
	}
	for i := 0; ; i++ {
		if i == 0 || (!whole && (looseStart || !isWordRune(text, i-1))) {
			reach(0)
		}
		if i == len(text) {
			return done
		}
		word := isWordRune(text, i)
		if done && !whole && (looseEnd || !word) {
			return true
		}
		live := active
		active, done = 0, false
		for ; live != 0; live &= live - 1 {
			p := bits.TrailingZeros64(live)
			switch c := pattern[p]; {
			case c == '*':
				if word {
					reach(p)
				}
			case c == '?' && word, c != '?' && c == text[i], c == ' ' && text[i] == '\u00a0':
				reach(p + 1)
			}
		}
	}
}
