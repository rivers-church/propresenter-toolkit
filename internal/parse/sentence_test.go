package parse

import (
	"reflect"
	"testing"
)

func TestSentenceCase(t *testing.T) {
	proper := map[string]bool{"israel": true, "judges": true, "wiersbe": true}
	for _, c := range []struct{ in, want string }{
		// ALL CAPS
		{"WE DEVELOP PARTIAL OBEDIENCE", "We develop partial obedience"},
		{"THE DANGER OF INDIFFERENCE", "The danger of indifference"},
		{"SUBMIT TO GOD’S AUTHORITY", "Submit to God’s authority"},
		{"JESUS IS LORD OF ALL", "Jesus is Lord of all"},
		{"THE HOLY SPIRIT AND I", "The Holy Spirit and I"},
		{"I’M NOT AFRAID. I’LL GO.", "I’m not afraid. I’ll go."},
		{"WHAT ISRAEL LEARNED IN JUDGES", "What Israel learned in Judges"},
		{"READ THE BIBLE (NIV) AT HOME", "Read the Bible (NIV) at home"},
		{"3 STEPS TO PEACE", "3 steps to peace"},
		{"SELF-CONTROL: A FRUIT", "Self-control: a fruit"},
		{"“BUT THEY REFUSED”", "“But they refused”"},
		// Title Case
		{"The Danger of Indifference", "The danger of indifference"},
		{"Why God Still Speaks to Israel", "Why God still speaks to Israel"},
		{"Why AI Matters", "Why AI matters"},
		{"Indifference", "Indifference"},
		// Already sentence case: left as it is
		{"Moses led Israel out of Egypt", "Moses led Israel out of Egypt"},
		{"The Lord is my shepherd", "The Lord is my shepherd"},
		{"help people to understand. then they go", "Help people to understand. Then they go"},
		// A full stop that is not the end of a sentence
		{"Help people (e.g. new believers) grow in faith", "Help people (e.g. new believers) grow in faith"},
		{"Jesus vs. religion", "Jesus vs. religion"},
		{"GOD IS GOOD...ALL THE TIME", "God is good...all the time"},
		{"WHAT IS 3.5 TIMES? A LOT. REALLY", "What is 3.5 times? A lot. Really"},
		// Capitals of their own in a Title Case heading
		{"Why NASA Matters", "Why NASA matters"},
		{"Lunch With McDonald Today", "Lunch with McDonald today"},
		// Nothing to change
		{"", ""},
		{"2026", "2026"},
	} {
		if got := SentenceCase(c.in, proper); got != c.want {
			t.Errorf("SentenceCase(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Names the heading can't know are learned from the rest of the notes: a word
// the verses capitalise in mid-sentence and never write in lower case.
func TestProperNounsAreLearnedFromTheNotes(t *testing.T) {
	entries := []Entry{
		{Kind: KindTitle, Text: "THE JOURNEY OF ELIJAH"},
		{Kind: KindScripture, Reference: "1 Kings 18:21 NIV",
			Verse: "The people saw Elijah and said, “How long will you waver?” Then the fire of the Lord fell on Elijah. The people of Israel saw it."},
		{Kind: KindScripture, Reference: "Warren Wiersbe", Verse: "Apostasy and anarchy go together."},
		{Kind: KindPoint, Label: "Point 1", Text: "THE FIRE OF GOD AND KINGS"},
	}
	got := ProperNouns(entries)
	for _, w := range []string{"elijah", "israel", "lord", "kings", "warren", "wiersbe"} {
		if !got[w] {
			t.Errorf("%q should be a proper noun: %v", w, got)
		}
	}
	// Starting a sentence or a quotation, or also written in lower case, is
	// not a name.
	for _, w := range []string{"then", "the", "people", "how", "apostasy", "fire", "saw"} {
		if got[w] {
			t.Errorf("%q should not be a proper noun", w)
		}
	}
	// A name that appears nowhere but in capitals can't be known.
	if got["carmel"] {
		t.Error("carmel is in no verse")
	}
	SentenceCaseEntries(entries)
	if entries[0].Text != "The journey of Elijah" {
		t.Errorf("title = %q", entries[0].Text)
	}
	if entries[3].Text != "The fire of God and Kings" {
		t.Errorf("point = %q", entries[3].Text)
	}
	if want := "The people saw Elijah and said, “How long will you waver?” Then the fire of the Lord fell on Elijah. The people of Israel saw it."; entries[1].Verse != want {
		t.Errorf("a verse must not be touched: %q", entries[1].Verse)
	}
}

func TestSentenceCaseEntriesOnlyTouchesTitlesAndPoints(t *testing.T) {
	entries := []Entry{
		{Kind: KindTitle, Text: "THE COST OF COMFORT"},
		{Kind: KindPoint, Label: "Truth", Text: "COMFORT IS A POOR MASTER"},
		{Kind: KindPoint, Label: "Solution 1", Text: "STAY CLOSE TO GOD"},
		{Kind: KindScripture, Reference: "AMOS 6:1 NIV", Verse: "WOE TO THOSE AT EASE"},
		{Kind: KindImage, Text: "A SOFA"},
		{Kind: KindBackTo, Ref: "Title", Trigger: "THE COST"},
	}
	SentenceCaseEntries(entries)
	want := []Entry{
		{Kind: KindTitle, Text: "The cost of comfort"},
		{Kind: KindPoint, Label: "Truth", Text: "Comfort is a poor master"},
		{Kind: KindPoint, Label: "Solution 1", Text: "Stay close to God"},
		{Kind: KindScripture, Reference: "AMOS 6:1 NIV", Verse: "WOE TO THOSE AT EASE"},
		{Kind: KindImage, Text: "A SOFA"},
		{Kind: KindBackTo, Ref: "Title", Trigger: "THE COST"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %+v", entries)
	}
}

// Ordinary words that a verse capitalises inside a title ("the Most Holy
// Place"), the names of anonymous authors and words also written in lower case
// are not names, so a heading is not left with a stray capital.
func TestProperNounsIgnoreOrdinaryWords(t *testing.T) {
	entries := []Entry{
		{Kind: KindScripture, Reference: "Hebrews 10:19 NLT", Verse: "We enter the Most Holy Place by the blood of Jesus."},
		{Kind: KindScripture, Reference: "Unknown", Verse: "A quote about the days ahead."},
		{Kind: KindScripture, Reference: "Anonymous", Verse: "They climbed Carmel and then a carmel tree grew."},
	}
	for in, want := range map[string]string{
		"A PLACE OF REST":          "A place of rest",
		"THE MOST IMPORTANT THING": "The most important thing",
		"WHEN HOLY BECOMES NORMAL": "When holy becomes normal",
		"THE UNKNOWN FUTURE":       "The unknown future",
		"THE CARMEL STORY":         "The carmel story", // seen in lower case too
		"THE BOOK OF HEBREWS":      "The book of Hebrews",
	} {
		entries = append(entries[:3], Entry{Kind: KindPoint, Label: "Point 1", Text: in})
		SentenceCaseEntries(entries)
		if got := entries[3].Text; got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}
