package parse

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
)

// Outlines give the source of a passage (a reference, an author, "Truth")
// either above its text, the usual way:
//
//	Judges 21:25 NIV
//	In those days there was no king in Israel…
//
// or below it, the way it will sit on the slide:
//
//	In those days there was no king in Israel…
//	Judges 21:25 NIV
//
//	Apostasy and Anarchy go together.
//	Warren Wiersbe
//
//	Don't desire spiritual experiences more than spiritual disciplines.
//	Truth
//
// The rest of the parser reads a label first and its text after it, so a source
// found below its text is moved above it (a bare author becomes "Author
// quote:") and the ordinary rules apply. Each source decides for itself, so the
// two ways can be mixed in one outline. Paragraph gaps, which Notes receives as
// empty strings, say where a passage starts.

// notesLayout is the outline's lines and where paragraph gaps fall.
type notesLayout struct {
	lines []string
	gap   []bool // gap[i]: a paragraph gap came before lines[i]
}

// textBefore: line i has running text directly above it, in the same paragraph.
func (n notesLayout) textBefore(i int) bool {
	return i > 0 && !n.gap[i] && !isStructural(n.lines[i-1])
}

// textAfter: line i has running text directly below it, in the same paragraph.
func (n notesLayout) textAfter(i int) bool {
	return i+1 < len(n.lines) && !n.gap[i+1] && !isStructural(n.lines[i+1])
}

// endsParagraph: nothing but a gap, the end, or a new item that is not itself
// a source follows line i. A wrapped line of text is never followed by a
// source line, so this is how a name at the end of a passage is told from the
// end of a wrapped line.
func (n notesLayout) endsParagraph(i int) bool {
	return i+1 >= len(n.lines) || n.gap[i+1] || (isStructural(n.lines[i+1]) && !isSourceLine(n.lines[i+1]))
}

// runOwner returns the item that the text directly above line i hangs under,
// or -1 when that text starts a paragraph (after a gap, or at the start).
func (n notesLayout) runOwner(i int) int {
	for k := i - 1; k >= 0; k-- {
		if isStructural(n.lines[k]) {
			return k
		}
		if n.gap[k] {
			return -1
		}
	}
	return -1
}

// moveAttributionsUp moves each source line found below its text (a
// reference, an author, a bare "Truth") above the lines of text that precede
// it in the same paragraph. gapBefore[i] says a paragraph gap came before
// line i; both slices are returned reordered together. docBelow says the
// outline as a whole gives its sources below the text, which settles the
// cases a line cannot settle by itself.
//
// A source line takes the text above it when
//   - that text is not already claimed by an item above it that has its text
//     under it: a reference or Truth label, or, unless docBelow, any label;
//   - and, for a reference or Truth, nothing runs on below it (or docBelow),
//     and, for an author, it ends its paragraph (see sourceAuthor).
func moveAttributionsUp(lines []string, gapBefore []bool, docBelow bool, known func(string) (string, bool)) ([]string, []bool) {
	n := notesLayout{lines, gapBefore}
	type item struct {
		s   string
		gap bool
	}
	var out, run []item // run: text lines waiting to see whether a source follows
	claims := false     // text directly under the last item belongs to that item
	flush := func() {
		out = append(out, run...)
		run = nil
	}
	for i, l := range lines {
		if gapBefore[i] {
			flush()
		}
		source := ""
		if len(run) > 0 && !(claims && !run[0].gap) {
			switch {
			case isReferenceLine(l) || isBareTruth(l):
				if docBelow || !n.textAfter(i) {
					source = l
				}
			case n.endsParagraph(i):
				ctx := authorContext{docBelow: docBelow, startsParagraph: run[0].gap}
				ctx.quotation = opensQuote(run[0].s) && closesQuote(run[len(run)-1].s)
				// "A.W. Tozer" above “a quote” is that quote's author given the
				// usual way, and what follows is not a second one.
				ctx.authorAbove = len(run) > 1 && isAuthorLine(run[0].s) && opensQuote(run[1].s)
				if name, ok := sourceAuthor(l, ctx, known); ok {
					source = name + " quote:"
				}
			}
		}
		switch {
		case source != "":
			out = append(out, item{source, run[0].gap})
			run[0].gap = false
			flush()
			claims = false
		case isStructural(l):
			flush()
			out = append(out, item{l, gapBefore[i]})
			claims = !docBelow || isForwardSource(l)
		default:
			run = append(run, item{l, gapBefore[i]})
		}
	}
	flush()
	ls := make([]string, len(out))
	gaps := make([]bool, len(out))
	for i, it := range out {
		ls[i], gaps[i] = it.s, it.gap
	}
	return ls, gaps
}

// sourceBelow reports whether the outline mostly gives its sources below the
// text. Only scripture references are counted, as they are the one thing that
// can be told apart reliably: a reference with text directly above it and none
// below has its text above; one with text below it and none above has it
// below. The rest (text on both sides, or neither) says nothing.
func sourceBelow(lines []string, gapBefore []bool) bool {
	n := notesLayout{lines, gapBefore}
	below, above := 0, 0
	for i, l := range lines {
		if !isReferenceLine(l) {
			continue
		}
		before, after := n.textBefore(i), n.textAfter(i)
		switch {
		case before && !after:
			// A reference with no text of its own, under another reference
			// that has the text above it, is not evidence of anything.
			if o := n.runOwner(i); o >= 0 && isForwardSource(lines[o]) && !n.textBefore(o) {
				continue
			}
			below++
		case !before && after:
			above++
		}
	}
	return below > above
}

// isStructural reports whether a line starts an item of the outline (a label,
// a reference or a capitals heading) rather than being running text.
func isStructural(s string) bool {
	if isLabelLine(s) {
		return true
	}
	_, ok := subHeading(s)
	return ok
}

// isReferenceLine reports whether a line is a scripture reference on its own,
// as in "Judges 21:25 NIV".
func isReferenceLine(s string) bool { return scriptureRE.MatchString(s) }

// isBareTruth reports whether a line is "Truth" and nothing else.
func isBareTruth(s string) bool {
	m := truthRE.FindStringSubmatch(s)
	return m != nil && !strings.Contains(s, ":") && m[3] == ""
}

// isSourceLine reports whether a line could be the source under a passage,
// without looking at what is around it.
func isSourceLine(s string) bool { return isReferenceLine(s) || isBareTruth(s) }

// isForwardSource reports whether a line is a source that has its text under
// it: a reference, a Truth, "Author quote:", or "Scripture:".
func isForwardSource(s string) bool {
	if _, _, ok := inlineQuote(s); ok {
		return true
	}
	return isReferenceLine(s) || truthRE.MatchString(s) || quoteRE.MatchString(s) ||
		scriptureMarkerRE.MatchString(s) || scriptureInlineRE.MatchString(s)
}

// authorContext is what sourceAuthor knows about the text above a possible
// author.
type authorContext struct {
	docBelow        bool // the outline gives its sources below the text
	quotation       bool // the text opens and closes with quote marks
	authorAbove     bool // the text is already "Author" above “a quote”
	startsParagraph bool // a gap precedes the text, so it is a paragraph of its own
}

// sourceAuthor reports whether s, at the end of a paragraph of text, is the
// name of the person quoted. Text that already has its author above it has no
// second one. Otherwise it is a name the quote-author list knows; or, after a
// quotation in quote marks, a single word ("Anonymous") or a few capitalised
// words ("Warren Wiersbe"); or, when the outline gives its sources below the
// text, a paragraph of its own ending in two to four capitalised words. On
// their own those are too like the last line of a wrapped heading.
func sourceAuthor(s string, ctx authorContext, known func(string) (string, bool)) (string, bool) {
	if ctx.authorAbove {
		return "", false
	}
	if known != nil {
		if name, ok := known(s); ok && !isLabelLine(s) {
			return name, true
		}
	}
	if ctx.quotation && (isSingleName(s) || isAuthorLine(s)) {
		return s, true
	}
	if ctx.docBelow && ctx.startsParagraph && isAuthorLine(s) {
		if w := strings.Fields(s); len(w) <= 4 && !functionWords[strings.ToLower(w[0])] {
			return s, true
		}
	}
	return "", false
}

// isSingleName matches one capitalised word with no sentence punctuation.
func isSingleName(s string) bool {
	if strings.ContainsFunc(s, unicode.IsSpace) || isLabelLine(s) {
		return false
	}
	r := []rune(s)
	if len(r) < 3 || !unicode.IsUpper(r[0]) || !strings.ContainsFunc(s, unicode.IsLower) {
		return false
	}
	for _, c := range r {
		if !unicode.IsLetter(c) && c != '.' && c != '\'' && c != '’' && c != '-' {
			return false
		}
	}
	return true
}

// closesQuote reports whether s ends with a closing quotation mark.
func closesQuote(s string) bool {
	return strings.HasSuffix(s, "”") || strings.HasSuffix(s, `"`)
}

// dateLineRE matches a line that is only a date: "20 December 2026",
// "Sunday 20 December 2026" or "December 20, 2026".
var dateLineRE = func() *regexp.Regexp {
	const day = `(?:mon|tues?|wednes?|thurs?|fri|satur?|sun)(?:day)?,?\s+`
	const month = `(?:jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\.?`
	return regexp.MustCompile(`(?i)^(?:` + day + `)?(?:\d{1,2}(?:st|nd|rd|th)?\s+` + month + `,?\s+\d{4}|` + month + `\s+\d{1,2}(?:st|nd|rd|th)?,?\s+\d{4})$`)
}()

// NoteLines returns the text of a PDF's lines for Notes, with an empty string
// wherever the PDF leaves a gap between paragraphs on a page: more than one
// and a half times the usual line spacing.
func NoteLines(lines []pdftext.Line) []string {
	if len(lines) == 0 {
		return nil
	}
	gap := lineGap(lines)
	out := make([]string, 0, len(lines))
	for i, l := range lines {
		if i > 0 && l.Page == lines[i-1].Page && lines[i-1].Y-l.Y > 1.5*gap {
			out = append(out, "")
		}
		out = append(out, l.Text())
	}
	return out
}
