package parse

import (
	"regexp"
	"strconv"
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
	//   "Judges 2:7 & 10 NIV"
	scriptureRE = regexp.MustCompile(`^([1-3]?\s?[A-Za-z][A-Za-z ]*?)\s+` +
		`(\d+:\d+(?:\s*[-–]\s*\d+(?::\d+)?)?` + // 17:1, 17:1-5, 3:1–4:2
		`(?:\s*[,&]\s*\d+(?::\d+)?(?:\s*[-–]\s*\d+(?::\d+)?)?)*)` + // ,8-16 ,24
		`\s*\(?([A-Za-z]{2,6})?\)?(?:\s+(?:it\s+)?says)?\s*:?$`)
	// The text may follow on the same line ("POINT 1: …", "POINT 1 …"), or be
	// on the lines below: "POINT 1:" or just "Point 1" on a line of its own.
	pointRE = regexp.MustCompile(`(?i)^(SUB\s?POINT|POINT|CONDITION|DRIVEN)\s+(\d+)\s*(?::\s*(.*)|\s+(.+))?$`)
	// Any other ALL-CAPS label, e.g. "TRUTH: Sin is a momentum killer".
	capsLabelRE = regexp.MustCompile(`^([A-Z]{3,})(?:\s+(\d+))?\s*:\s*(.+)$`)
	// "Scripture:" on a line of its own introduces a reference on the next
	// line (which may be a non-biblical source such as "African Proverb").
	scriptureMarkerRE = regexp.MustCompile(`(?i)^Scripture\s*:\s*$`)
	// "Title: …", or "TITLE - …" (a dash does as well as a colon).
	titleRE = regexp.MustCompile(`(?i)^Title\s*(?::|[-–—])\s*(.+)$`)
	// "Image: ..." or a short description before it ("Memorial stone image: ...").
	imageRE = regexp.MustCompile(`(?i)^(?:\S+\s+){0,3}image\s*:\s*(.+)$`)
	// "Image New Coke: Coca-Cola changed its recipe": the word Image, then
	// the description, which has its own colon.
	imageDescRE = regexp.MustCompile(`^Image\s+(\S[^:]{0,40}:.*)$`)
	// A reference with the verse text after it on the same line, as in
	// "Exodus 33:14 NIV My presence will go with you". The version is
	// required here (it is what tells the reference from verse text).
	scriptureInlineRE = regexp.MustCompile(`^((?:[1-3]\s?)?[A-Z][a-z]+(?:\s+(?:of\s+)?[A-Z][a-z]+){0,2})\s+` +
		`(\d+:\d+(?:\s*[-–]\s*\d+(?::\d+)?)?` +
		`(?:\s*[,&]\s*\d+(?::\d+)?(?:\s*[-–]\s*\d+(?::\d+)?)?)*)` +
		`\s*\(?([A-Z]{2,6})\)?\s+(\S.*)$`)
	// "Warren Wiersbe - “No amount of unity…”": an author, a dash, and an
	// opening quote mark. The author must look like a name.
	quoteInlineRE = regexp.MustCompile(`^(\S.*?)\s+[-–—]\s+([“"].*)$`)
	// "Truth" (or "TRUTH") on a line of its own, with the text on the lines
	// below, or after a colon. Capitalised, so a verse line that happens to
	// wrap at "truth" is left alone.
	truthRE = regexp.MustCompile(`^(Truth|TRUTH)(?:\s+(\d+))?\s*(?::\s*(.*))?$`)
	// "(THE VOICE) RESPOND WITH UNDIVIDED ATTENTION": a tag in brackets, then
	// the point in capitals. The tag says which part of the title the point
	// belongs to; it is a note to the speaker and isn't shown.
	parenPointRE = regexp.MustCompile(`^\(([^()a-z]*[A-Z][^()a-z]*)\)\s+(\S.*)$`)
	// "1. DON’T LOOK WITHIN": a numbered line whose text is a capitals heading.
	numberedRE = regexp.MustCompile(`^\d{1,2}[.)]\s+(\S.*)$`)
	// "ALTAR CALL" on a line of its own: the pastor's notes start here, so there
	// are no more slides. A note may follow it after a colon, dash or bracket
	// ("ALTAR CALL - invite people forward"), but "Altar call is when..." is not it.
	endOfSlidesRE = regexp.MustCompile(`(?i)^altar\s+call\s*(?:$|[:.!\-–—(\[].*)`)
	// "N of M" on a line of its own: the page counter in a Pages header.
	pageMarkerRE = regexp.MustCompile(`(?i)^(?:page\s+)?\d+\s+of\s+\d+$`)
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
	if _, _, ok := inlineQuote(s); ok {
		return true
	}
	if _, ok := imageDesc(s); ok {
		return true
	}
	if _, ok := parenPoint(s); ok {
		return true
	}
	return scriptureMarkerRE.MatchString(s) || quoteRE.MatchString(s) || pointRE.MatchString(s) || titleRE.MatchString(s) || imageRE.MatchString(s) ||
		backToRE.MatchString(s) || backToShortRE.MatchString(s) || scriptureRE.MatchString(s) || scriptureInlineRE.MatchString(s) ||
		truthRE.MatchString(s) || isCapsLabel(s)
}

// parenPoint splits "(THE VOICE) RESPOND WITH ATTENTION" into the point's
// text, leaving the bracketed tag out. The text must be in capitals.
func parenPoint(s string) (text string, ok bool) {
	m := parenPointRE.FindStringSubmatch(s)
	if m == nil || strings.ContainsFunc(m[2], unicode.IsLower) || !strings.ContainsFunc(m[2], unicode.IsLetter) {
		return "", false
	}
	return m[2], true
}

// subHeading returns the text of a sub-heading line: a capitals heading
// ("RECOGNISE SIN") or a numbered one ("1. DON’T LOOK WITHIN"). The caller
// decides whether one counts in context.
func subHeading(s string) (string, bool) {
	if m := numberedRE.FindStringSubmatch(s); m != nil {
		return m[1], isCapsHeading(m[1])
	}
	return s, isCapsHeading(s)
}

// inlineQuote splits "Author - “quote…”" into its author and the quote.
func inlineQuote(s string) (author, quote string, ok bool) {
	m := quoteInlineRE.FindStringSubmatch(s)
	if m == nil || !isAuthorLine(m[1]) {
		return "", "", false
	}
	return m[1], m[2], true
}

// imageDesc returns the description in "Image New Coke: …". "Image of the
// invisible God: …" is verse text, not an image.
func imageDesc(s string) (string, bool) {
	m := imageDescRE.FindStringSubmatch(s)
	if m == nil || strings.HasPrefix(strings.ToLower(m[1]), "of ") {
		return "", false
	}
	return m[1], true
}

// isCapsHeading matches a short ALL-CAPS line such as "RECOGNISE SIN": two or
// more words, no lowercase letters, digits or colon, but any other punctuation
// ("CHOOSE FEAR, NOT FAMILIARITY", "HAVE A “HERE I AM” APPROACH"). The caller
// decides whether one is a heading in context.
func isCapsHeading(s string) bool {
	if strings.ContainsAny(s, ":0123456789") {
		return false
	}
	words := strings.Fields(s)
	if len(words) < 2 {
		return false
	}
	letters := 0
	for _, r := range s {
		if unicode.IsLower(r) {
			return false
		}
		if unicode.IsLetter(r) {
			letters++
		}
	}
	for _, w := range words {
		if !strings.ContainsFunc(w, unicode.IsLetter) {
			return false
		}
	}
	return letters >= 6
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

// dropInvisible removes zero-width characters, which word processors leave
// in text and which would otherwise end up in a slide.
func dropInvisible(r rune) rune {
	switch r {
	case '\u200b', '\u2060', '\ufeff':
		return -1
	}
	return r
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
//
// Reading stops at an "ALTAR CALL" line: what follows is the pastor's notes.
//
// An empty string in rawLines marks a gap between paragraphs. Gaps matter only
// to outlines that give a source (reference, author, Truth) below its text
// instead of above it; see moveAttributionsUp.
func NotesWith(rawLines []string, known func(line string) (string, bool)) (entries []Entry, unrecognized []string) {
	var lines []string
	var gapBefore []bool // gapBefore[i]: a paragraph gap came before lines[i]
	gap := false
	inTitle := false // every line kept since a "Title:" line is part of that title
scan:
	for _, l := range rawLines {
		l = strings.TrimSpace(strings.Map(dropInvisible, l))
		switch {
		case endOfSlidesRE.MatchString(l):
			break scan
		case l == "":
			gap = true
		case pageMarkerRE.MatchString(l):
		case dateLineRE.MatchString(l) && inTitle:
			// The date under a "Title:" line is not part of the title.
		default:
			if titleRE.MatchString(l) {
				inTitle = true
			} else if isLabelLine(l) {
				inTitle = false
			}
			lines = append(lines, l)
			gapBefore = append(gapBefore, gap && len(lines) > 1)
			gap = false
		}
	}
	// Sources found below their text are moved above it; the checks that
	// follow are for authors given above their text.
	below := sourceBelow(lines, gapBefore)
	lines, gapBefore = moveAttributionsUp(lines, gapBefore, below, known)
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

	// Once a point has been seen, an ALL-CAPS line of its own ("RECOGNISE
	// SIN") is a sub-heading. Before that it is the document's heading, which
	// is skipped, so it only counts as a label from here on.
	inBody := false
	subN := 0   // sub-headings so far under the current point
	pointN := 0 // the last point number, for points that carry none
	isLabel := func(s string) bool {
		if isLabelLine(s) {
			return true
		}
		_, ok := subHeading(s)
		return inBody && ok
	}

	// continuation gathers following non-label lines (a label's text can
	// wrap onto several lines), dropping stray verse numbers. When the
	// sources are under their text, a paragraph gap ends it as well: a label's
	// text is the paragraph it is in, and what follows is reported.
	continuation := func(start int) (string, int) {
		j := start
		var extra []string
		for j < n && !isLabel(lines[j]) && !(below && gapBefore[j]) {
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
		imageText, isImage := "", false
		if m := imageRE.FindStringSubmatch(line); m != nil {
			imageText, isImage = m[1], true
		} else if t, ok := imageDesc(line); ok {
			imageText, isImage = t, true
		}
		if isImage {
			// An image description ends at its line break, so what follows
			// is left for the next label or reported as unrecognized. The
			// exception is a quoted trigger that wraps: keep reading until
			// its closing quote.
			text := imageText
			i++
			for strings.Count(text, "“") > strings.Count(text, "”") && i < n && !isLabel(lines[i]) {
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
		if author, q, ok := inlineQuote(line); ok {
			extra, next := continuation(i + 1)
			entries = append(entries, Entry{Kind: KindScripture, Reference: author, Verse: cleanVerse(join(q, extra))})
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
			inBody = true // before the continuation, so a heading right under the point ends it
			extra, next := continuation(i + 1)
			label := capitalize(strings.ReplaceAll(m[1], " ", "")) + " " + m[2]
			entries = append(entries, Entry{Kind: KindPoint, Label: label, Text: join(m[3]+m[4], extra)})
			if strings.HasPrefix(label, "Point") {
				subN = 0
				pointN, _ = strconv.Atoi(m[2])
			} else if strings.HasPrefix(label, "Subpoint") {
				subN, _ = strconv.Atoi(m[2])
			}
			i = next
			continue
		}
		if text, ok := parenPoint(line); ok {
			inBody = true
			extra, next := continuation(i + 1)
			pointN++
			subN = 0
			entries = append(entries, Entry{Kind: KindPoint, Label: "Point " + strconv.Itoa(pointN), Text: join(text, extra)})
			i = next
			continue
		}
		if scriptureMarkerRE.MatchString(line) {
			if i+1 < n && !scriptureMarkerRE.MatchString(lines[i+1]) {
				i++
				line = lines[i]
				ref := spacesRE.ReplaceAllString(line, " ")
				verses := ""
				if m := scriptureRE.FindStringSubmatch(line); m != nil {
					ref, verses = scriptureRef(m), m[2]
				}
				verse, next := continuation(i + 1)
				verse = scriptureVerse(verse, verses)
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
			verse = scriptureVerse(verse, m[2])
			entries = append(entries, Entry{Kind: KindScripture, Reference: ref, Verse: verse})
			i = next
			continue
		}
		if m := scriptureInlineRE.FindStringSubmatch(line); m != nil {
			extra, next := continuation(i + 1)
			entries = append(entries, Entry{Kind: KindScripture, Reference: scriptureRef(m), Verse: scriptureVerse(join(m[4], extra), m[2])})
			i = next
			continue
		}
		if m := truthRE.FindStringSubmatch(line); m != nil {
			inBody = true
			extra, next := continuation(i + 1)
			label := "Truth"
			if m[2] != "" {
				label += " " + m[2]
			}
			entries = append(entries, Entry{Kind: KindPoint, Label: label, Text: join(m[3], extra)})
			i = next
			continue
		}
		if isCapsLabel(line) {
			m := capsLabelRE.FindStringSubmatch(line)
			inBody = true
			extra, next := continuation(i + 1)
			label := capitalize(m[1])
			if m[2] != "" {
				label += " " + m[2]
			}
			entries = append(entries, Entry{Kind: KindPoint, Label: label, Text: join(m[3], extra)})
			i = next
			continue
		}
		if text, ok := subHeading(line); inBody && ok {
			extra, next := continuation(i + 1)
			subN++
			entries = append(entries, Entry{Kind: KindPoint, Label: "Subpoint " + strconv.Itoa(subN), Text: join(text, extra)})
			i = next
			continue
		}
		unrecognized = append(unrecognized, line)
		i++
	}
	return entries, unrecognized
}

// scriptureVerse cleans a passage's text. verses is the reference's verse
// spec ("6:1-23"), or "" when there isn't one.
func scriptureVerse(v, verses string) string {
	return stripVerseNumbers(cleanVerse(v), verseNumbers(verses))
}

// verseNumbers lists the verse numbers a spec such as "6:1-23", "10:19,22"
// or "17:1-5,8-16" covers, in order. It returns nil for a spec it can't read
// or that crosses a chapter ("3:1-4:2").
func verseNumbers(spec string) []int {
	var nums []int
	chapter := ""
	for part := range strings.SplitSeq(strings.ReplaceAll(spec, "&", ","), ",") {
		part = strings.Join(strings.Fields(part), "")
		if c, rest, ok := strings.Cut(part, ":"); ok {
			if chapter != "" && c != chapter {
				return nil
			}
			chapter, part = c, rest
		}
		lo, hi, isRange := strings.Cut(strings.ReplaceAll(part, "–", "-"), "-")
		from, err := strconv.Atoi(lo)
		if err != nil {
			return nil
		}
		to := from
		if isRange {
			if to, err = strconv.Atoi(hi); err != nil || to < from || to-from > 200 {
				return nil // includes "4:2" in "3:1-4:2"
			}
		}
		for v := from; v <= to; v++ {
			nums = append(nums, v)
		}
	}
	return nums
}

// stripVerseNumbers removes the verse numbers printed inside a passage's text
// ("…thirty thousand. 2 He and all his men…"). Only a number that is the next
// verse of the passage, in order, is removed, so a figure in the text itself
// ("12 tribes") is left alone. The first verse's number was already dropped
// from the front by cleanVerse.
func stripVerseNumbers(v string, nums []int) string {
	if len(nums) < 2 {
		return v
	}
	next := 1
	var out []string
	for w := range strings.FieldsSeq(v) {
		if next < len(nums) && w == strconv.Itoa(nums[next]) {
			next++
			continue
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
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
	verses = strings.ReplaceAll(verses, "&", " & ")  // "7&10" -> "7 & 10"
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
