package parse

import (
	"regexp"
	"strings"
	"unicode"
)

// Slide headings arrive as WE DEVELOP PARTIAL OBEDIENCE, as Title Case, or as
// ordinary sentences, and a service wants them all to read the same: "We
// develop partial obedience". The hard part is what must keep its capital.
// That is "I", acronyms, and names: a fixed few (God, Jesus, the Lord), and
// whatever the notes themselves capitalise in the middle of a sentence (Israel
// in a verse, Wiersbe in a quote).

// alwaysCapitalised are words that keep their capital in any heading.
var alwaysCapitalised = map[string]bool{
	"god": true, "jesus": true, "christ": true, "lord": true, "satan": true,
	"bible": true, "messiah": true, "yahweh": true, "jehovah": true,
}

// acronyms keep their capitals. Words that are also ordinary words (AM, US,
// IT) are left out, as a heading in capitals can't tell them apart.
var acronyms = map[string]bool{
	"NIV": true, "ESV": true, "KJV": true, "NKJV": true, "NLT": true, "NASB": true,
	"CSB": true, "HCSB": true, "TV": true, "USA": true, "UK": true, "DNA": true,
	"AI": true, "CEO": true, "HIV": true, "FBI": true, "GPS": true, "SMS": true,
}

// functionWords are the small words a Title Case heading leaves in lower case.
var functionWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"nor": true, "for": true, "so": true, "yet": true, "of": true, "in": true,
	"on": true, "at": true, "to": true, "by": true, "with": true, "from": true,
	"as": true, "into": true, "onto": true, "over": true, "via": true,
	"is": true, "are": true, "was": true, "be": true, "up": true, "out": true,
	"off": true, "than": true, "per": true, "vs": true,
}

// commonWords are ordinary words that a verse may capitalise inside a title
// ("the Most Holy Place", "the Day of Atonement") without them being names, so
// seeing one capitalised mid-sentence does not make it a name.
var commonWords = map[string]bool{
	"most": true, "place": true, "places": true, "day": true, "days": true,
	"time": true, "times": true, "way": true, "ways": true, "word": true,
	"words": true, "life": true, "lives": true, "house": true, "home": true,
	"law": true, "laws": true, "name": true, "names": true, "man": true,
	"men": true, "woman": true, "women": true, "people": true, "world": true,
	"earth": true, "heaven": true, "heavens": true, "hell": true, "church": true,
	"kingdom": true, "gospel": true, "scripture": true, "scriptures": true,
	"truth": true, "love": true, "grace": true, "peace": true, "joy": true,
	"hope": true, "faith": true, "power": true, "glory": true, "light": true,
	"darkness": true, "death": true, "sin": true, "sins": true, "good": true,
	"great": true, "new": true, "old": true, "first": true, "last": true,
	"holy": true, "high": true, "true": true, "living": true, "eternal": true,
	"righteous": true, "mighty": true, "blessed": true, "sacred": true,
	"covenant": true, "salvation": true, "mercy": true, "wisdom": true,
	"fear": true, "heart": true, "hearts": true, "mind": true, "soul": true,
	"all": true, "every": true, "other": true, "same": true, "only": true,
	"one": true, "two": true, "three": true, "also": true, "then": true,
	"therefore": true, "now": true, "here": true, "there": true, "who": true,
	"what": true, "when": true, "where": true, "why": true, "how": true,
}

// anonymous are the "authors" that are not a person's name.
var anonymous = map[string]bool{
	"unknown": true, "anonymous": true, "annonymous": true, "author": true,
	"proverb": true, "saying": true, "source": true, "various": true,
}

// abbreviations (without their dots) that end in a full stop without ending
// the sentence.
var abbreviations = map[string]bool{
	"eg": true, "ie": true, "vs": true, "etc": true, "cf": true, "dr": true,
	"mr": true, "mrs": true, "ms": true, "st": true, "no": true, "vol": true,
	"ch": true, "rev": true, "ps": true,
}

var holySpiritRE = regexp.MustCompile(`(?i)\bholy (spirit|ghost)\b`)

type textCase int

const (
	caseOther textCase = iota // already sentence case, lower case, or no letters
	caseUpper                 // WE DEVELOP PARTIAL OBEDIENCE
	caseTitle                 // We Develop Partial Obedience
)

// classify says how s is cased. Title Case is the case where every word that
// is not a small function word starts with a capital; "Moses led Israel" has
// capitals but is not Title Case, as "led" does not.
func classify(s string) textCase {
	hasUpper, hasLower := false, false
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		}
	}
	if !hasUpper {
		return caseOther
	}
	if !hasLower {
		return caseUpper
	}
	content := 0
	for _, w := range wordsOf(s) {
		if !hasLetter(w) || functionWords[strings.ToLower(w)] {
			continue
		}
		if r := []rune(w)[0]; !unicode.IsUpper(r) {
			return caseOther
		}
		content++
	}
	if content == 0 {
		return caseOther
	}
	return caseTitle
}

// SentenceCase writes s in sentence case: the first word of each sentence has
// a capital and nothing else does, except "I", acronyms, the names in proper
// (lower-case words, as ProperNouns returns them) and the few that are always
// capitalised. Text that is already sentence case is left as it is, apart from
// a capital at the start of each sentence.
func SentenceCase(s string, proper map[string]bool) string {
	mode := classify(s)
	r := []rune(s)
	var sb strings.Builder
	capNext := true // the next word starts a sentence
	for i := 0; i < len(r); {
		if !isWordRune(r[i]) {
			if sentenceEndsAt(r, i) {
				capNext = true
			}
			sb.WriteRune(r[i])
			i++
			continue
		}
		j := wordEnd(r, i)
		sb.WriteString(caseWord(string(r[i:j]), mode, capNext, proper))
		capNext = false
		i = j
	}
	out := sb.String()
	if mode != caseOther {
		out = holySpiritRE.ReplaceAllStringFunc(out, func(m string) string {
			w := strings.Fields(m)
			return "Holy " + capitalizeFirst(strings.ToLower(w[1]))
		})
	}
	return out
}

// sentenceEndsAt reports whether r[i] is a full stop, ! or ? that ends a
// sentence: one followed by a space or the end (closing quotes and brackets
// allowed in between), and not the dot of an abbreviation such as "e.g." or
// "vs.", nor of a number such as 3.5.
func sentenceEndsAt(r []rune, i int) bool {
	if r[i] != '.' && r[i] != '!' && r[i] != '?' {
		return false
	}
	j := i + 1
	for j < len(r) && strings.ContainsRune("”’\")]", r[j]) {
		j++
	}
	if j < len(r) && !unicode.IsSpace(r[j]) {
		return false
	}
	if r[i] == '.' {
		k := i
		for k > 0 && (unicode.IsLetter(r[k-1]) || r[k-1] == '.') {
			k--
		}
		if abbreviations[strings.ToLower(strings.ReplaceAll(string(r[k:i]), ".", ""))] {
			return false
		}
	}
	return true
}

// caseWord converts one word. first says it starts a sentence.
func caseWord(w string, mode textCase, first bool, proper map[string]bool) string {
	if !hasLetter(w) {
		return w
	}
	lw := strings.ToLower(w)
	norm := strings.ReplaceAll(lw, "’", "'")
	switch norm {
	case "i", "i'm", "i'll", "i've", "i'd":
		return "I" + lw[1:]
	}
	base := baseWord(norm)
	if w == strings.ToUpper(w) && acronyms[strings.ToUpper(base)] {
		return w
	}
	if mode == caseOther {
		if first {
			return capitalizeFirst(w)
		}
		return w
	}
	if mode == caseTitle && keepsItsCase(w) {
		return w
	}
	if first || alwaysCapitalised[base] || proper[base] {
		return capitalizeFirst(lw)
	}
	return lw
}

// keepsItsCase reports whether a word in a Title Case heading has capitals of
// its own that are not just its first letter: an acronym (AI) or a word such
// as McDonald or iPhone.
func keepsItsCase(w string) bool {
	rs := []rune(w)
	if len(rs) < 2 {
		return false
	}
	for _, r := range rs[1:] {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

// ProperNouns finds the names in a set of entries that a heading in capitals
// would lose: words that the verses, quotes and sentence-case headings
// capitalise in the middle of a sentence and never write in lower case, plus
// the book in each reference and the names of the people quoted. The words
// are lower case, without a trailing 's.
func ProperNouns(entries []Entry) map[string]bool {
	proper := map[string]bool{}
	capMid := map[string]bool{}
	lower := map[string]bool{}
	learn := func(text string) {
		r := []rune(text)
		capNext := true
		for i := 0; i < len(r); {
			if !isWordRune(r[i]) {
				switch r[i] {
				case '.', '!', '?', ':', ';', '—', '–', '“', '"', '‘':
					capNext = true // a sentence, or a quotation, starts here
				}
				i++
				continue
			}
			j := wordEnd(r, i)
			w := string(r[i:j])
			i = j
			if hasLetter(w) {
				base := baseWord(strings.ReplaceAll(strings.ToLower(w), "’", "'"))
				switch first := []rune(w)[0]; {
				case len([]rune(base)) < 2 || base == "i" || w == strings.ToUpper(w):
				case unicode.IsLower(first):
					lower[base] = true
				case !capNext:
					capMid[base] = true
				}
			}
			capNext = false
		}
	}
	for _, e := range entries {
		switch e.Kind {
		case KindScripture:
			learn(e.Verse)
			for _, w := range nameWords(e.Reference) {
				if !anonymous[w] {
					proper[w] = true
				}
			}
		case KindTitle, KindPoint:
			if classify(e.Text) == caseOther {
				learn(e.Text)
			}
		}
	}
	for w := range capMid {
		if !lower[w] && !commonWords[w] {
			proper[w] = true
		}
	}
	return proper
}

// nameWords are the words of a reference or an author that are names: the
// book of "1 Corinthians 15:58 NIV" (everything between the leading number and
// the chapter), or every word of "Warren Wiersbe".
func nameWords(ref string) []string {
	var out []string
	for _, tok := range strings.Fields(ref) {
		if strings.ContainsAny(tok, "0123456789") {
			if len(out) > 0 {
				break // the chapter: what follows is not the book
			}
			continue // the 1 of "1 Corinthians"
		}
		for _, w := range wordsOf(tok) {
			if lw := strings.ToLower(w); len([]rune(lw)) >= 2 && !functionWords[lw] {
				out = append(out, baseWord(strings.ReplaceAll(lw, "’", "'")))
			}
		}
	}
	return out
}

// SentenceCaseEntries puts the text of every Title and Point (which includes
// Truth and the other keyword slides) in sentence case. Scripture, quotes and
// the rest are the author's words and are left alone.
func SentenceCaseEntries(entries []Entry) {
	proper := ProperNouns(entries)
	for i := range entries {
		switch entries[i].Kind {
		case KindTitle, KindPoint:
			entries[i].Text = SentenceCase(entries[i].Text, proper)
		}
	}
}

// wordsOf splits s into words: runs of letters and digits, with apostrophes
// inside a word ("God’s") kept.
func wordsOf(s string) []string {
	r := []rune(s)
	var out []string
	for i := 0; i < len(r); {
		if !isWordRune(r[i]) {
			i++
			continue
		}
		j := wordEnd(r, i)
		out = append(out, string(r[i:j]))
		i = j
	}
	return out
}

// wordEnd returns where the word starting at r[i] ends.
func wordEnd(r []rune, i int) int {
	j := i
	for j < len(r) && (isWordRune(r[j]) || ((r[j] == '\'' || r[j] == '’') && j+1 < len(r) && isWordRune(r[j+1]))) {
		j++
	}
	return j
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func hasLetter(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

// baseWord strips a possessive: "god's" -> "god".
func baseWord(norm string) string {
	return strings.TrimSuffix(strings.TrimSuffix(norm, "'s"), "'")
}

func capitalizeFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
