package dictionary

import (
	"regexp"
	"strings"
)

// maxBaseMentions skips a base word used in so many meanings that adding it would
// bury the typed word.
const maxBaseMentions = 4000

// minTypedMeanings is how many entries must mean exactly the typed word for it to
// be searched on its own.
const minTypedMeanings = 3

var (
	formWordRe = regexp.MustCompile(`^[a-z]{4,}$`)
	// A short stem such as "hop" or "us" has more likely lost a final "e".
	shortStemRe = regexp.MustCompile(`^[^aeiou]*[aeiou][^aeiouwxy]$`)
)

// notForms are words that only look inflected, or whose ending cannot be undone by
// these rules: stripping it would give an unrelated word ("does" is not the plural
// of "doe", nor "herring" a form of "her"). Some are place names ("yining").
var notForms = map[string]bool{
	"does": true, "james": true, "ganges": true, "hayes": true,
	"herring": true, "hives": true, "outing": true, "earring": true, "cried": true,
	"shilling": true, "changling": true, "yining": true, "baoding": true, "theses": true,
	"moped": true, "pants": true, "greed": true,
}

// baseForms returns the words that key may be the plural, -ing or -ed form of, most
// likely first. They are guesses: the caller checks which ones the dictionary has.
func baseForms(key string) []string {
	if !formWordRe.MatchString(key) || notForms[key] {
		return nil
	}
	var candidates []string
	if stem, ok := strings.CutSuffix(key, "s"); ok && !strings.HasSuffix(stem, "s") {
		if singular, ok := strings.CutSuffix(key, "ies"); ok {
			candidates = append(candidates, singular+"y")
		}
		candidates = append(candidates, stem)
		if bare, ok := strings.CutSuffix(key, "es"); ok {
			candidates = append(candidates, bare)
		}
	} else if stem, ok := strings.CutSuffix(key, "ing"); ok && strings.ContainsAny(stem, "aeiouy") {
		candidates = stemForms(stem, !strings.ContainsRune("aeioy", rune(stem[len(stem)-1])))
	} else if stem, ok := strings.CutSuffix(key, "ed"); ok {
		candidates = stemForms(stem, true)
	}
	var bases []string
	for _, c := range candidates {
		if len(c) >= 3 {
			bases = append(bases, c)
		}
	}
	return bases
}

// stemForms orders the words an -ing or -ed stem may come from.
func stemForms(stem string, mayAddE bool) []string {
	n := len(stem)
	var forms []string
	switch {
	case n >= 2 && stem[n-1] == stem[n-2] && !strings.ContainsRune("aeiou", rune(stem[n-1])):
		forms = []string{stem[:n-1], stem}
		// These letters are often doubled in the base word itself ("fall", "hiss").
		if strings.ContainsRune("lsfz", rune(stem[n-1])) {
			forms = []string{stem, stem[:n-1]}
		}
	case shortStemRe.MatchString(stem):
		if mayAddE {
			return []string{stem + "e", stem}
		}
		return []string{stem}
	default:
		forms = []string{stem}
	}
	if mayAddE {
		forms = append(forms, stem+"e")
	}
	return forms
}
