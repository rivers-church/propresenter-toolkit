package convert

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/style"
	"github.com/rivers-church/propresenter-toolkit/internal/testpdf"
)

func TestNormalizeText(t *testing.T) {
	ok := []struct{ name, in, want string }{
		{"plain", "one\ntwo", "one\ntwo"},
		{"utf8 bom", "\xef\xbb\xbfTitle: Hi", "Title: Hi"},
		{"windows line endings", "a\r\nb\r\n", "a\nb\n"},
		{"old mac line endings", "a\rb", "a\nb"},
		// Word and Google Docs use these in place of a space; the Notes
		// parser's \s doesn't match them, so they have to become spaces.
		{"non-breaking space", "John\u00a03:16", "John 3:16"},
		{"narrow no-break space", "John\u202f3:16", "John 3:16"},
		{"tab", "a\tb", "a b"},
		{"control characters dropped", "a\x00b\x07c", "abc"},
		{"curly quotes kept", "“Hi”", "“Hi”"},
		// Google Docs puts a vertical tab in the clipboard for Shift+Enter;
		// treated as a space it would glue two lines into one.
		{"vertical tab is a line break", "a\vb", "a\nb"},
		{"form feed is a line break", "a\fb", "a\nb"},
		{"line separator is a line break", "a\u2028b", "a\nb"},
		{"paragraph separator is a line break", "a\u2029b", "a\nb"},
		{"zero-width space dropped", "a\u200bb", "ab"},
		{"soft hyphen dropped", "co\u00adoperate", "cooperate"},
		{"word joiner and stray BOM dropped", "a\u2060b\ufeffc", "abc"},
	}
	for _, c := range ok {
		got, err := NormalizeText([]byte(c.in))
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}

	for _, c := range []struct{ name, in, wantErr string }{
		{"utf-16 LE", "\xff\xfeT\x00i\x00", "UTF-16"},
		{"utf-16 BE", "\xfe\xff\x00T\x00i", "UTF-16"},
		// 0x92 is a curly apostrophe in Windows-1252 and invalid UTF-8.
		{"windows-1252", "It\x92s", "UTF-8"},
		{"too long", strings.Repeat("a", MaxTextBytes+1), "too long"},
	} {
		if _, err := NormalizeText([]byte(c.in)); err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: err = %v, want one mentioning %q", c.name, err, c.wantErr)
		}
	}
	for _, in := range []string{"", "  \n\t\r\n", "\ufeff", "\u00a0\u00a0"} {
		if _, err := NormalizeText([]byte(in)); !errors.Is(err, ErrNoText) {
			t.Errorf("%q: err = %v, want ErrNoText", in, err)
		}
	}
}

const outline = `Title: The journey is too much for you
POINT 1: Word before wonders
Ephesians 2:1-10 (NIV)
For it is by grace you have been saved, through faith.
Back to Point 1 when I say: "Faith comes by hearing"
Back to Title when I say: "Go in peace"`

// Pasting an outline must give exactly the entries the same outline in a PDF
// gives, so the two inputs can't drift apart. (Straight quotes: the test PDF
// writer can't encode curly ones.)
func TestParseTextSlidesMatchesPDF(t *testing.T) {
	var lines []testpdf.Line
	for _, l := range strings.Split(outline, "\n") {
		lines = append(lines, testpdf.Line{testpdf.Regular(l)})
	}
	fromPDF, err := Parse(testpdf.Build(lines), style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	fromText, err := ParseText(outline, style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(fromText.Entries) < 5 {
		t.Fatalf("only %d entries parsed: %+v", len(fromText.Entries), fromText.Entries)
	}
	if !reflect.DeepEqual(fromText.Entries, fromPDF.Entries) {
		t.Errorf("text entries differ from PDF entries:\n text %+v\n  pdf %+v", fromText.Entries, fromPDF.Entries)
	}
	if !fromText.FromText {
		t.Error("FromText not set")
	}
}

// Blank lines between outline items (common in pasted text, never present in
// PDF lines) must not change what is read. (NotesWith already skips them; this
// pins that the text path keeps it so.)
func TestParseTextSlidesIgnoresBlankLines(t *testing.T) {
	spaced := strings.ReplaceAll(outline, "\n", "\n\n")
	a, err := ParseText(outline, style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseText(spaced, style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Entries, b.Entries) {
		t.Errorf("blank lines changed the result:\n tight  %+v\n spaced %+v", a.Entries, b.Entries)
	}
}

func TestParseTextSlidesNeedsLabels(t *testing.T) {
	if _, err := ParseText("just some words\nwith no labels", style.KindSlides, Options{}); err == nil ||
		!strings.Contains(err.Error(), "labels") {
		t.Errorf("err = %v, want a no-labels error", err)
	}
}

func TestParseTextPromptsSlideMarkers(t *testing.T) {
	st := messageStyle(t)
	text := "Sermon notes\n\nSLIDE 1:\nGod is **good**\nSLIDE 2:\nAll the time\n"
	job, err := ParseText(text, style.KindPrompts, Options{Style: st})
	if err != nil {
		t.Fatal(err)
	}
	if job.Freeform || job.PDFColors() || !job.FromText || len(job.Prompts) != 2 {
		t.Fatalf("freeform=%v pdfColors=%v fromText=%v slides=%d", job.Freeform, job.PDFColors(), job.FromText, len(job.Prompts))
	}
	// Even when the form says "the PDF's colours", text has none to keep.
	job2, err := ParseText(text, style.KindPrompts, Options{Style: st, Colors: ColorsPDF})
	if err != nil {
		t.Fatal(err)
	}
	if job2.PDFColors() {
		t.Error("a text job asked to use PDF colours")
	}
	job.Name = "Notes"
	data, _, err := job.Build(st)
	if err != nil {
		t.Fatal(err)
	}
	// The style's regular colour is \cf1 and its emphasis colour \cf2: only
	// the bold word should be drawn in the second.
	s := rtfOf(t, data, 0)
	if !strings.Contains(s, `\cf2 good`) || strings.Contains(s, `\cf2 God`) {
		t.Errorf("**good** should be highlighted and nothing else: %s", s)
	}
	if strings.Contains(s, "**") {
		t.Errorf("bold markers leaked into the slide: %s", s)
	}
}

func TestParseTextPromptsFreeform(t *testing.T) {
	st := messageStyle(t)
	text := "He is the God of process.\n\n" +
		"Daniel 6:3 Then this Daniel became distinguished above all the other high officials and satraps, " +
		"because an excellent spirit was in him.\n"
	job, err := ParseText(text, style.KindPrompts, Options{Style: st})
	if err != nil {
		t.Fatal(err)
	}
	if !job.Freeform || !job.FromText || len(job.Prompts) != 2 {
		t.Fatalf("freeform=%v fromText=%v slides=%d", job.Freeform, job.FromText, len(job.Prompts))
	}
	rows := job.Rows()
	if rows[0].Text != "He is the God of process." || !strings.HasPrefix(rows[1].Text, "Daniel 6:3 Then") {
		t.Errorf("rows = %+v", rows)
	}
	w := job.Warnings()
	if len(w) != 1 || !strings.Contains(w[0], "your paragraphs") || strings.Contains(w[0], "PDF") {
		t.Errorf("warnings = %v, want one about the user's paragraphs, not a PDF", w)
	}
	job.Name = "Free"
	if _, _, err := job.Build(st); err != nil {
		t.Fatal(err)
	}
}

// The max-lines setting reaches the splitter: a lower limit gives more slides.
func TestParseTextPromptsRespectsMaxLines(t *testing.T) {
	var sentences []string
	for range 20 {
		sentences = append(sentences, "This is one more sentence in a long paragraph of the message.")
	}
	text := strings.Join(sentences, " ")
	loose, err := ParseText(text, style.KindPrompts, Options{MaxLines: 10})
	if err != nil {
		t.Fatal(err)
	}
	tight, err := ParseText(text, style.KindPrompts, Options{MaxLines: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(tight.Prompts) <= len(loose.Prompts) {
		t.Errorf("max 3 lines gave %d slides, max 10 gave %d", len(tight.Prompts), len(loose.Prompts))
	}
}

func TestParseTextErrors(t *testing.T) {
	for _, in := range []string{"", "  \n \n"} {
		for _, mode := range []style.Kind{style.KindPrompts, style.KindSlides} {
			if _, err := ParseText(in, mode, Options{}); !errors.Is(err, ErrNoText) {
				t.Errorf("%q in %s mode: err = %v, want ErrNoText", in, mode, err)
			}
		}
	}
	if _, err := ParseText("hello", "bogus", Options{}); err == nil {
		t.Error("unknown mode accepted")
	}
}

// A paragraph break holding only an invisible character is still a blank
// line, so it doesn't become a slide of its own.
func TestInvisibleCharactersDoNotMakeSlides(t *testing.T) {
	text, err := NormalizeText([]byte("First paragraph.\n\n\u200b\n\nSecond paragraph.\u2029\u2029Third one."))
	if err != nil {
		t.Fatal(err)
	}
	job, err := ParseText(text, style.KindPrompts, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range job.Rows() {
		got = append(got, r.Text)
	}
	want := []string{"First paragraph.", "Second paragraph.", "Third one."}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("slides = %q, want %q", got, want)
	}
}

// ** means nothing in an outline, but must not stop a label being a label,
// nor leak into the slide text.
func TestParseTextSlidesIgnoresBold(t *testing.T) {
	job, err := ParseText("**Title:** Hello world\n**POINT 1:** Be **bold**\n", style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	rows := job.Rows()
	if len(rows) != 2 || rows[0].Kind != "Title" || rows[0].Text != "Hello world" || rows[1].Text != "Be bold" {
		t.Errorf("rows = %+v", rows)
	}
	if len(job.Unrecognized) != 0 {
		t.Errorf("unrecognized = %q", job.Unrecognized)
	}
}

// A real outline typed with scripture (reference line, then the quoted verse)
// and each point as "Point N" on one line and its text on the next. Every
// point must be a slide of its own, in order, and none may end up inside the
// verse before it.
func TestParseTextOutlineWithPointsOnTheirOwnLines(t *testing.T) {
	raw, err := os.ReadFile("testdata/hope-outline.txt")
	if err != nil {
		t.Fatal(err)
	}
	text, err := NormalizeText(raw)
	if err != nil {
		t.Fatal(err)
	}
	job, err := ParseText(text, style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, r := range job.Rows() {
		kinds = append(kinds, r.Kind)
		if r.Kind == "Scripture" && (strings.Contains(r.Text, "Point ") || strings.Contains(r.Text, "Because Jesus died")) {
			t.Errorf("a point leaked into a scripture slide: %q", r.Text)
		}
	}
	want := []string{"Scripture", "Scripture", "Scripture", "Scripture", "Scripture", "Point 1",
		"Scripture", "Point 2", "Point 3", "Scripture", "Scripture"}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("slide kinds = %q\n want %q", kinds, want)
	}
	if rows := job.Rows(); len(rows) == len(want) && rows[5].Text != "Because Jesus died and rose, we will too." {
		t.Errorf("Point 1 text = %q", rows[5].Text)
	}
	if len(job.Unrecognized) != 0 {
		t.Errorf("unrecognized = %q", job.Unrecognized)
	}
}
