package convert

import (
	"reflect"
	"strings"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/parse"
	"github.com/rivers-church/propresenter-toolkit/internal/style"
	"github.com/rivers-church/propresenter-toolkit/internal/testpdf"
)

// belowPDF is an outline that puts each reference or author under its text,
// as a Google Docs export of a slide script does: paragraphs one blank line
// apart, so the only thing telling a passage from its neighbours is the gap.
// A blank string is a gap; a page break after the third line of the second
// group splits the outline across two pages.
func belowPDF() []byte {
	groups := [][]string{
		{"POINT 1: WE GET USED TO IT"},
		{"Woe to those who are at ease in Zion, and to those who", "feel secure.", "Amos 6:1 & 3 NIV"},
		{"Habits are the shape our wants take.", "Another Writer"},
		{"PLACE 1: THE HOME"},
		{"Comfort is a fine servant and a poor master.", "Truth"},
		{"A stray note about the story"},
		{"Be alert and of sober mind.", "1 Peter 5:8 NIV"},
	}
	var page1, page2 []testpdf.Placed
	y := 60.0
	for i, g := range groups {
		for _, text := range g {
			p := testpdf.Placed{Spans: []testpdf.Span{testpdf.Regular(text)}, X: 72, Y: y, Size: 13}
			if i < 4 {
				page1 = append(page1, p)
			} else {
				page2 = append(page2, p)
			}
			y += 18
		}
		y += 18 // the blank line between paragraphs
		if i == 3 {
			y = 60
		}
	}
	return testpdf.BuildPages([][]testpdf.Placed{page1, page2})
}

func TestParseSlidesPDFWithSourcesBelowText(t *testing.T) {
	job, err := Parse(belowPDF(), style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []parse.Entry{
		{Kind: parse.KindPoint, Label: "Point 1", Text: "We get used to it"},
		{Kind: parse.KindScripture, Reference: "Amos 6:1 & 3 NIV", Verse: "Woe to those who are at ease in Zion, and to those who feel secure."},
		{Kind: parse.KindScripture, Reference: "Another Writer", Verse: "Habits are the shape our wants take."},
		{Kind: parse.KindPoint, Label: "Place 1", Text: "The home"},
		{Kind: parse.KindPoint, Label: "Truth", Text: "Comfort is a fine servant and a poor master."},
		{Kind: parse.KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert and of sober mind."},
	}
	if !reflect.DeepEqual(job.Entries, want) {
		for _, e := range job.Entries {
			t.Logf("got %+v", e)
		}
		t.Fatalf("entries differ from the expected %d", len(want))
	}
	// The stray note is reported, not swallowed into the Truth slide.
	if !reflect.DeepEqual(job.Unrecognized, []string{"A stray note about the story"}) {
		t.Errorf("unrecognized = %q", job.Unrecognized)
	}
	if w := job.Warnings(); len(w) != 1 || !strings.Contains(w[0], "A stray note about the story") {
		t.Errorf("warnings = %q", w)
	}
}

// The same outline pasted as text, with a blank line between paragraphs.
func TestParseTextSlidesWithSourcesBelowText(t *testing.T) {
	text := `POINT 1: WE GET USED TO IT

Woe to those who are at ease in Zion, and to those who
feel secure.
Amos 6:1 & 3 NIV



Habits are the shape our wants take.
Another Writer

Comfort is a fine servant and a poor master.
Truth`
	job, err := ParseText(text, style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []parse.Entry{
		{Kind: parse.KindPoint, Label: "Point 1", Text: "We get used to it"},
		{Kind: parse.KindScripture, Reference: "Amos 6:1 & 3 NIV", Verse: "Woe to those who are at ease in Zion, and to those who feel secure."},
		{Kind: parse.KindScripture, Reference: "Another Writer", Verse: "Habits are the shape our wants take."},
		{Kind: parse.KindPoint, Label: "Truth", Text: "Comfort is a fine servant and a poor master."},
	}
	if !reflect.DeepEqual(job.Entries, want) || len(job.Unrecognized) != 0 {
		t.Errorf("entries = %+v, unrecognized = %q", job.Entries, job.Unrecognized)
	}
}
