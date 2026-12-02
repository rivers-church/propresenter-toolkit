package parse

import (
	"reflect"
	"strings"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
)

// boldWords lists the bold runs of a line, to check where ** markers landed.
func boldWords(l pdftext.Line) []string {
	var out []string
	for _, r := range l.Runs {
		if r.Bold {
			out = append(out, r.Text)
		}
	}
	return out
}

func TestTextLinesBold(t *testing.T) {
	cases := []struct {
		in       string
		wantText string
		wantBold []string
	}{
		{"plain words here", "plain words here", nil},
		{"say **grace** today", "say grace today", []string{"grace"}},
		{"**two words** bold", "two words bold", []string{"two", "words"}},
		{"un**believ**able", "unbelievable", []string{"believ"}},
		// An unmatched ** is literal, not a toggle that bolds the rest.
		{"cost is 2**8 here", "cost is 2**8 here", nil},
		{"**bold** and a stray ** one", "bold and a stray ** one", []string{"bold"}},
		{"  spaced   out  ", "spaced out", nil},
		// Non-breaking spaces from Word separate words like any space.
		{"Ephesians\u00a02:1", "Ephesians 2:1", nil},
	}
	for _, c := range cases {
		lines := TextLines(c.in)
		if len(lines) != 1 {
			t.Fatalf("%q: got %d lines, want 1", c.in, len(lines))
		}
		if got := lines[0].Text(); got != c.wantText {
			t.Errorf("%q: text = %q, want %q", c.in, got, c.wantText)
		}
		if got := boldWords(lines[0]); !reflect.DeepEqual(got, c.wantBold) {
			t.Errorf("%q: bold = %q, want %q", c.in, got, c.wantBold)
		}
	}
}

func TestTextLinesDropsBlankLines(t *testing.T) {
	lines := TextLines("one\n\n   \n**\ntwo\n")
	// "**" alone is an unmatched marker: literal text, so it is a line.
	var got []string
	for _, l := range lines {
		got = append(got, l.Text())
	}
	if want := []string{"one", "**", "two"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// SLIDE-marker scripts typed or pasted as text split exactly as PDF ones do,
// including a marker that is itself written in bold.
func TestPromptsFromText(t *testing.T) {
	text := "Sermon title\n" +
		"**SLIDE 1:** Welcome to **Rivers**\n" +
		"\n" +
		"SLIDE 2:\n" +
		"God is good\n" +
		"all the time\n" +
		"SLIDE 3\n" +
		"Last one\n"
	got := slideTexts(Prompts(TextLines(text), DefaultSlideMarker))
	want := []string{"Welcome to Rivers", "God is good / all the time", "Last one"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	first := Prompts(TextLines(text), DefaultSlideMarker)[0]
	if b := boldWords(pdftext.Line{Runs: first[0]}); !reflect.DeepEqual(b, []string{"Rivers"}) {
		t.Errorf("bold in first slide = %q, want [Rivers]", b)
	}
}

func TestFreeformTextParagraphsBecomeSlides(t *testing.T) {
	text := "First idea, in a few words.\n" +
		"\n\n" +
		"Second idea over\ntwo short lines\n" +
		"\n" +
		"Third idea."
	got := slideTexts(FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 7}))
	// The two-line block has lines of different widths, so it keeps its break.
	want := []string{"First idea, in a few words.", "Second idea over / two short lines", "Third idea."}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Word and Google Docs separate paragraphs with a single newline, no blank
// line; each long line must still become its own slide.
func TestFreeformTextPastedParagraphsOnePerLine(t *testing.T) {
	p1 := "Grace is not a reward for people who got it right, it is the gift of a God who loves us before we deserve it."
	p2 := "So we come with open hands and we leave with full hearts, ready to give away what was freely given to us."
	// A roomy limit, so both paragraphs would fit on one slide if they were
	// wrongly treated as a single wrapped paragraph.
	got := slideTexts(FreeformText(p1+"\n"+p2+"\n", FreeformOptions{Box: testBox, MaxLines: 20}))
	want := []string{p1, p2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A long paragraph is cut at sentence ends, never mid-sentence, and no slide
// is over the soft line limit.
func TestFreeformTextLongParagraphSplitsAtSentences(t *testing.T) {
	var sentences []string
	for i := range 12 {
		sentences = append(sentences, "This is sentence number "+string(rune('a'+i))+" of the long paragraph.")
	}
	text := strings.Join(sentences, " ")
	opt := FreeformOptions{Box: testBox, MaxLines: 4}
	slides := FreeformText(text, opt)
	if len(slides) < 2 {
		t.Fatalf("got %d slides, want the paragraph split", len(slides))
	}
	var rejoined []string
	for i, s := range slides {
		if n := measureLines(s, opt.Box); n > opt.MaxLines {
			t.Errorf("slide %d is %d lines, limit %d", i, n, opt.MaxLines)
		}
		tx := s.Text()
		if !strings.HasSuffix(tx, ".") {
			t.Errorf("slide %d ends mid-sentence: %q", i, tx)
		}
		rejoined = append(rejoined, tx)
	}
	if got := strings.Join(rejoined, " "); got != text {
		t.Errorf("text was changed by splitting:\n got %q\nwant %q", got, text)
	}
}

// A paragraph hard-wrapped by a plain-text editor at ~60 columns is joined
// back into one flowing paragraph.
func TestFreeformTextJoinsHardWrappedParagraph(t *testing.T) {
	text := "Then this Daniel became distinguished above all the other\n" +
		"high officials and satraps, because an excellent spirit was\n" +
		"in him. And the king planned to set him over the whole\n" +
		"kingdom.\n"
	got := slideTexts(FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 7}))
	want := []string{"Then this Daniel became distinguished above all the other high officials and satraps, " +
		"because an excellent spirit was in him. And the king planned to set him over the whole kingdom."}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A long pasted paragraph elsewhere in the text must not stop a hard-wrapped
// block from being joined (the full-width test uses only editor-wrapped lines).
func TestFreeformTextColumnIgnoresLongParagraphs(t *testing.T) {
	long := strings.Repeat("A very long pasted paragraph with many many words in it. ", 4)
	text := long + "\n\n" +
		"Then this Daniel became distinguished above all the other\n" +
		"high officials and satraps, because an excellent spirit was\n" +
		"in him. And the king planned to set him over the whole\n" +
		"kingdom.\n"
	slides := slideTexts(FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 12}))
	last := slides[len(slides)-1]
	if strings.Contains(last, " / ") {
		t.Errorf("hard-wrapped block kept its line breaks: %q", last)
	}
}

// Short deliberate lines (headings in capitals, a centred title) keep their
// line breaks rather than being run together.
func TestFreeformTextKeepsHeadingLines(t *testing.T) {
	text := "THERE'S NO EXIT\nLION'S DENS DON'T HAVE EXITS\n"
	got := slideTexts(FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 7}))
	want := []string{"THERE'S NO EXIT / LION'S DENS DON'T HAVE EXITS"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFreeformTextEmpty(t *testing.T) {
	for _, in := range []string{"", "\n\n", "   \n\t\n"} {
		if got := FreeformText(in, FreeformOptions{Box: testBox}); len(got) != 0 {
			t.Errorf("%q: got %d slides, want none", in, len(got))
		}
	}
}

// slideBold lists the bold words of a slide.
func slideBold(s PromptSlide) []string {
	var out []string
	for _, l := range s {
		out = append(out, boldWords(pdftext.Line{Runs: l})...)
	}
	return out
}

// An editor that hard-wraps a paragraph can break a **bold** span across the
// line break; the span must survive, and no asterisks reach the slide.
func TestTextBoldAcrossHardWrap(t *testing.T) {
	text := "Grace is **not something we could ever hope to earn by\n" +
		"our own effort** but a gift we receive from the hand of a\n" +
		"loving God who delights in giving good things to us.\n"
	slides := FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 12})
	if len(slides) != 1 {
		t.Fatalf("got %d slides, want the wrapped paragraph joined: %q", len(slides), slideTexts(slides))
	}
	if strings.Contains(slides[0].Text(), "*") {
		t.Errorf("asterisks reached the slide: %q", slides[0].Text())
	}
	want := strings.Fields("not something we could ever hope to earn by our own effort")
	if got := slideBold(slides[0]); !reflect.DeepEqual(got, want) {
		t.Errorf("bold = %q, want %q", got, want)
	}
}

func TestTextBoldSpanOverSeveralLines(t *testing.T) {
	lines := TextLines("start **bold\nstill bold\nend** done\n")
	var got []string
	for _, l := range lines {
		got = append(got, l.Text()+"|"+strings.Join(boldWords(l), ","))
	}
	want := []string{"start bold|bold", "still bold|still,bold", "end done|end"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// One line can close a span and open the next.
func TestTextBoldCloseAndReopen(t *testing.T) {
	lines := TextLines("a **b\nc** d **e\nf** g\n")
	var got [][]string
	for _, l := range lines {
		got = append(got, boldWords(l))
	}
	want := [][]string{{"b"}, {"c", "e"}, {"f"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("bold per line = %q, want %q", got, want)
	}
}

// A ** that is never closed is text, not a span that swallows what follows:
// at the end of a block, and at the end of a long line (a whole paragraph,
// where it's far more likely a typo than a wrapped span).
func TestTextBoldUnclosedIsLiteral(t *testing.T) {
	end := TextLines("a **b c\nd e\n")
	if got := end[0].Text(); got != "a **b c" || len(boldWords(end[0])) != 0 || len(boldWords(end[1])) != 0 {
		t.Errorf("unclosed at block end: %q bold %q / %q", got, boldWords(end[0]), boldWords(end[1]))
	}

	long := strings.Repeat("A long pasted paragraph with plenty of words in it. ", 3) + "and a stray **marker"
	lines := TextLines(long + "\nA second **fine** paragraph.\n")
	if !strings.HasSuffix(lines[0].Text(), "**marker") || len(boldWords(lines[0])) != 0 {
		t.Errorf("stray ** at the end of a long line: %q bold %q", lines[0].Text(), boldWords(lines[0]))
	}
	if got := boldWords(lines[1]); !reflect.DeepEqual(got, []string{"fine"}) {
		t.Errorf("the stray ** spread to the next paragraph: bold = %q", got)
	}
}

func TestPromptsBoldAcrossLines(t *testing.T) {
	slides := Prompts(TextLines("SLIDE 1:\nGod is **very\ngood** to us\n"), DefaultSlideMarker)
	if len(slides) != 1 {
		t.Fatalf("got %d slides", len(slides))
	}
	if got := slideBold(slides[0]); !reflect.DeepEqual(got, []string{"very", "good"}) {
		t.Errorf("bold = %q, want [very good]", got)
	}
}

// Short sentences one to a line, from Word or typed that way, were not wrapped
// by an editor, however alike their widths: they must not be run together.
func TestFreeformTextShortLinesStayLines(t *testing.T) {
	text := "Good morning church!\nToday we continue in Daniel.\nTurn with me to Daniel 6.\n" +
		"Daniel was a man of prayer.\nHe prayed three times a day.\n"
	got := strings.Join(slideTexts(FreeformText(text, FreeformOptions{Box: testBox, MaxLines: 20})), " | ")
	want := "Good morning church! / Today we continue in Daniel. / Turn with me to Daniel 6. / " +
		"Daniel was a man of prayer. / He prayed three times a day."
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
