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

// minWrapColumn is the narrowest a hard-wrapped text is taken to be. If even
// the longest line is shorter, the lines were broken on purpose (a short
// sentence per line), not by an editor wrapping a paragraph, so they are kept
// as lines instead of being joined.
const minWrapColumn = 50

// TextLines splits text into lines of word runs, dropping blank lines, for
// Prompts().
func TextLines(text string) []pdftext.Line {
	var out []pdftext.Line
	for _, b := range textBlocks(text) {
		out = append(out, b...)
	}
	return out
}

// textBlocks splits text at blank lines into blocks of lines of runs.
func textBlocks(text string) [][]pdftext.Line {
	var blocks [][]pdftext.Line
	var raws []string
	flush := func() {
		if ls := textBlock(raws); len(ls) > 0 {
			blocks = append(blocks, ls)
		}
		raws = nil
	}
	for raw := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(raw) == "" {
			flush()
			continue
		}
		raws = append(raws, raw)
	}
	flush()
	return blocks
}

// textBlock turns consecutive non-blank lines into lines of runs, reading the
// **bold** markers.
//
// Markers pair up within a line. A line with one marker left over opens a span
// that continues on the next line, so bold survives a paragraph hard-wrapped
// in the middle of it. A span is never carried past the end of the block or
// past a long line (a paragraph's end, where a lone ** is more likely a typo
// than a wrapped span): that leftover marker is then ordinary text.
func textBlock(raws []string) []pdftext.Line {
	parts := make([][]string, len(raws))
	literal := make([][]bool, len(raws)) // literal[i][j]: marker j of line i is text, not a toggle
	carried := false                     // an opener from an earlier line is waiting for its closer
	var openLine, openMarker int
	for i, raw := range raws {
		parts[i] = strings.Split(raw, "**")
		markers := len(parts[i]) - 1
		literal[i] = make([]bool, markers)
		j := 0
		if carried && markers > 0 {
			carried = false
			j = 1 // the first marker closes the span carried in
		}
		for j+1 < markers {
			j += 2 // the rest pair up within the line
		}
		if j < markers {
			carried, openLine, openMarker = true, i, j // one left over opens a span
		}
		if carried && (i == len(raws)-1 || textWidth(raw) > softWrapColumn) {
			literal[openLine][openMarker] = true
			carried = false
		}
	}

	var out []pdftext.Line
	bold := false // whether the next word is inside a span
	for i := range raws {
		// Fold literal markers back into the text; what is left between
		// non-literal markers are segments that alternate bold and plain.
		var segs []string
		cur := parts[i][0]
		for j := range literal[i] {
			if literal[i][j] {
				cur += "**" + parts[i][j+1]
			} else {
				segs = append(segs, cur)
				cur = parts[i][j+1]
			}
		}
		segs = append(segs, cur)

		var runs []pdftext.Run
		space := false // whitespace seen since the last word
		for k, seg := range segs {
			segBold := bold != (k%2 == 1)
			if len(strings.TrimLeftFunc(seg, unicode.IsSpace)) < len(seg) {
				space = true
			}
			fields := strings.Fields(seg)
			for n, w := range fields {
				// A word follows a space if one came before the segment or
				// between this word and the last; "un**believ**able" has none.
				runs = append(runs, pdftext.Run{Text: w, Bold: segBold, SpaceBefore: (space || n > 0) && len(runs) > 0})
				space = false
			}
			if len(strings.TrimRightFunc(seg, unicode.IsSpace)) < len(seg) {
				space = true
			}
		}
		if len(segs)%2 == 0 {
			bold = !bold // an odd number of toggles on this line
		}
		if len(runs) == 0 {
			continue
		}
		l := pdftext.Line{Runs: runs, Size: 1}
		l.X1 = float64(utf8.RuneCountInString(l.Text()))
		out = append(out, l)
	}
	return out
}

// textWidth is the width of a line in characters, ignoring bold markers and
// runs of spaces, as it will be once it is split into words.
func textWidth(raw string) int {
	return utf8.RuneCountInString(strings.Join(strings.Fields(strings.ReplaceAll(raw, "**", "")), " "))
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
//     centred heading, ALL CAPS lines, short sentences one to a line) keep
//     their line breaks.
func FreeformText(text string, opt FreeformOptions) []PromptSlide {
	if opt.MaxLines <= 0 {
		opt.MaxLines = DefaultMaxLines
	}
	var blocks [][]pdftext.Line
	column := 0.0
	for _, tb := range textBlocks(text) {
		var cur []pdftext.Line
		flush := func() {
			if len(cur) > 0 {
				blocks = append(blocks, cur)
				cur = nil
			}
		}
		for _, l := range tb {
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
	}
	if len(blocks) == 0 {
		return nil
	}
	isFlowing := func(b []pdftext.Line) bool {
		if len(b) == 1 {
			// A lone line is a paragraph: flow it, so a long one is cut at
			// sentence ends rather than mid-sentence. One that fits comes out
			// the same either way.
			return true
		}
		return column >= minWrapColumn && flowing(b, column)
	}
	return slidesFromBlocks(blocks, 1, isFlowing, opt)
}
