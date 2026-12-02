package parse

import (
	"regexp"
	"strings"
	"unicode"
)

// Kind is the type of a parsed notes entry.
type Kind string

const (
	KindTitle     Kind = "title"
	KindPoint     Kind = "point"
	KindScripture Kind = "scripture"
	KindImage     Kind = "image"
	KindBackTo    Kind = "backto"
)

// Entry is one recognised item from a notes outline.
type Entry struct {
	Kind Kind

	// Title, Point, Image: the text. Point also has a Label ("Point 1",
	// "Condition 2", ...).
	Text  string
	Label string

	// Scripture
	Reference string // e.g. "Ephesians 2:1-10 NIV"
	Verse     string

	// Back to <Ref> when I say: <Trigger>
	Ref     string
	Trigger string
}

// Summary is a one-line description for review screens.
func (e Entry) Summary() (kind, text string) {
	switch e.Kind {
	case KindTitle:
		return "Title", e.Text
	case KindPoint:
		return e.Label, e.Text
	case KindScripture:
		return "Scripture", e.Reference + ": " + truncate(e.Verse, 100)
	case KindImage:
		return "Image (add manually)", e.Text
	case KindBackTo:
		if e.Trigger == "" {
			return "Back to " + e.Ref, "(same slide again)"
		}
		return "Back to " + e.Ref, e.Trigger
	}
	return string(e.Kind), e.Text
}

var (
	// A reference line: book, chapter:verses, optional version. The verses
	// can be a range or a comma list, and a trailing "says:" is allowed:
	//   "Ephesians 2:1-10 (NIV)"
	//   "1 Samuel 17:1-5,8-16,24-26,31-37 (NIV)"
	//   "2 Samuel 3:1 (HCSB) says:"
	//   "1 Samuel 7:5-6 (NIV) it says:"
	scriptureRE = regexp.MustCompile(`^([1-3]?\s?[A-Za-z][A-Za-z ]*?)\s+` +
		`(\d+:\d+(?:\s*[-–]\s*\d+(?::\d+)?)?` + // 17:1, 17:1-5, 3:1–4:2
		`(?:\s*,\s*\d+(?::\d+)?(?:\s*[-–]\s*\d+(?::\d+)?)?)*)` + // ,8-16 ,24
		`\s*\(?([A-Za-z]{2,6})?\)?(?:\s+(?:it\s+)?says)?\s*:?$`)
	// The text may follow on the same line ("POINT 1: …", "POINT 1 …"), or be
	// on the lines below: "POINT 1:" or just "Point 1" on a line of its own.
	pointRE = regexp.MustCompile(`(?i)^(SUB\s?POINT|POINT|CONDITION|DRIVEN)\s+(\d+)\s*(?::\s*(.*)|\s+(.+))?$`)
	// Any other ALL-CAPS label, e.g. "TRUTH: Sin is a momentum killer".
	capsLabelRE = regexp.MustCompile(`^([A-Z]{3,})(?:\s+(\d+))?\s*:\s*(.+)$`)
	// "Scripture:" on a line of its own introduces a reference on the next
	// line (which may be a non-biblical source such as "African Proverb").
	scriptureMarkerRE = regexp.MustCompile(`(?i)^Scripture\s*:\s*$`)
	titleRE           = regexp.MustCompile(`(?i)^Title\s*:\s*(.+)$`)
	// "Image: ..." or a short description before it ("Memorial stone image: ...").
	imageRE = regexp.MustCompile(`(?i)^(?:\S+\s+){0,3}image\s*:\s*(.+)$`)
	// "Friedrich August Tholuck quote:" introduces a quotation, shown like
	// scripture with the author as its reference. The colon is optional
	// ("John Ortberg quote" on a line of its own); the quote may follow on
	// the same line or on the lines below.
	quoteRE = regexp.MustCompile(`(?i)^((?:\S+\s+){0,5}?\S+)\s+quote\s*(?::\s*(.*)|)$`)
	// "Back to Point 1 when I say: …" (any label), or the short forms
	// "Back to Point 1" and "Back to Title: “…”". The short form only
	// accepts Title or a numbered label, so verse text such as "back to
	// Jerusalem" isn't mistaken for one.
	backToRE          = regexp.MustCompile(`(?i)^Back to (.+?) when I say\s*:\s*(.*)$`)
	backToShortRE     = regexp.MustCompile(`^Back to ((?i:title)|[A-Za-z]+ \d+)\s*(?::\s*(.*)|\.)?$`)
	leadingVerseNumRE = regexp.MustCompile(`^\d{1,3}(?:\s*[-–]\s*\d{1,3})?\s+`)
	verseNumRE        = regexp.MustCompile(`^\d{1,3}$`)
	spacesRE          = regexp.MustCompile(`\s+`)
)

func isLabelLine(s string) bool {
	return scriptureMarkerRE.MatchString(s) || quoteRE.MatchString(s) || pointRE.MatchString(s) || titleRE.MatchString(s) || imageRE.MatchString(s) ||
		backToRE.MatchString(s) || backToShortRE.MatchString(s) || scriptureRE.MatchString(s) || isCapsLabel(s)
}

// isCapsLabel matches labels like "TRUTH: …" that aren't handled elsewhere.
func isCapsLabel(s string) bool {
	m := capsLabelRE.FindStringSubmatch(s)
	return m != nil && m[1] != "TITLE" && m[1] != "IMAGE" && m[1] != "SCRIPTURE"
}

// isAuthorLine reports whether s looks like a person's name on its own: a few
// capitalised words (initials and "de", "van" etc. allowed) with no sentence
// punctuation or label of any kind.
func isAuthorLine(s string) bool {
	words := strings.Fields(s)
	if len(words) < 2 || len(words) > 6 || isLabelLine(s) || strings.ContainsAny(s, "“”\"‘’:;?!,0123456789") {
		return false
	}
	for _, w := range words {
		switch strings.ToLower(w) {
		case "de", "da", "del", "di", "van", "von", "der", "la", "le", "of", "the", "and", "jr.", "sr.":
			continue
		}
		if r := []rune(w)[0]; !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

// endsSentence reports whether s ends with sentence punctuation, optionally
// followed by a closing quote or bracket.
func endsSentence(s string) bool {
	s = strings.TrimRight(s, "”\"’')]")
	return strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") || strings.HasSuffix(s, "?")
}

// opensQuote reports whether s begins with an opening quotation mark.
func opensQuote(s string) bool {
	return strings.HasPrefix(s, "“") || strings.HasPrefix(s, `"`)
}

// unquote trims surrounding quote marks from a trigger phrase.
func unquote(s string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(s), `"“”'‘’`))
}

// Notes parses a labelled outline. Lines that don't match any known label
// are returned as unrecognized rather than guessed at, so nothing silently
// goes missing.
func Notes(rawLines []string) (entries []Entry, unrecognized []string) {
	return NotesWith(rawLines, nil)
}

// NotesWith is Notes with a first check for quote authors: a line on its own
// that known reports as a person (returning their canonical name) is a
// quotation, whatever surrounds it. Bare names that known doesn't recognise
// still fall back to the layout heuristic. known may be nil.
func NotesWith(rawLines []string, known func(line string) (string, bool)) (entries []Entry, unrecognized []string) {
	var lines []string
	for _, l := range rawLines {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if known != nil {
		for i, l := range lines {
			if name, ok := known(l); ok && !isLabelLine(l) {
				lines[i] = name + " quote:"
			}
		}
	}
	// A bare author line ("A.W. Tozer") above an opening quote mark is a
	// quotation, as if it had said "A.W. Tozer quote:". To keep a name that
	// merely wraps inside a verse out of this, the line before it must be a
	// label or the end of a sentence.
	for i := 0; i+1 < len(lines); i++ {
		if isAuthorLine(lines[i]) && opensQuote(lines[i+1]) &&
			(i == 0 || !scriptureMarkerRE.MatchString(lines[i-1])) &&
			(i == 0 || isLabelLine(lines[i-1]) || endsSentence(lines[i-1])) {
			lines[i] += " quote:"
		}
	}
	n := len(lines)
	i := 0
	for i < n && !isLabelLine(lines[i]) {
		i++ // skip the document heading before the first real label
	}

	// continuation gathers following non-label lines (a label's text can
	// wrap onto several lines), dropping stray verse numbers.
	continuation := func(start int) (string, int) {
		j := start
		var extra []string
		for j < n && !isLabelLine(lines[j]) {
			if !verseNumRE.MatchString(lines[j]) {
				extra = append(extra, lines[j])
			}
			j++
		}
		return strings.TrimSpace(strings.Join(extra, " ")), j
	}
	join := func(a, b string) string { return strings.TrimSpace(a + " " + b) }

	for i < n {
		line := lines[i]
		if m := titleRE.FindStringSubmatch(line); m != nil {
			extra, next := continuation(i + 1)
			entries = append(entries, Entry{Kind: KindTitle, Text: join(m[1], extra)})
			i = next
			continue
		}
		if m := imageRE.FindStringSubmatch(line); m != nil {
			// An image description ends at its line break, so what follows
			// is left for the next label or reported as unrecognized. The
			// exception is a quoted trigger that wraps: keep reading until
			// its closing quote.
			text := m[1]
			i++
			for strings.Count(text, "“") > strings.Count(text, "”") && i < n && !isLabelLine(lines[i]) {
				text = join(text, lines[i])
				i++
			}
			entries = append(entries, Entry{Kind: KindImage, Text: text})
			continue
		}
		if m := quoteRE.FindStringSubmatch(line); m != nil {
			extra, next := continuation(i + 1)
			entries = append(entries, Entry{Kind: KindScripture, Reference: m[1], Verse: cleanVerse(join(m[2], extra))})
			i = next
			continue
		}
		m := backToRE.FindStringSubmatch(line)
		if m == nil {
			m = backToShortRE.FindStringSubmatch(line)
		}
		if m != nil {
			extra, next := continuation(i + 1)
			ref := strings.TrimSpace(m[1])
			if strings.EqualFold(ref, "title") {
				ref = "Title"
			}
			entries = append(entries, Entry{Kind: KindBackTo, Ref: ref, Trigger: unquote(join(m[2], extra))})
			i = next
			continue
		}
		if m := backToShortRE.FindStringSubmatch(line); m != nil {
			extra, next := continuation(i + 1)
			entries = append(entries, Entry{Kind: KindBackTo, Ref: capitalizeRef(m[1]), Trigger: cleanTrigger(join(m[2], extra))})
			i = next
			continue
		}
		if m := pointRE.FindStringSubmatch(line); m != nil {
			extra, next := continuation(i + 1)
			label := capitalize(strings.ReplaceAll(m[1], " ", "")) + " " + m[2]
			entries = append(entries, Entry{Kind: KindPoint, Label: label, Text: join(m[3]+m[4], extra)})
			i = next
			continue
		}
		if scriptureMarkerRE.MatchString(line) {
			if i+1 < n && !scriptureMarkerRE.MatchString(lines[i+1]) {
				i++
				line = lines[i]
				ref := spacesRE.ReplaceAllString(line, " ")
				if m := scriptureRE.FindStringSubmatch(line); m != nil {
					ref = scriptureRef(m)
				}
				verse, next := continuation(i + 1)
				verse = cleanVerse(verse)
				entries = append(entries, Entry{Kind: KindScripture, Reference: ref, Verse: verse})
				i = next
				continue
			}
			i++ // a "Scripture:" label with nothing after it
			continue
		}
		if m := scriptureRE.FindStringSubmatch(line); m != nil {
			ref := scriptureRef(m)
			verse, next := continuation(i + 1)
			verse = cleanVerse(verse)
			entries = append(entries, Entry{Kind: KindScripture, Reference: ref, Verse: verse})
			i = next
			continue
		}
		if isCapsLabel(line) {
			m := capsLabelRE.FindStringSubmatch(line)
			extra, next := continuation(i + 1)
			label := capitalize(m[1])
			if m[2] != "" {
				label += " " + m[2]
			}
			entries = append(entries, Entry{Kind: KindPoint, Label: label, Text: join(m[3], extra)})
			i = next
			continue
		}
		unrecognized = append(unrecognized, line)
		i++
	}
	return entries, unrecognized
}

// cleanVerse collapses whitespace and drops a leading verse number
// ("16 But Jesus..."), which isn't part of the text to display.
func cleanVerse(v string) string {
	v = strings.TrimSpace(spacesRE.ReplaceAllString(v, " "))
	v = leadingVerseNumRE.ReplaceAllString(v, "")
	// A verse range ("28-30") whose digits were dropped as superscripts
	// leaves its hyphen behind.
	return strings.TrimSpace(strings.TrimLeft(v, "-–"))
}

// cleanTrigger strips the quotes people put around a trigger phrase.
func cleanTrigger(t string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(t), "“”\""))
}

// capitalizeRef normalises "POINT 2" / "title" to "Point 2" / "Title".
func capitalizeRef(r string) string {
	return capitalize(strings.ReplaceAll(strings.Join(strings.Fields(r), " "), "SUB POINT", "SUBPOINT"))
}

func scriptureRef(m []string) string {
	verses := strings.Join(strings.Fields(m[2]), "") // "1-5, 8-16" -> "1-5,8-16"
	ref := strings.TrimSpace(m[1]) + " " + verses
	if m[3] != "" {
		ref += " " + strings.ToUpper(m[3])
	}
	return ref
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	s = strings.ToLower(s)
	return strings.ToUpper(s[:1]) + s[1:]
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
