package dictionary

import (
	"slices"
	"strings"
	"unicode"
)

// The tables below describe the FTS5 "unicode61" tokenizer of entries_fts.
// TestIndexKeyAgreesWithTokenizer checks them against it.

// foldedLetters lists, after each base letter, the letters the index reads as it.
var foldedLetters = [...]string{
	"aÀÁÂÃÄÅàáâãäåĀāĂăĄąǍǎȀȁȂȃȦȧḀḁẠạẢả\u212b", "bḂḃḄḅḆḇ", "cÇçĆćĈĉĊċČč",
	"dĎďḊḋḌḍḎḏḐḑḒḓ", "eÈÉÊËèéêëĒēĔĕĖėĘęĚěȄȅȆȇȨȩḘḙḚḛẸẹẺẻẼẽ", "fḞḟ",
	"gĜĝĞğĠġĢģǦǧǴǵḠḡ", "hĤĥȞȟḢḣḤḥḦḧḨḩḪḫẖ", "iÌÍÎÏìíîïĨĩĪīĬĭĮįİǏǐȈȉȊȋḬḭỈỉỊị",
	"jĴĵǰ", "kĶķǨǩḰḱḲḳḴḵ\u212a", "lĹĺĻļĽľḶḷḺḻḼḽ",
	"mḾḿṀṁṂṃ", "nÑñŃńŅņŇňǸǹṄṅṆṇṈṉṊṋ", "oÒÓÔÕÖòóôõöŌōŎŏŐőƠơǑǒǪǫȌȍȎȏȮȯỌọỎỏ",
	"pṔṕṖṗ", "rŔŕŖŗŘřȐȑȒȓṘṙṚṛṞṟ", "sŚśŜŝŞşŠšſȘșṠṡṢṣẛ",
	"tŢţŤťȚțṪṫṬṭṮṯṰṱẗ", "uÙÚÛÜùúûüŨũŪūŬŭŮůŰűŲųƯưǓǔȔȕȖȗṲṳṴṵṶṷỤụỦủ", "vṼṽṾṿ",
	"wŴŵẀẁẂẃẄẅẆẇẈẉẘ", "xẊẋẌẍ", "yÝýÿŶŷŸȲȳẎẏẙỲỳỴỵỶỷỸỹ",
	"zŹźŻżŽžẐẑẒẓẔẕ",
}

// removedMarks are the combining marks the index drops from inside a word.
var removedMarks = &unicode.RangeTable{R16: []unicode.Range16{
	{0x300, 0x304, 1}, {0x306, 0x30c, 1}, {0x30f, 0x311, 2}, {0x31b, 0x323, 8},
	{0x324, 0x328, 1}, {0x32d, 0x32e, 1}, {0x330, 0x331, 1},
}}

// wordRanges holds, in order, the ranges with newer symbols and marks that the
// index does not split words at.
var wordRanges = [...][2]rune{
	{0x58D, 0x58E}, {0x605, 0x605}, {0x61C, 0x61D}, {0x7FD, 0x7FF}, {0x888, 0x8E3},
	{0x8FF, 0x8FF}, {0x9FD, 0x9FE}, {0xA76, 0xA76}, {0xAFA, 0xAFF}, {0xB55, 0xB55},
	{0xC00, 0xC00}, {0xC04, 0xC3C}, {0xC77, 0xC77}, {0xC81, 0xC81}, {0xC84, 0xC84},
	{0xCF3, 0xD01}, {0xD3B, 0xD3C}, {0xD4F, 0xD4F}, {0xD81, 0xD81}, {0xEBA, 0xEBA},
	{0xECE, 0xECE}, {0x1715, 0x1715}, {0x180F, 0x1886}, {0x1AB0, 0x1AEB}, {0x1B4E, 0x1B4F},
	{0x1B7D, 0x1B7F}, {0x1CF7, 0x1CF9}, {0x1DE7, 0x1DFB}, {0x2066, 0x2069}, {0x20BA, 0x20C1},
	{0x218A, 0x218B}, {0x23F4, 0x23FF}, {0x2427, 0x2429}, {0x2700, 0x2700}, {0x2B4D, 0x2B4F},
	{0x2B5A, 0x2BFF}, {0x2E3C, 0x2E5D}, {0x2FFC, 0x2FFF}, {0x31E4, 0x31EF}, {0x32FF, 0x32FF},
	{0xA69E, 0xA69E}, {0xA82C, 0xA82C}, {0xA8C5, 0xA8C5}, {0xA8FC, 0xA8FF}, {0xA9E5, 0xA9E5},
	{0xAA7C, 0xAA7D}, {0xAB5B, 0xAB6B}, {0xFBC2, 0xFBD2}, {0xFD40, 0xFDCF}, {0xFDFE, 0xFDFF},
	{0xFE27, 0xFE2F}, {0x1018C, 0x1018E}, {0x1019C, 0x101A0}, {0x102E0, 0x1037A}, {0x1056F, 0x1056F},
	{0x10877, 0x10878}, {0x10AC8, 0x10AF6}, {0x10B99, 0x10F89}, {0x11070, 0x1107F}, {0x110C2, 0x110CD},
	{0x11145, 0x11175}, {0x111C9, 0x1166C}, {0x116B9, 0x11FFF}, {0x12474, 0x16F4F}, {0x16F7F, 0x16F87},
	{0x16FE2, 0x1CFC3}, {0x1D1DE, 0x1D1EA}, {0x1D800, 0x1ED2E}, {0x1F0BF, 0x1F0BF}, {0x1F0E0, 0x1F10F},
	{0x1F12F, 0x1F12F}, {0x1F16C, 0x1F16F}, {0x1F19B, 0x1F1AD}, {0x1F23B, 0x1F23B}, {0x1F260, 0x1F265},
	{0x1F321, 0x1F32F}, {0x1F336, 0x1F336}, {0x1F37D, 0x1F37F}, {0x1F394, 0x1F39F}, {0x1F3C5, 0x1F3C5},
	{0x1F3CB, 0x1F3DF}, {0x1F3F1, 0x1F3FF}, {0x1F43F, 0x1F43F}, {0x1F441, 0x1F441}, {0x1F4F8, 0x1F4F8},
	{0x1F4FD, 0x1F4FF}, {0x1F53E, 0x1F53F}, {0x1F544, 0x1F54F}, {0x1F568, 0x1F5FA}, {0x1F641, 0x1F644},
	{0x1F650, 0x1F67F}, {0x1F6C6, 0x1F6FC}, {0x1F774, 0x1FBFA},
}

// indexKey is a token as the index reads it: its words, lowercased and unaccented,
// separated by single spaces. Where that is uncertain a character is kept as it is,
// so two tokens share a key only if the index reads them as the same words.
func indexKey(token string) string {
	key := strings.Map(indexRune, token)
	return strings.Join(strings.Fields(key), " ")
}

// indexRune maps one character for indexKey: a space splits words, -1 removes it.
func indexRune(r rune) rune {
	switch {
	case unicode.Is(removedMarks, r):
		return -1
	case splitsWords(r):
		return ' '
	case r <= unicode.MaxASCII:
		return unicode.ToLower(r)
	}
	for _, letters := range foldedLetters {
		if strings.ContainsRune(letters[1:], r) {
			return rune(letters[0])
		}
	}
	return r
}

// splitsWords reports whether the index is known to split words at r: an assigned
// character other than a letter, a number or private use, outside wordRanges.
func splitsWords(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsNumber(r) ||
		!unicode.In(r, unicode.P, unicode.S, unicode.Z, unicode.M, unicode.Cc, unicode.Cf) {
		return false
	}
	_, inRange := slices.BinarySearchFunc(wordRanges[:], r, func(span [2]rune, r rune) int {
		switch {
		case span[1] < r:
			return -1
		case span[0] > r:
			return 1
		}
		return 0
	})
	return !inRange
}
