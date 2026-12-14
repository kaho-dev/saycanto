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

// classifyJyutping reports whether raw is a Jyutping phrase (two or more valid
// Jyutping syllables), its spaced form, and whether it needs prefix matching
// because at least one syllable has no tone digit. Tone-less syllables cannot
// whole-word match the stored toned forms ("m" does not match "m4"), so they
// must be matched as prefixes. A fully toned phrase ("m4 goi1") matches
// whole-word and is returned with prefix=false to behave exactly as before.
// Anything that is not a complete Jyutping split — English, a single syllable,
// or non-ASCII text — is returned unchanged with ok=false.
func classifyJyutping(raw string) (normalized string, prefix bool, ok bool) {
	if raw == "" || !isASCII(raw) {
		return raw, false, false
	}
	lower := strings.ToLower(raw)
	var syllables []string
	if strings.ContainsAny(lower, " \t\n") {
		syllables = strings.Fields(lower)
		for _, s := range syllables {
			if !jyutpingSyllableRe.MatchString(s) {
				return raw, false, false
			}
		}
	} else {
		syllables = segmentJyutping(lower)
	}
	if len(syllables) < 2 {
		return raw, false, false
	}
	for _, s := range syllables {
		if !hasToneDigit(s) {
			return strings.Join(syllables, " "), true, true
		}
	}
	return strings.Join(syllables, " "), false, true
}

func hasToneDigit(s string) bool {
	return strings.IndexAny(s, "123456") >= 0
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
