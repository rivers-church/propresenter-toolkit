package parse

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
)

// Plain-text input has no layout to read, so these helpers build the same
// shapes the PDF path produces (lines of word runs) from the text alone.
// That lets Prompts() and the free-form slide splitter be shared unchanged.
//
// The one piece of markup is **bold**, which becomes a bold run (drawn in
// the style's highlight colour, like bold words in a PDF script). A ** with
// no partner is ordinary text.

// softWrapColumn is the line length, in characters, above which a line is
// taken to be a whole paragraph that the editor wrapped on screen. Text
// hard-wrapped by a plain-text editor stays under about this; a paragraph
// pasted from Word or Google Docs is one long line.
const softWrapColumn = 100

// TextLines splits text into lines of word runs, dropping blank lines, for
// Prompts().
func TextLines(text string) []pdftext.Line {
	var out []pdftext.Line
	for raw := range strings.SplitSeq(text, "\n") {
		if l, ok := textLine(raw); ok {
			out = append(out, l)
		}
	}
	return out
}

// textLine is one line of text as runs, with its width in characters as
// X1 (so the "does this block run the full width" test used for PDFs works
// on text). ok is false for a blank line.
func textLine(raw string) (pdftext.Line, bool) {
	parts := strings.Split(raw, "**")
	if len(parts)%2 == 0 {
		// An odd number of ** markers: the last has no partner, so it is
		// literal text rather than a bold toggle.
		last := len(parts) - 1
		parts[last-1] += "**" + parts[last]
		parts = parts[:last]
	}
	var runs []pdftext.Run
	space := false // whitespace seen since the last word
	for i, part := range parts {
		bold := i%2 == 1
		if len(strings.TrimLeftFunc(part, unicode.IsSpace)) < len(part) {
			space = true
		}
		fields := strings.Fields(part)
		for j, w := range fields {
			// A word follows a space if one came before the part or between
			// this word and the last; "un**believ**able" has none at all.
			runs = append(runs, pdftext.Run{Text: w, Bold: bold, SpaceBefore: (space || j > 0) && len(runs) > 0})
			space = false
		}
		if len(strings.TrimRightFunc(part, unicode.IsSpace)) < len(part) {
			space = true
		}
	}
	if len(runs) == 0 {
		return pdftext.Line{}, false
	}
	l := pdftext.Line{Runs: runs, Size: 1}
	l.X1 = float64(utf8.RuneCountInString(l.Text()))
	return l, true
}

// FreeformText turns text with no "SLIDE N:" markers into slides, much as
// Freeform does for a PDF:
//
//   - blank lines separate blocks, and each block starts a new slide;
//   - a line over softWrapColumn characters is a paragraph on its own (text
//     pasted from Word or Google Docs has no blank line between paragraphs),
//     so it ends its block and is split at sentence ends if it is too long;
//   - a block of shorter lines that run close to the same width was wrapped
//     by an editor, so it is joined into one paragraph; other blocks (a
//     centred heading, ALL CAPS lines, a list) keep their line breaks.
func FreeformText(text string, opt FreeformOptions) []PromptSlide {
	if opt.MaxLines <= 0 {
		opt.MaxLines = DefaultMaxLines
	}
	var blocks [][]pdftext.Line
	var cur []pdftext.Line
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, cur)
			cur = nil
		}
	}
	column := 0.0
	for raw := range strings.SplitSeq(text, "\n") {
		l, ok := textLine(raw)
		if !ok {
			flush()
			continue
		}
		if l.X1 > softWrapColumn {
			flush()
			blocks = append(blocks, []pdftext.Line{l})
			continue
		}
		// Only editor-wrapped lines set the width a "full" line is judged
		// against, so a long pasted paragraph elsewhere doesn't make
		// every hard-wrapped block look ragged.
		column = max(column, l.X1)
		cur = append(cur, l)
	}
	flush()
	if len(blocks) == 0 {
		return nil
	}
	isFlowing := func(b []pdftext.Line) bool {
		if len(b) == 1 {
			// A lone line is either a whole paragraph (flow it, so a long
			// one is cut at sentence ends rather than mid-sentence) or a
			// heading in capitals (keep it as it is).
			return hasLower(b[0].Text())
		}
		return flowing(b, column)
	}
	return slidesFromBlocks(blocks, 1, isFlowing, opt)
}

func hasLower(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}
