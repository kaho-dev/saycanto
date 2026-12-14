package dictionary

import (
	"regexp"
	"strings"
)

// Jyutping (LSHK romanisation) syllable tables, used only to split compact,
// unspaced Latin search queries such as "mgoi" or "m4goi1" back into spaced
// syllables so they match the stored "m4 goi1". Only the user's query is
// normalised; stored data and Chinese characters are never touched.

var (
	jyutpingInitials = []string{
		"ng", "gw", "kw",
		"b", "p", "m", "f", "d", "t", "n", "l",
		"g", "k", "w", "h", "z", "c", "s", "j",
	}
	// Longest first so the regexp prefers the longest final at each position.
	jyutpingFinals = []string{
		"aang", "oeng",
		"aai", "aau", "aam", "aan", "aap", "aat", "aak",
		"ang", "eng", "ing", "ong", "ung",
		"oek", "eoi", "eon", "eot", "yun", "yut",
		"aa", "ai", "au", "am", "an", "ap", "at", "ak",
		"ei", "eu", "em", "ep", "ek",
		"iu", "im", "in", "ip", "it", "ik",
		"oi", "ou", "on", "ot", "ok", "oe",
		"ui", "un", "ut", "uk", "yu", "ng",
		"e", "i", "o", "u", "m",
	}
	jyutpingSyllableRe = regexp.MustCompile(
		`^(?:` + strings.Join(jyutpingInitials, "|") + `)?(?:` + strings.Join(jyutpingFinals, "|") + `)[1-6]?$`,
	)
)

// normalizeJyutping turns a compact, unspaced Jyutping query into its spaced
// form ("m4goi1" -> "m4 goi1", "neihou" -> "nei hou") when the whole string
// splits into two or more valid Jyutping syllables. Anything else — English,
// already-spaced input, a single syllable, or text that cannot be segmented —
// is returned unchanged, so English searches keep working exactly as before.
func normalizeJyutping(raw string) string {
	if raw == "" || strings.ContainsAny(raw, " \t\n") || !isASCII(raw) {
		return raw
	}
	syllables := segmentJyutping(strings.ToLower(raw))
	if len(syllables) < 2 {
		return raw
	}
	return strings.Join(syllables, " ")
}

// segmentJyutping splits s into the fewest valid Jyutping syllables that cover
// the whole string, or returns nil when no full split exists. Fewest syllables
// (the longest syllables) wins because that matches how the word is spoken and
// avoids breaking words like "ding" into "di ng".
func segmentJyutping(s string) []string {
	var best []string
	var cur []string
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
