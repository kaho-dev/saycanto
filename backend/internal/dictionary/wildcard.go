package dictionary

import (
	"errors"
	"strings"
)

// maxWildcardPatternLen is the longest wildcard query accepted. Longer patterns
// would scan the whole database and can surprise learners, so they are rejected.
const maxWildcardPatternLen = 64

// ErrInvalidPattern is returned for wildcard queries with no literal character
// or over the length bound.
var ErrInvalidPattern = errors.New("search pattern must contain at least one literal character and at most 64 characters")

// isWildcardQuery reports whether s is a Latin/Jyutping query that requests
// explicit wildcard matching: it must be ASCII and contain at least one * or ?.
// Han-character and ordinary queries are left to the existing FTS path.
func isWildcardQuery(s string) bool {
	return isASCII(s) && strings.ContainsAny(s, "*?")
}

// translateWildcard turns an explicit wildcard query into a SQLite LIKE pattern:
// * becomes % (zero or more characters) and ? becomes _ (exactly one). Literal
// backslash, % and _ in the query are escaped with the backslash escape character
// so they never act as SQL wildcards. ok is false when the pattern holds no
// literal character at all or is longer than maxWildcardPatternLen.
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
