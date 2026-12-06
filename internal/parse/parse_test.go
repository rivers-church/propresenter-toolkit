package parse

import (
	"reflect"
	"strings"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/metrics"
	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
)

func line(words string, bold ...string) pdftext.Line {
	isBold := map[string]bool{}
	for _, b := range bold {
		isBold[b] = true
	}
	var runs []pdftext.Run
	for i, w := range strings.Fields(words) {
		runs = append(runs, pdftext.Run{Text: w, Bold: isBold[w], SpaceBefore: i > 0})
	}
	return pdftext.Line{Runs: runs}
}

func TestPrompts(t *testing.T) {
	lines := []pdftext.Line{
		line("THE SERMON TITLE"), // heading before the first marker: ignored
		line("SLIDE 1:"),
		line("We are SAVED", "SAVED"),
		line("by grace."),
		line("SLIDE 2:"), // marker with no content: skipped
		line("SLIDE 3"),  // missing colon still counts
		line("Hello SLIDE 4: world"),
	}
	got := Prompts(lines, "")
	if len(got) != 3 {
		t.Fatalf("got %d slides, want 3: %v", len(got), got)
	}
	if s := got[0].Text(); s != "We are SAVED by grace." {
		t.Errorf("slide 1 = %q", s)
	}
	if !got[0][0][2].Bold || got[0][0][0].Bold {
		t.Errorf("bold flags wrong: %+v", got[0][0])
	}
	if s := got[1].Text(); s != "Hello" {
		t.Errorf("slide 3 = %q", s)
	}
	if s := got[2].Text(); s != "world" {
		t.Errorf("slide 4 = %q", s)
	}
	if got[2][0][0].SpaceBefore {
		t.Error("first run of a line should not have SpaceBefore")
	}
}

func TestNotes(t *testing.T) {
	lines := []string{
		"THE CONDITION, THE CURE,",
		"AND THE CALLING",
		"Ephesians 2:1-10 (NIV)",
		"As for you, you were dead in your transgressions",
		"2",
		"and sins.",
		"Title: The Condition, The Cure,",
		"and The Calling",
		"POINT 1: The Condition",
		"CONDITION 1: Dead",
		"Back to Point 1 when I say: What does Paul mean",
		"when he says we're spiritually dead?",
		"DRIVEN 2: The Devil",
		"Image: 17-foot-tall sculpture",
		"1 John 1:9 NLT",
		"If we confess our sins...",
		"Back to Point 3 when I say: You are HIS handiwork",
	}
	entries, unrec := Notes(lines)
	want := []Entry{
		{Kind: KindScripture, Reference: "Ephesians 2:1-10 NIV", Verse: "As for you, you were dead in your transgressions and sins."},
		{Kind: KindTitle, Text: "The Condition, The Cure, and The Calling"},
		{Kind: KindPoint, Label: "Point 1", Text: "The Condition"},
		{Kind: KindPoint, Label: "Condition 1", Text: "Dead"},
		{Kind: KindBackTo, Ref: "Point 1", Trigger: "What does Paul mean when he says we're spiritually dead?"},
		{Kind: KindPoint, Label: "Driven 2", Text: "The Devil"},
		{Kind: KindImage, Text: "17-foot-tall sculpture"},
		{Kind: KindScripture, Reference: "1 John 1:9 NLT", Verse: "If we confess our sins..."},
		{Kind: KindBackTo, Ref: "Point 3", Trigger: "You are HIS handiwork"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries mismatch\n got: %+v\nwant: %+v", entries, want)
	}
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %v", unrec)
	}
}

func TestNotesUnrecognized(t *testing.T) {
	entries, unrec := Notes([]string{"POINT 1: A", "some text", "", "Title: X"})
	// Text after a label is a continuation, not unrecognized.
	if len(entries) != 2 || entries[0].Text != "A some text" {
		t.Errorf("entries = %+v", entries)
	}
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %v", unrec)
	}
}

func TestNotesLenientLabels(t *testing.T) {
	entries, unrec := Notes([]string{
		"Title: Run",
		"Point 1 Slow down",
		"subPoint 1: SLOW DOWN",
		"Subpoint 2:",
		"WITH People",
		"Scripture:",
		"African Proverb",
		"“Go far, go together”",
		"Scripture:",
		"Ephesians 6:16",
		"16 Take up the shield",
	})
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %q", unrec)
	}
	want := []Entry{
		{Kind: KindTitle, Text: "Run"},
		{Kind: KindPoint, Label: "Point 1", Text: "Slow down"},
		{Kind: KindPoint, Label: "Subpoint 1", Text: "SLOW DOWN"},
		{Kind: KindPoint, Label: "Subpoint 2", Text: "WITH People"},
		{Kind: KindScripture, Reference: "African Proverb", Verse: "“Go far, go together”"},
		{Kind: KindScripture, Reference: "Ephesians 6:16", Verse: "Take up the shield"},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries %+v, want %d", len(entries), entries, len(want))
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, entries[i], want[i])
		}
	}
}

// Formats from "The Momentum Effect" notes: comma verse lists, "says:",
// short Back-to forms and other ALL-CAPS labels.
func TestNotesLooserFormats(t *testing.T) {
	lines := []string{
		"THE MOMENTUM EFFECT",
		"1 Samuel 17:1-5,8-16, 24-26 (NIV)",
		"Now the Philistines gathered.",
		"Title: The Momentum Effect",
		"POINT 1: Momentum makes hard things easier",
		"2 Samuel 3:1 (HCSB) says:",
		"The war between the house of Saul",
		"Back to Point 1",
		"TRUTH: Sin is a momentum killer",
		"Back to Point 1: “Not only that”",
		"Back to Title: “David’s life serves as a powerful",
		"reminder”",
		"So they went back to Jerusalem.",
		"Back to Title",
	}
	entries, unrec := Notes(lines)
	want := []Entry{
		{Kind: KindScripture, Reference: "1 Samuel 17:1-5,8-16,24-26 NIV", Verse: "Now the Philistines gathered."},
		{Kind: KindTitle, Text: "The Momentum Effect"},
		{Kind: KindPoint, Label: "Point 1", Text: "Momentum makes hard things easier"},
		{Kind: KindScripture, Reference: "2 Samuel 3:1 HCSB", Verse: "The war between the house of Saul"},
		{Kind: KindBackTo, Ref: "Point 1"},
		{Kind: KindPoint, Label: "Truth", Text: "Sin is a momentum killer"},
		{Kind: KindBackTo, Ref: "Point 1", Trigger: "Not only that"},
		// A sentence containing "back to" is continuation text, not a label.
		{Kind: KindBackTo, Ref: "Title", Trigger: "David’s life serves as a powerful reminder” So they went back to Jerusalem."},
		{Kind: KindBackTo, Ref: "Title"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries mismatch\n got: %+v\nwant: %+v", entries, want)
	}
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %v", unrec)
	}
}

// Layout taken from a real Pages export: scripture with "it says:", comma
// verse lists, a described image, and "Back to" lines without "when I say".
func TestNotesPagesOutline(t *testing.T) {
	entries, unrec := Notes([]string{
		"IF THESE WALLS COULD TALK -", "Notes",
		"Title: If These Walls Could Talk",
		"Memorial stone image: “They were often around", "750kg”",
		"Back to Title: “Today is an Ebenezer moment”",
		"POINT 2: Recommitment",
		"1 Samuel 7:5-6 (NIV) it says:",
		"5", "Then Samuel said, “Assemble all Israel”",
		"Back to Point 2",
		"Back to Title: “As we come to a close”",
		"Matthew 12:9-10,13 (NIV)",
		"Going on from that place",
		"Back to Title.",
	})
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %q", unrec)
	}
	want := []Entry{
		{Kind: KindTitle, Text: "If These Walls Could Talk"},
		{Kind: KindImage, Text: "“They were often around 750kg”"},
		{Kind: KindBackTo, Ref: "Title", Trigger: "Today is an Ebenezer moment"},
		{Kind: KindPoint, Label: "Point 2", Text: "Recommitment"},
		{Kind: KindScripture, Reference: "1 Samuel 7:5-6 NIV", Verse: "Then Samuel said, “Assemble all Israel”"},
		{Kind: KindBackTo, Ref: "Point 2"},
		{Kind: KindBackTo, Ref: "Title", Trigger: "As we come to a close"},
		{Kind: KindScripture, Reference: "Matthew 12:9-10,13 NIV", Verse: "Going on from that place"},
		{Kind: KindBackTo, Ref: "Title"},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries %+v, want %d", len(entries), entries, len(want))
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, entries[i], want[i])
		}
	}
}

func TestNotesQuote(t *testing.T) {
	lines := []string{
		"Image: “looks completely different”",
		"Friedrich August Tholuck quote:",
		"“Though all preachers on earth should grow silent,",
		"the heavens above will never cease.”",
		"Romans 1:20 NLT",
		"For ever since the world was created",
	}
	got, unrec := Notes(lines)
	want := []Entry{
		{Kind: KindImage, Text: "“looks completely different”"},
		{Kind: KindScripture, Reference: "Friedrich August Tholuck", Verse: "“Though all preachers on earth should grow silent, the heavens above will never cease.”"},
		{Kind: KindScripture, Reference: "Romans 1:20 NLT", Verse: "For ever since the world was created"},
	}
	if !reflect.DeepEqual(got, want) || len(unrec) != 0 {
		t.Errorf("got %+v (unrecognized %v)", got, unrec)
	}
}

func TestNotesImageStopsAtLineBreak(t *testing.T) {
	got, unrec := Notes([]string{"Image: “looks completely different”", "stray line"})
	if len(got) != 1 || got[0].Text != "“looks completely different”" {
		t.Errorf("got %+v", got)
	}
	if !reflect.DeepEqual(unrec, []string{"stray line"}) {
		t.Errorf("unrecognized = %v", unrec)
	}
}

func TestNotesQuoteWithoutColon(t *testing.T) {
	lines := []string{
		"EMBRACING THE PACE OF",
		"JESUS",
		"Dallas Willard quote",
		"“We will come to understand that our hurry is pride.”",
		"Matthew 11:28-30 MSG",
		"- “Are you tired?”",
		"Back to Point 1",
		"John Ortberg quote",
		"“Hurry is a disordered heart.”",
		"Back to Point 1",
	}
	got, unrec := Notes(lines)
	want := []Entry{
		{Kind: KindScripture, Reference: "Dallas Willard", Verse: "“We will come to understand that our hurry is pride.”"},
		{Kind: KindScripture, Reference: "Matthew 11:28-30 MSG", Verse: "“Are you tired?”"},
		{Kind: KindBackTo, Ref: "Point 1"},
		{Kind: KindScripture, Reference: "John Ortberg", Verse: "“Hurry is a disordered heart.”"},
		{Kind: KindBackTo, Ref: "Point 1"},
	}
	if !reflect.DeepEqual(got, want) || len(unrec) != 0 {
		t.Errorf("got %+v (unrecognized %v)", got, unrec)
	}
}

func TestSplitVerse(t *testing.T) {
	box := metrics.Box{Width: 1440, FontSize: 50}
	short := "For God so loved the world."
	if got := SplitVerse(short, box, 5); !reflect.DeepEqual(got, []string{short}) {
		t.Errorf("short verse split: %q", got)
	}
	long := strings.Repeat("He fed the five thousand with bread and fish and gave thanks; ", 4) +
		"Then he sent the crowds away. “Go home!” he said. Why do you stay? They went."
	parts := SplitVerse(long, box, 5)
	if len(parts) < 2 {
		t.Fatalf("expected a split, got %q", parts)
	}
	for _, p := range parts {
		if n := box.Lines(p); n > 5 {
			t.Errorf("part has %d lines: %q", n, p)
		}
		if last := p[len(p)-1]; !strings.ContainsRune(".;?!”", rune(last)) {
			t.Errorf("part doesn't end at a full stop or semicolon: %q", p)
		}
	}
	if strings.Join(parts, " ") != strings.Join(strings.Fields(long), " ") {
		t.Errorf("text changed by splitting: %q", parts)
	}
	// A question mark or exclamation mark is a cut point too.
	qa := strings.Repeat("Why do you stay here today? ", 12) + strings.Repeat("Go now! ", 12)
	for _, p := range SplitVerse(qa, box, 5) {
		if !strings.HasSuffix(p, "?") && !strings.HasSuffix(p, "!") {
			t.Errorf("part doesn't end at ? or !: %q", p)
		}
	}
	if len(SplitVerse(qa, box, 5)) < 2 {
		t.Error("expected ? and ! text to split")
	}
	// No full stop, semicolon, ? or ! to cut at: kept whole.
	nocut := strings.Repeat("and he went on and on ", 40)
	if got := SplitVerse(nocut, box, 5); len(got) != 1 {
		t.Errorf("text with no cut point was split into %d", len(got))
	}
}

func TestNotesBareAuthorQuote(t *testing.T) {
	entries, unrec := Notes([]string{
		"Back to Point 1",
		"A.W. Tozer",
		"“…We are winning them!’ [But] winning them to",
		"what? To true discipleship? Of course the",
		"answer to all these questions is no.”",
		"",
		"Back to Point 1",
		"the crowd shouted at Jesus Christ",
		"“Come, follow me.”",
	})
	if len(unrec) != 0 || len(entries) != 3 {
		t.Fatalf("entries = %+v, unrecognized = %q", entries, unrec)
	}
	if entries[2].Kind != KindBackTo {
		t.Errorf(`"Jesus said" (lowercase word) must not become a quote: %+v`, entries[2])
	}
	if entries[0].Kind != KindBackTo || entries[0].Trigger != "" {
		t.Errorf("first back-to swallowed the quote: %+v", entries[0])
	}
	q := entries[1]
	if q.Kind != KindScripture || q.Reference != "A.W. Tozer" || !strings.HasPrefix(q.Verse, "“…We are winning") || !strings.HasSuffix(q.Verse, "no.”") {
		t.Errorf("quote = %+v", q)
	}
}

func TestNotesKnownAuthor(t *testing.T) {
	known := func(l string) (string, bool) {
		if strings.EqualFold(l, "aw tozer") {
			return "A.W. Tozer", true
		}
		return "", false
	}
	// Known author: a quote even though the text doesn't open with a quote mark.
	entries, _ := NotesWith([]string{"Point 1: X", "AW Tozer", "We are winning them.", "Back to Point 1"}, known)
	if len(entries) != 3 || entries[1].Kind != KindScripture || entries[1].Reference != "A.W. Tozer" || entries[1].Verse != "We are winning them." {
		t.Errorf("entries = %+v", entries)
	}
	// Unknown author still falls back to the layout rule.
	entries, _ = NotesWith([]string{"Point 1: X", "Back to Point 1", "C.S. Lewis", "“Hello.”"}, known)
	if len(entries) != 3 || entries[2].Reference != "C.S. Lewis" {
		t.Errorf("heuristic fallback: %+v", entries)
	}
}

// "Point 1" on a line of its own, with the point on the line below, is a
// label like "POINT 1:" is. Without it the scripture before it swallowed the
// label and the point's text as more of the verse.
func TestNotesPointLabelOnItsOwnLine(t *testing.T) {
	lines := []string{
		"Romans 8:1 ESV",
		`"There is therefore now no condemnation for those who are in Christ Jesus."`,
		"Point 1",
		"Because Jesus died and rose, we will too. ",
		"POINT 2:",
		"Even in death, we remain united to Christ.",
		"condition 3",
		"When Christ returns,",
		"we will all be gathered home.",
		"Point 4: Same-line text still works",
	}
	entries, unrec := Notes(lines)
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %q", unrec)
	}
	type pt struct{ label, text string }
	var got []pt
	for _, e := range entries {
		if e.Kind == KindPoint {
			got = append(got, pt{e.Label, e.Text})
		}
	}
	want := []pt{
		{"Point 1", "Because Jesus died and rose, we will too."},
		{"Point 2", "Even in death, we remain united to Christ."},
		{"Condition 3", "When Christ returns, we will all be gathered home."},
		{"Point 4", "Same-line text still works"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("points = %q, want %q", got, want)
	}
	if len(entries) == 0 || entries[0].Kind != KindScripture || strings.Contains(entries[0].Verse, "Point") || strings.Contains(entries[0].Verse, "Because") {
		t.Errorf("the verse took in the point: %+v", entries[0])
	}
}

// Only a line that is a label is a label: "point 1" inside a sentence, or a
// longer line starting with the word, stays part of the text around it.
func TestNotesPointWordInsideTextIsNotALabel(t *testing.T) {
	entries, _ := Notes([]string{
		"Romans 8:1 ESV",
		"Paul makes point 1 clear: there is no",
		"condemnation. Points 1 and 2 follow.",
	})
	if len(entries) != 1 || entries[0].Kind != KindScripture {
		t.Fatalf("entries = %+v", entries)
	}
	if v := entries[0].Verse; !strings.Contains(v, "point 1 clear") || !strings.Contains(v, "Points 1 and 2") {
		t.Errorf("verse lost text: %q", v)
	}
}

// Layout taken from a real Pages export ("When Holy becomes Ordinary"): a
// dash after TITLE, "Image New Coke: …" with the colon later, scripture with
// its text on the reference's line, "Author - “quote”", ALL-CAPS sub-headings
// and plain (not superscript) verse numbers inside the passage.
func TestNotesDashQuotesAndInlineScripture(t *testing.T) {
	entries, unrec := Notes([]string{
		"Message Notes",
		"2 Samuel 6:1-23 NIV David again brought together all the",
		"able young men of Israel—thirty thousand. 2 He and all his",
		"men went to Baalah in Judah.",
		"3 They set the ark of God on a new cart.",
		"TITLE - WHEN HOLY, BECOMES ORDINARY",
		"Image New Coke: Coca-Cola decided to change its recipe",
		"POINT 1: FAMILIARITY",
		"Warren Wiersbe - “No amount of unity or enthusiasm",
		"can compensate for disobedience”.",
		"POINT 3: RECEIVED",
		"Exodus 33:14 NIV My presence will go with you, and I will",
		"give you rest.",
		"Joshua 1:9 NIV Do not be afraid.",
		"POINT 4: FEAR OF THE LORD",
		"RECOGNISE SIN",
		"1 Chronicles 15:13 NLT Because you Levites did not carry",
		"the Ark.",
		"REPENT OF SIN",
		"1 Chronicles 15:14-15 NLT So the priests purified themselves.",
		"15 Then the Levites carried the Ark.",
		"R.C. Sproul - “We are not free to do what is right",
		"in our own eyes.”",
		"FILLED WITH JOY",
		"Hebrews 10:19,22 NLT And so, dear brothers and sisters,",
		"22 let us go right into the presence of God.",
	})
	if len(unrec) != 0 {
		t.Errorf("unrecognized = %q", unrec)
	}
	want := []Entry{
		{Kind: KindScripture, Reference: "2 Samuel 6:1-23 NIV", Verse: "David again brought together all the able young men of Israel—thirty thousand. He and all his men went to Baalah in Judah. They set the ark of God on a new cart."},
		{Kind: KindTitle, Text: "WHEN HOLY, BECOMES ORDINARY"},
		{Kind: KindImage, Text: "New Coke: Coca-Cola decided to change its recipe"},
		{Kind: KindPoint, Label: "Point 1", Text: "FAMILIARITY"},
		{Kind: KindScripture, Reference: "Warren Wiersbe", Verse: "“No amount of unity or enthusiasm can compensate for disobedience”."},
		{Kind: KindPoint, Label: "Point 3", Text: "RECEIVED"},
		{Kind: KindScripture, Reference: "Exodus 33:14 NIV", Verse: "My presence will go with you, and I will give you rest."},
		{Kind: KindScripture, Reference: "Joshua 1:9 NIV", Verse: "Do not be afraid."},
		{Kind: KindPoint, Label: "Point 4", Text: "FEAR OF THE LORD"},
		{Kind: KindPoint, Label: "Subpoint 1", Text: "RECOGNISE SIN"},
		{Kind: KindScripture, Reference: "1 Chronicles 15:13 NLT", Verse: "Because you Levites did not carry the Ark."},
		{Kind: KindPoint, Label: "Subpoint 2", Text: "REPENT OF SIN"},
		{Kind: KindScripture, Reference: "1 Chronicles 15:14-15 NLT", Verse: "So the priests purified themselves. Then the Levites carried the Ark."},
		{Kind: KindScripture, Reference: "R.C. Sproul", Verse: "“We are not free to do what is right in our own eyes.”"},
		{Kind: KindPoint, Label: "Subpoint 3", Text: "FILLED WITH JOY"},
		{Kind: KindScripture, Reference: "Hebrews 10:19,22 NLT", Verse: "And so, dear brothers and sisters, let us go right into the presence of God."},
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries %+v, want %d", len(entries), entries, len(want))
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entry %d\n got: %+v\nwant: %+v", i, entries[i], want[i])
		}
	}
}

// Sub-headings count per point, and an ALL-CAPS line is only a heading once a
// point has been seen: the document heading above the first label is skipped.
func TestNotesCapsHeadings(t *testing.T) {
	entries, unrec := Notes([]string{
		"WHEN HOLY BECOMES ORDINARY",
		"POINT 1: ONE",
		"FIRST THING",
		"POINT 2: TWO",
		"SECOND THING",
		"I AM",
	})
	want := []Entry{
		{Kind: KindPoint, Label: "Point 1", Text: "ONE"},
		{Kind: KindPoint, Label: "Subpoint 1", Text: "FIRST THING"},
		{Kind: KindPoint, Label: "Point 2", Text: "TWO"},
		{Kind: KindPoint, Label: "Subpoint 1", Text: "SECOND THING I AM"}, // "I AM" is too short to be a heading
	}
	if !reflect.DeepEqual(entries, want) || len(unrec) != 0 {
		t.Errorf("got %+v (unrecognized %v)", entries, unrec)
	}
}

// Look-alikes that must stay ordinary text.
func TestNotesInlineLookAlikes(t *testing.T) {
	entries, unrec := Notes([]string{
		"POINT 1: Image",
		"Image of the invisible God: the firstborn",
		"and then he said - “Go”",
		"Title-holders get seats",
	})
	// None of these is a label of its own (the last starts a Title, which is
	// the same as before): the first two lines carry on the Point's text.
	if len(entries) != 2 || entries[0].Text != "Image Image of the invisible God: the firstborn and then he said - “Go”" {
		t.Errorf("got %+v (unrecognized %v)", entries, unrec)
	}
}

func TestVerseNumbers(t *testing.T) {
	for _, c := range []struct {
		spec string
		want []int
	}{
		{"6:1-4", []int{1, 2, 3, 4}},
		{"10:19,22", []int{19, 22}},
		{"17:1-3, 8", []int{1, 2, 3, 8}},
		{"3:16", []int{16}},
		{"3:1–4:2", nil}, // crosses a chapter
		{"", nil},
	} {
		if got := verseNumbers(c.spec); !reflect.DeepEqual(got, c.want) {
			t.Errorf("verseNumbers(%q) = %v, want %v", c.spec, got, c.want)
		}
	}
}

func TestStripVerseNumbers(t *testing.T) {
	nums := []int{1, 2, 3}
	for _, c := range []struct{ in, want string }{
		{"a b. 2 He c. 3 They d.", "a b. He c. They d."},
		// Only the next verse in order is a verse number.
		{"the 12 tribes. 2 He", "the 12 tribes. He"},
		{"he said 3 times. 2 He", "he said 3 times. He"},
		{"no numbers here", "no numbers here"},
	} {
		if got := stripVerseNumbers(c.in, nums); got != c.want {
			t.Errorf("stripVerseNumbers(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// A single verse, or a reference with no verses, is never touched.
	if got := stripVerseNumbers("He gave 2 coins", []int{16}); got != "He gave 2 coins" {
		t.Errorf("single verse changed: %q", got)
	}
}
