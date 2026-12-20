package parse

import (
	"reflect"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
)

// An outline that gives each source under its text (a Google Docs export
// where the reference is the last line of the paragraph, as it would sit on
// the slide). The empty strings are the paragraph gaps the PDF reader finds.
// Modelled on a real outline; the words are not.
func belowOutline() []string {
	return []string{
		"Title: The Cost of Comfort",
		"20 December 2026",
		"GOAL: Help people see that comfort can cost us more than",
		"obedience does.",
		"",
		"Pray",
		"",
		"Photo of a sofa - Old Pic",
		"",
		"",
		"The people lived at ease, quiet and secure, and no one",
		"troubled them. They had no dealings with anyone.",
		"Judges 18:7 & 10 NIV",
		"",
		"Everyone did as they saw fit.",
		"Judges 21:25 NIV",
		"",
		"Comfort is the quiet enemy of calling.",
		"Charles Example",
		"",
		"TITLE: THE COST OF COMFORT",
		"",
		"“Woe to those who are at ease in Zion, and to those who feel",
		"secure.”",
		"Amos 6:1 NIV",
		"1 of 2", // the page counter, between pages
		"POINT 1: WE GET USED TO IT",
		"",
		"Habits are the shape our wants take.",
		"Another Writer",
		"",
		"Be alert and of sober mind.",
		"1 Peter 5:8 NIV",
		"",
		"POINT 2: WE EXPLAIN IT AWAY",
		"",
		"We rarely rebel. We drift, and we call it wisdom.",
		"Charles Example",
		"",
		"PLACE 1: THE HOME",
		"", // the text is on the next page, so there is no gap to rely on
		"Comfort is a fine servant and a poor master.",
		"Truth",
		"",
		"PLACE 2: THE CHURCH",
		"",
		"Be strong and courageous.",
		"Joshua 1:9 NIV",
		"",
		"“Safety first is the slogan of those who have",
		"nothing worth dying for.”",
		"Unknown",
		"",
		"SOLUTION 1: STAY CLOSE TO GOD",
		"",
		"Walk by the Spirit.",
		"Galatians 5:16 NIV",
		"",
		"SOLUTION 2: BE UNCOMFORTABLE",
		"",
		"ALTAR CALL",
	}
}

func TestNotesSourceBelowText(t *testing.T) {
	entries, unrec := Notes(belowOutline())

	wantUnrec := []string{"Pray", "Photo of a sofa - Old Pic"}
	if !reflect.DeepEqual(unrec, wantUnrec) {
		t.Errorf("unrecognized = %q, want %q", unrec, wantUnrec)
	}
	want := []Entry{
		// The date under the title is not part of it.
		{Kind: KindTitle, Text: "The Cost of Comfort"},
		// A paragraph gap ends a label's text, so the stray notes below the
		// goal are reported instead of being swallowed into it.
		{Kind: KindPoint, Label: "Goal", Text: "Help people see that comfort can cost us more than obedience does."},
		{Kind: KindScripture, Reference: "Judges 18:7 & 10 NIV", Verse: "The people lived at ease, quiet and secure, and no one troubled them. They had no dealings with anyone."},
		{Kind: KindScripture, Reference: "Judges 21:25 NIV", Verse: "Everyone did as they saw fit."},
		{Kind: KindScripture, Reference: "Charles Example", Verse: "Comfort is the quiet enemy of calling."},
		{Kind: KindTitle, Text: "THE COST OF COMFORT"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "“Woe to those who are at ease in Zion, and to those who feel secure.”"},
		{Kind: KindPoint, Label: "Point 1", Text: "WE GET USED TO IT"},
		{Kind: KindScripture, Reference: "Another Writer", Verse: "Habits are the shape our wants take."},
		{Kind: KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert and of sober mind."},
		{Kind: KindPoint, Label: "Point 2", Text: "WE EXPLAIN IT AWAY"},
		{Kind: KindScripture, Reference: "Charles Example", Verse: "We rarely rebel. We drift, and we call it wisdom."},
		{Kind: KindPoint, Label: "Place 1", Text: "THE HOME"},
		{Kind: KindPoint, Label: "Truth", Text: "Comfort is a fine servant and a poor master."},
		{Kind: KindPoint, Label: "Place 2", Text: "THE CHURCH"},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong and courageous."},
		// A single name is an author when it closes a quotation.
		{Kind: KindScripture, Reference: "Unknown", Verse: "“Safety first is the slogan of those who have nothing worth dying for.”"},
		{Kind: KindPoint, Label: "Solution 1", Text: "STAY CLOSE TO GOD"},
		{Kind: KindScripture, Reference: "Galatians 5:16 NIV", Verse: "Walk by the Spirit."},
		{Kind: KindPoint, Label: "Solution 2", Text: "BE UNCOMFORTABLE"},
		// "ALTAR CALL" at the end is the pastor's cue, not a slide.
	}
	if len(entries) != len(want) {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Fatalf("got %d entries, want %d", len(entries), len(want))
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d = %+v\n     want %+v", i, entries[i], want[i])
		}
	}
}

// The same outline typed with the reference on top, as every earlier outline
// was, must read as it always did; gaps between its paragraphs change nothing.
func TestNotesSourceAboveTextIsUnchangedByGaps(t *testing.T) {
	tight := []string{
		"Title: The Cost of Comfort",
		"POINT 1: WE GET USED TO IT",
		"Amos 6:1 NIV",
		"Woe to those who are at ease in Zion,",
		"and to those who feel secure.",
		"Charles Example quote:",
		"“Comfort is the quiet enemy of calling.”",
		"Truth",
		"Comfort is a fine servant and a poor master.",
		"Joshua 1:9 NIV",
		"Be strong and courageous.",
		"POINT 2: WE EXPLAIN IT AWAY",
	}
	var spaced []string
	for _, l := range tight {
		spaced = append(spaced, l, "")
	}
	a, ua := Notes(tight)
	b, ub := Notes(spaced)
	want := []Entry{
		{Kind: KindTitle, Text: "The Cost of Comfort"},
		{Kind: KindPoint, Label: "Point 1", Text: "WE GET USED TO IT"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those who are at ease in Zion, and to those who feel secure."},
		{Kind: KindScripture, Reference: "Charles Example", Verse: "“Comfort is the quiet enemy of calling.”"},
		{Kind: KindPoint, Label: "Truth", Text: "Comfort is a fine servant and a poor master."},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong and courageous."},
		{Kind: KindPoint, Label: "Point 2", Text: "WE EXPLAIN IT AWAY"},
	}
	if !reflect.DeepEqual(a, want) || len(ua) != 0 {
		t.Errorf("tight: entries %+v, unrecognized %q", a, ua)
	}
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(ua, ub) {
		t.Errorf("gaps changed the result:\n tight  %+v\n spaced %+v", a, b)
	}
}

// A few capitalised words ending a paragraph are only a quote's author when
// the outline gives its sources below the text, or the text is a quotation in
// quote marks. Otherwise it is a pastor's note that wraps, as it always was.
func TestNotesCapitalisedLastLineIsNotAnAuthorWhenSourcesComeFirst(t *testing.T) {
	entries, unrec := Notes([]string{
		"POINT 1: ONE",
		"Amos 6:1 NIV",
		"Woe to those who are at ease.",
		"",
		"Pastor note that wraps and",
		"Ends In Capitals",
		"",
		"Joshua 1:9 NIV",
		"Be strong.",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "ONE"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those who are at ease. Pastor note that wraps and Ends In Capitals"},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong."},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		t.Errorf("entries = %+v, unrecognized = %q", entries, unrec)
	}
}

// A body that ends in a title-case phrase must not be taken for the quote's
// author when the real source follows it.
func TestNotesWrappedTitleCaseLineBeforeReference(t *testing.T) {
	entries, unrec := Notes([]string{
		"POINT 1: WE GET USED TO IT",
		"",
		"Woe to those who are at ease in Zion and trust in the",
		"Holy Mountain",
		"Amos 6:1 NIV",
		"",
		"Be alert.",
		"1 Peter 5:8 NIV",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "WE GET USED TO IT"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those who are at ease in Zion and trust in the Holy Mountain"},
		{Kind: KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert."},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		t.Errorf("entries = %+v, unrecognized = %q", entries, unrec)
	}
}

// A name the quote-author list knows is an author even when it is a single
// word and the quotation has no quote marks.
func TestNotesSourceBelowKnownAuthor(t *testing.T) {
	known := func(s string) (string, bool) {
		if s == "Spurgeon" {
			return "Charles Spurgeon", true
		}
		return "", false
	}
	entries, _ := NotesWith([]string{
		"POINT 1: WE GET USED TO IT",
		"",
		"Be strong.",
		"Joshua 1:9 NIV",
		"",
		"Nothing is so deadly as ease.",
		"Spurgeon",
	}, known)
	if len(entries) != 3 || entries[2] != (Entry{Kind: KindScripture, Reference: "Charles Spurgeon", Verse: "Nothing is so deadly as ease."}) {
		t.Errorf("entries = %+v", entries)
	}
}

func TestScriptureReferenceWithAmpersand(t *testing.T) {
	entries, unrec := Notes([]string{
		"Title: x",
		"Judges 2:7 & 10 NIV",
		"The people served the Lord. 10 Another generation grew up.",
		"Exodus 33:14 NIV My presence will go with you",
	})
	want := []Entry{
		{Kind: KindTitle, Text: "x"},
		{Kind: KindScripture, Reference: "Judges 2:7 & 10 NIV", Verse: "The people served the Lord. Another generation grew up."},
		{Kind: KindScripture, Reference: "Exodus 33:14 NIV", Verse: "My presence will go with you"},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		t.Errorf("entries = %+v, unrecognized = %q", entries, unrec)
	}
	if got := verseNumbers("2:7 & 10"); !reflect.DeepEqual(got, []int{7, 10}) {
		t.Errorf("verseNumbers = %v", got)
	}
}

func TestNotesDateUnderTitleAndInvisibleCharacters(t *testing.T) {
	entries, unrec := Notes([]string{
		"Title: The Cost of Comfort",
		"Sunday 20 December 2026",
		"POINT 1: THE REFORMATION",
		"31 October 1517",
		"SOLUTION 3: SUBMIT TO GOD’S AUTHORITY\u200b",
	})
	want := []Entry{
		// The date under the title is not part of it; a date anywhere else is.
		{Kind: KindTitle, Text: "The Cost of Comfort"},
		{Kind: KindPoint, Label: "Point 1", Text: "THE REFORMATION 31 October 1517"},
		// The zero-width space word processors add is not part of the text.
		{Kind: KindPoint, Label: "Solution 3", Text: "SUBMIT TO GOD’S AUTHORITY"},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		t.Errorf("entries = %+v, unrecognized = %q", entries, unrec)
	}
}

func TestNoteLinesMarksParagraphGaps(t *testing.T) {
	line := func(page int, y float64, text string) pdftext.Line {
		return pdftext.Line{Page: page, Y: y, Size: 12, Runs: []pdftext.Run{{Text: text}}}
	}
	got := NoteLines([]pdftext.Line{
		line(1, 700, "a"),
		line(1, 682, "b"), // 18pt: the usual spacing
		line(1, 646, "c"), // 36pt: a gap
		line(1, 628, "d"),
		line(2, 700, "e"), // a new page is not a gap
		line(2, 682, "f"),
	})
	want := []string{"a", "b", "", "c", "d", "e", "f"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NoteLines = %q, want %q", got, want)
	}
	if NoteLines(nil) != nil {
		t.Error("NoteLines(nil) should be nil")
	}
}

// One outline can use both ways. Here the references are above their text
// except for one paragraph, which ends in its reference; a quotation in quote
// marks ends in its author, whatever the outline does elsewhere.
func TestNotesMixedMostlySourcesAbove(t *testing.T) {
	entries, unrec := Notes([]string{
		"Title: x",
		"POINT 1: A",
		"Amos 6:1 NIV",
		"Woe to those who are at ease",
		"and to those who feel secure.",
		"",
		"POINT 2: B",
		"Joshua 1:9 NIV",
		"Be strong.",
		"",
		"Be alert and of sober mind.",
		"1 Peter 5:8 NIV",
		"",
		"“Safety first is the slogan of those who have",
		"nothing worth dying for.”",
		"Unknown",
		"",
		"“Comfort is a fine servant",
		"and a poor master.”",
		"Some Author",
		"",
		"POINT 3: C",
	})
	want := []Entry{
		{Kind: KindTitle, Text: "x"},
		{Kind: KindPoint, Label: "Point 1", Text: "A"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those who are at ease and to those who feel secure."},
		{Kind: KindPoint, Label: "Point 2", Text: "B"},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong."},
		{Kind: KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert and of sober mind."},
		{Kind: KindScripture, Reference: "Unknown", Verse: "“Safety first is the slogan of those who have nothing worth dying for.”"},
		{Kind: KindScripture, Reference: "Some Author", Verse: "“Comfort is a fine servant and a poor master.”"},
		{Kind: KindPoint, Label: "Point 3", Text: "C"},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Errorf("unrecognized = %q", unrec)
	}
}

// ...and the other way about: references mostly below their text, with some
// items that still give their source first, their text glued under them.
func TestNotesMixedMostlySourcesBelow(t *testing.T) {
	entries, unrec := Notes([]string{
		"POINT 1: A",
		"",
		"Be alert.",
		"1 Peter 5:8 NIV",
		"",
		"Joshua 1:9 NIV",
		"Be strong.",
		"Be courageous.",
		"",
		"Truth",
		"Comfort is a servant.",
		"",
		"Walk by the Spirit.",
		"Galatians 5:16 NIV",
		"",
		"Charles Example quote:",
		"“Comfort is the quiet enemy.”",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "A"},
		{Kind: KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert."},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong. Be courageous."},
		{Kind: KindPoint, Label: "Truth", Text: "Comfort is a servant."},
		{Kind: KindScripture, Reference: "Galatians 5:16 NIV", Verse: "Walk by the Spirit."},
		{Kind: KindScripture, Reference: "Charles Example", Verse: "“Comfort is the quiet enemy.”"},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Errorf("unrecognized = %q", unrec)
	}
}

// A reference with no text of its own, right under another reference's text,
// does not take that text from it.
func TestNotesReferenceWithoutTextDoesNotStealTheOneAbove(t *testing.T) {
	entries, _ := Notes([]string{
		"POINT 1: A",
		"Amos 6:1 NIV",
		"Woe to those at ease.",
		"Joshua 1:9 NIV",
		"POINT 2: B",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "A"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those at ease."},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: ""},
		{Kind: KindPoint, Label: "Point 2", Text: "B"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %+v", entries)
	}
}

// "ALTAR CALL" is the pastor's cue, not a slide: nothing from it onwards is
// read, however much of it there is.
func TestNotesAltarCallEndsTheSlides(t *testing.T) {
	for _, delimiter := range []string{"ALTAR CALL", "Altar call", "  altar   call: invite people forward "} {
		entries, unrec := Notes([]string{
			"POINT 1: A",
			"Amos 6:1 NIV",
			"Woe to those at ease.",
			"",
			delimiter,
			"",
			"POINT 2: NOT A SLIDE",
			"Invite people to come forward.",
			"Pray for them.",
		})
		want := []Entry{
			{Kind: KindPoint, Label: "Point 1", Text: "A"},
			{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those at ease."},
		}
		if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
			t.Errorf("%q: entries = %+v, unrecognized = %q", delimiter, entries, unrec)
		}
	}
	// Only a line of its own counts.
	entries, _ := Notes([]string{"POINT 1: ALTAR CALL IS NEXT", "Then a verse about an altar call."})
	if len(entries) != 1 || entries[0].Text != "ALTAR CALL IS NEXT Then a verse about an altar call." {
		t.Errorf("entries = %+v", entries)
	}
}

// An author given the usual way, above the quote, must not be mistaken for the
// text of a quote that has its source below, nor must what follows the quote
// become one: here the "Pray" cue stays with the quote as it always did.
func TestNotesAuthorAboveQuoteIsNotDisturbedByTheLineAfter(t *testing.T) {
	entries, unrec := Notes([]string{
		"Title: X",
		"POINT 1: ONE",
		"Amos 6:1 NIV",
		"Woe to those at ease.",
		"",
		"A.W. Tozer",
		"“We are winning them! But winning them to what?”",
		"Pray",
		"",
		"POINT 2: TWO",
		"Joshua 1:9 NIV",
		"Be strong.",
	})
	want := []Entry{
		{Kind: KindTitle, Text: "X"},
		{Kind: KindPoint, Label: "Point 1", Text: "ONE"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those at ease."},
		{Kind: KindScripture, Reference: "A.W. Tozer", Verse: "“We are winning them! But winning them to what?” Pray"},
		{Kind: KindPoint, Label: "Point 2", Text: "TWO"},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong."},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Errorf("unrecognized = %q", unrec)
	}
}

// In an outline with its sources below, a wrapped heading or a pastor's note
// that happens to end in capitalised words is not a quote's author: a name has
// to end a paragraph of its own, and be a plausible name.
func TestNotesSourcesBelowDoNotMakeAuthorsOutOfNotes(t *testing.T) {
	below := []string{
		"", "Be strong and courageous.", "Joshua 1:9 NIV",
		"", "Walk by the Spirit.", "Galatians 5:16 NIV",
	}
	// A wrapped title: no gap, so the lines are the title's own.
	entries, unrec := Notes(append([]string{"Title: The Danger of", "Holy Living in", "The Last Days"}, below...))
	if len(entries) != 3 || entries[0] != (Entry{Kind: KindTitle, Text: "The Danger of Holy Living in The Last Days"}) || len(unrec) != 0 {
		t.Errorf("wrapped title: entries = %+v, unrecognized = %q", entries, unrec)
	}
	// Notes of the pastor's: reported, and not a quote.
	entries, unrec = Notes(append([]string{"Image: a sofa", "Pastor says something here", "Then More Here"}, below...))
	if len(entries) != 3 || entries[0].Kind != KindImage || entries[1].Reference != "Joshua 1:9 NIV" ||
		!reflect.DeepEqual(unrec, []string{"Pastor says something here", "Then More Here"}) {
		t.Errorf("notes: entries = %+v, unrecognized = %q", entries, unrec)
	}
	// "The Last Days" is not a name even on a paragraph of its own.
	entries, _ = Notes(append([]string{"POINT 1: A", "", "Holy Living in", "The Last Days"}, below...))
	for _, e := range entries {
		if e.Reference == "The Last Days" {
			t.Errorf("a heading became an author: %+v", e)
		}
	}
}

// A reference that is not the one the text belongs to must not take it:
//   - the intro paragraph above a reference whose verse follows it is not that
//     reference's text;
//   - text wrapped under a label, with a reference that has no verse after it,
//     stays with the label.
func TestNotesSourcesAboveKeepTheirText(t *testing.T) {
	entries, _ := Notes([]string{
		"POINT 1: A",
		"",
		"Pastor intro words here",
		"John 3:16 NIV",
		"For God so loved the world.",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "A Pastor intro words here"},
		{Kind: KindScripture, Reference: "John 3:16 NIV", Verse: "For God so loved the world."},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("intro: entries = %+v", entries)
	}

	// Mostly references above their text (so the outline is "above"), and a
	// label that wraps onto a second line before a reference with no verse.
	entries, _ = Notes([]string{
		"POINT 1: A", "Amos 6:1 NIV", "Woe to those at ease.", "Joshua 1:9 NIV",
		"POINT 2: B", "Galatians 5:16 NIV", "Walk by the Spirit.", "Romans 8:1 NIV",
		"", "Be alert.", "1 Peter 5:8 NIV", "",
		"POINT 3: C wraps onto", "a second line", "John 3:16 NIV",
		"", "POINT 4: D",
	})
	want = []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "A"},
		{Kind: KindScripture, Reference: "Amos 6:1 NIV", Verse: "Woe to those at ease."},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: ""},
		{Kind: KindPoint, Label: "Point 2", Text: "B"},
		{Kind: KindScripture, Reference: "Galatians 5:16 NIV", Verse: "Walk by the Spirit."},
		{Kind: KindScripture, Reference: "Romans 8:1 NIV", Verse: ""},
		{Kind: KindScripture, Reference: "1 Peter 5:8 NIV", Verse: "Be alert."},
		{Kind: KindPoint, Label: "Point 3", Text: "C wraps onto a second line"},
		{Kind: KindScripture, Reference: "John 3:16 NIV", Verse: ""},
		{Kind: KindPoint, Label: "Point 4", Text: "D"},
	}
	if !reflect.DeepEqual(entries, want) {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Errorf("wrapped label: %d entries, want %d", len(entries), len(want))
	}
}

// Text that is already one reference's, and the references with none of their
// own that follow it, say nothing about which way the outline goes. If they
// did, this outline would count as "below" and take the wrapped label's text.
func TestNotesReferencesWithoutTextDoNotVoteTheOutlineBelow(t *testing.T) {
	lines := []string{
		"POINT 1: A", "Amos 6:1 NIV", "Woe to those at ease.", "Joshua 1:9 NIV",
		"POINT 2: B", "Galatians 5:16 NIV", "Walk by the Spirit.", "Romans 8:1 NIV",
		"", "Be alert.", "1 Peter 5:8 NIV", "",
		"POINT 3: C wraps onto", "a second line", "John 3:16 NIV", "For God so loved.",
	}
	entries, _ := Notes(lines)
	last := entries[len(entries)-2:]
	want := []Entry{
		{Kind: KindPoint, Label: "Point 3", Text: "C wraps onto a second line"},
		{Kind: KindScripture, Reference: "John 3:16 NIV", Verse: "For God so loved."},
	}
	if !reflect.DeepEqual(last, want) {
		t.Errorf("last entries = %+v", last)
	}
	if ls, gaps := splitGaps(lines); sourceBelow(ls, gaps) {
		t.Error("the outline counted as sources-below")
	}
}

// splitGaps is a helper for tests of the internals: the lines with the ""
// gap markers taken out, and for each line whether a gap came before it.
func splitGaps(lines []string) ([]string, []bool) {
	var out []string
	var gap []bool
	g := false
	for _, l := range lines {
		if l == "" {
			g = true
			continue
		}
		out = append(out, l)
		gap = append(gap, g)
		g = false
	}
	return out, gap
}

func TestNotesAltarCallVariants(t *testing.T) {
	for _, d := range []string{"ALTAR CALL - invite people forward", "Altar Call.", "ALTAR CALL (if time)", "Altar call — pray", "ALTAR CALL!"} {
		entries, unrec := Notes([]string{"POINT 1: A", "", d, "", "POINT 2: NOT A SLIDE"})
		if len(entries) != 1 || entries[0].Text != "A" || len(unrec) != 0 {
			t.Errorf("%q: entries = %+v, unrecognized = %q", d, entries, unrec)
		}
	}
	// A sentence that starts with the words is not the cue.
	entries, _ := Notes([]string{"POINT 1: A", "", "Altar call is when we invite people.", "", "POINT 2: B"})
	if len(entries) != 2 {
		t.Errorf("a sentence was taken for the cue: %+v", entries)
	}
}

func TestNotesDateUnderAWrappedTitle(t *testing.T) {
	entries, _ := Notes([]string{"Title: The Danger of", "Indifference", "20 December 2026", "POINT 1: A"})
	if len(entries) != 2 || entries[0].Text != "The Danger of Indifference" {
		t.Errorf("entries = %+v", entries)
	}
	// After another label the date is that label's text.
	entries, _ = Notes([]string{"Title: X", "POINT 1: THE DAY", "20 December 2026"})
	if len(entries) != 2 || entries[1].Text != "THE DAY 20 December 2026" {
		t.Errorf("entries = %+v", entries)
	}
}

// Inside an outline whose sources are mostly below, a quote that gives its
// author the usual way, above it, keeps that author: what follows the quote is
// not a second author for it.
func TestNotesAuthorAboveQuoteInAnOutlineWithSourcesBelow(t *testing.T) {
	entries, unrec := Notes([]string{
		"", "Be strong.", "Joshua 1:9 NIV",
		"", "Walk by the Spirit.", "Galatians 5:16 NIV",
		"", "A.W. Tozer", "“We are winning them!”", "Pastor Note",
		"", "POINT 2: B",
	})
	want := []Entry{
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Be strong."},
		{Kind: KindScripture, Reference: "Galatians 5:16 NIV", Verse: "Walk by the Spirit."},
		{Kind: KindScripture, Reference: "A.W. Tozer", Verse: "“We are winning them!” Pastor Note"},
		{Kind: KindPoint, Label: "Point 2", Text: "B"},
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		for _, e := range entries {
			t.Logf("got %+v", e)
		}
		t.Errorf("unrecognized = %q", unrec)
	}
}
