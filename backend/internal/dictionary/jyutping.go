package dictionary

import (
	"regexp"
	"slices"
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
// In a spaced phrase each part is one syllable or a compact run of several
// ("mgoi saai").
// Anything that is not a complete Jyutping split — English, a single syllable,
// or non-ASCII text — is returned unchanged with ok=false.
func classifyJyutping(raw string) (normalized string, prefix bool, ok bool) {
	if raw == "" || !isASCII(raw) {
		return raw, false, false
	}
	lower := strings.ToLower(raw)

	var syllables []string
	if strings.ContainsAny(lower, " \t\n") {
		// A part that is one valid syllable is trusted, since the user typed its
		// boundaries. Any other part must split like compact input.
		for _, part := range strings.Fields(lower) {
			if jyutpingSyllableRe.MatchString(part) {
				syllables = append(syllables, part)
				continue
			}
			split := splitCompact(part)
			if split == nil {
				return raw, false, false
			}
			syllables = append(syllables, split...)
		}
	} else {
		syllables = splitCompact(lower)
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

// splitCompact splits an unspaced run into syllables, or returns nil. Tone digits
// make such a run unambiguous; without them the split is only trusted when every
// syllable ends in a strong final, otherwise short open syllables would let
// ordinary English words such as "doze" or "bean" pass as Jyutping.
func splitCompact(s string) []string {
	syllables := segmentJyutping(s)
	if !hasToneDigit(s) && slices.ContainsFunc(syllables, weakJyutpingFinal) {
		return nil
	}
	return syllables
}

func hasToneDigit(s string) bool {
	return strings.IndexAny(s, "123456") >= 0
}

// syllableFinal returns the final of a single valid Jyutping syllable: the part
// after the initial, with any tone digit stripped.
func syllableFinal(s string) string {
	s = strings.TrimRight(s, "123456")
	for _, in := range jyutpingInitials {
		if strings.HasPrefix(s, in) {
			return s[len(in):]
		}
	}
	return s
}

// weakJyutpingFinal reports whether the syllable ends in a bare short-vowel final
// (e, i, o, u). These are valid Jyutping but also very common in English
// ("do", "be", "ze"), so a compact tone-less split containing one is too
// ambiguous to retry as Jyutping. Syllabic nasals ("m", "ng") and multi-letter
// finals are unambiguous and allowed.
func weakJyutpingFinal(s string) bool {
	switch syllableFinal(s) {
	case "e", "i", "o", "u":
		return true
	}
	return false
}

// maxSyllableBytes is the longest valid syllable: a two-letter initial, a
// four-letter final and a tone digit.
const maxSyllableBytes = 7

// segmentJyutping splits s into the fewest valid Jyutping syllables that cover
// the whole string, or returns nil when no full split exists. Fewest syllables
// (the longest syllables) wins because that matches how the word is spoken and
// avoids breaking words like "ding" into "di ng". Among equally short splits the
// longest first syllable wins.
func segmentJyutping(s string) []string {
	// count[pos] is the fewest syllables covering s[pos:] (0 at the end of s, or
	// when there is no split); next[pos] is where the first of them ends (0 when
	// there is no split). Both are filled from the end of s backwards.
	count := make([]int, len(s)+1)
	next := make([]int, len(s)+1)
	for pos := len(s) - 1; pos >= 0; pos-- {
		for end := min(len(s), pos+maxSyllableBytes); end > pos; end-- {
			if end < len(s) && next[end] == 0 {
				continue
			}
			if next[pos] != 0 && count[end]+1 >= count[pos] {
				continue
			}
			if jyutpingSyllableRe.MatchString(s[pos:end]) {
				count[pos], next[pos] = count[end]+1, end
			}
		}
	}
	var syllables []string
	for pos := 0; next[pos] != 0; pos = next[pos] {
		syllables = append(syllables, s[pos:next[pos]])
	}
	return syllables
}
