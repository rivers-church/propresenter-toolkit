package convert

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivers-church/propresenter-toolkit/internal/parse"
	"github.com/rivers-church/propresenter-toolkit/internal/style"
)

// MaxTextBytes is the largest message accepted as text. A sermon is a few
// tens of kilobytes; this only stops someone pasting a book.
const MaxTextBytes = 1 << 20

// ErrNoText means the input held nothing but whitespace.
var ErrNoText = errors.New("there's no text to convert - paste some or choose a file")

// NormalizeText prepares typed, pasted or uploaded bytes for ParseText: it
// strips a UTF-8 byte-order mark, makes every line ending "\n" (including the
// vertical tab Google Docs uses for a soft line break, and U+2028/U+2029),
// turns the odd spaces Word and Google Docs use (non-breaking, narrow,
// ideographic) into ordinary ones, and drops control characters and the
// invisible ones (zero-width space, soft hyphen, word joiner) that would
// otherwise make a "blank" line look like text.
//
// It does not guess at other encodings. A file saved as UTF-16 or Windows-1252
// would come out as garbage that looks plausible, so it is refused with a
// message saying how to save it instead.
func NormalizeText(b []byte) (string, error) {
	if len(b) > MaxTextBytes {
		return "", fmt.Errorf("that text is too long (over %d KB)", MaxTextBytes>>10)
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if len(b) >= 2 && (b[0] == 0xFF && b[1] == 0xFE || b[0] == 0xFE && b[1] == 0xFF) {
		return "", errors.New("that file is saved as UTF-16 - save it as UTF-8 text and try again")
	}
	if !utf8.Valid(b) {
		return "", errors.New("that file isn't UTF-8 text - save it as UTF-8 and try again")
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n', r == '\v', r == '\f', r == '\u0085', r == '\u2028', r == '\u2029':
			return '\n'
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), r == '\u200b', r == '\u2060', r == '\ufeff', r == '\u00ad':
			return -1
		}
		return r
	}, s)
	if strings.TrimSpace(s) == "" {
		return "", ErrNoText
	}
	return s, nil
}

// ParseText reads a message given as text, in the same two modes as Parse.
//
// Slides expects the labelled outline (Title:, POINT N:, scripture, Back
// to ...); any ** around words is ignored. Prompts expects "SLIDE N:" sections, or else plain paragraphs,
// which are split as free-form notes are. In Prompts, **bold** words are
// drawn in the style's highlight colour; text has no colours of its own, so
// the style's colours are always used.
func ParseText(text string, mode style.Kind, opt Options) (*Job, error) {
	if strings.TrimSpace(text) == "" {
		return nil, ErrNoText
	}
	switch mode {
	case style.KindPrompts:
		job := newPromptsJob(opt)
		job.FromText = true
		job.Colors = ColorsStyle
		job.Prompts = parse.Prompts(parse.TextLines(text), parse.DefaultSlideMarker)
		if len(job.Prompts) == 0 {
			job.Freeform = true
			job.Prompts = parse.FreeformText(text, freeformOptions(job, opt))
		}
		if len(job.Prompts) == 0 {
			return nil, ErrNoText
		}
		return job, nil
	case style.KindSlides:
		var lines []string
		for l := range strings.SplitSeq(text, "\n") {
			// Bold means nothing in an outline (it has no highlighted words),
			// but a label typed as **Title:** must still be read as a label.
			l = strings.TrimSpace(strings.ReplaceAll(l, "**", ""))
			// A blank line is a paragraph gap, which Notes may need; one is
			// enough, however many there are.
			if l != "" || (len(lines) > 0 && lines[len(lines)-1] != "") {
				lines = append(lines, l)
			}
		}
		entries, unrec := parse.NotesWith(lines, opt.Authors)
		if len(entries) == 0 {
			return nil, fmt.Errorf("no Title:/POINT N:/scripture labels found - is this an outline?")
		}
		parse.SentenceCaseEntries(entries)
		return &Job{Mode: mode, FromText: true, Entries: entries, Unrecognized: unrec}, nil
	}
	return nil, fmt.Errorf("unknown mode %q", mode)
}
