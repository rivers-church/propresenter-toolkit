// Package convert ties PDF extraction, parsing and .pro building together,
// so the web UI and the command line share one pipeline.
package convert

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/rivers-church/propresenter-toolkit/internal/metrics"
	"github.com/rivers-church/propresenter-toolkit/internal/parse"
	"github.com/rivers-church/propresenter-toolkit/internal/pdftext"
	"github.com/rivers-church/propresenter-toolkit/internal/pro"
	"github.com/rivers-church/propresenter-toolkit/internal/style"
)

// ColorMode chooses where Prompts text colours come from.
type ColorMode string

const (
	// ColorsAuto uses the PDF's colours for free-form notes and the style's
	// colours for SLIDE-marker scripts.
	ColorsAuto  ColorMode = "auto"
	ColorsStyle ColorMode = "style" // style's text colour; bold words highlighted
	ColorsPDF   ColorMode = "pdf"   // keep the PDF's own colours and italics
)

// Options tune parsing.
type Options struct {
	// Style is the style that will be used, so free-form notes can be split
	// to fit its text box. Optional.
	Style *style.Profile
	// MaxLines is the soft limit of lines per slide for free-form notes
	// (default parse.DefaultMaxLines).
	MaxLines int
	Colors   ColorMode
	// Authors, if set, is checked first for bare quote-author lines in
	// notes (see parse.NotesWith).
	Authors func(line string) (string, bool)
}

// Job is a parsed PDF waiting to be reviewed and turned into a .pro.
type Job struct {
	Mode          style.Kind
	StyleName     string
	Name          string
	Prompts       []parse.PromptSlide // Mode == prompts
	Freeform      bool                // prompts: no SLIDE markers, split by layout
	FromText      bool                // typed or pasted text rather than a PDF
	MaxLines      int                 // prompts: soft line limit used for freeform
	Colors        ColorMode           // prompts
	DisableCopies bool                // slides: mark those copies disabled
	DefaultCopies bool                // slides: also add Default-look copies of title/point slides
	CenterVerses  bool                // slides: fit and vertically centre scripture slides
	RemoveLooks   bool                // leave every Audience Look off the slides
	TextColor     string              // "#RRGGBB" replacing the style's normal text colour; "" keeps the style's
	Entries       []parse.Entry       // Mode == slides
	Unrecognized  []string            // slides: lines that matched no label
}

// Row is one line of the review table.
type Row struct {
	Kind string
	// KindID is the entry's kind in slides mode (parse.Kind), for the
	// reassign menu; empty in prompts mode.
	KindID string
	Text   string
	// Image marks an "Image:" line, which isn't generated; the review page
	// highlights it so it's noticed without a separate warning.
	Image bool
}

// defaultBox matches the Message template: Arial Bold 135pt in a
// 1920pt-wide box.
var defaultBox = metrics.Box{Width: 1920, FontSize: 135}

// Parse reads a PDF in the given mode.
func Parse(pdf []byte, mode style.Kind, opt Options) (*Job, error) {
	switch mode {
	case style.KindPrompts:
		lines, err := pdftext.ReadLines(bytes.NewReader(pdf), int64(len(pdf)), pdftext.Options{})
		if err != nil {
			return nil, err
		}
		job := newPromptsJob(opt)
		job.Prompts = parse.Prompts(lines, parse.DefaultSlideMarker)
		if len(job.Prompts) == 0 {
			// No SLIDE markers: split by the document's own layout.
			job.Freeform = true
			job.Prompts = parse.Freeform(lines, freeformOptions(job, opt))
		}
		if len(job.Prompts) == 0 {
			return nil, fmt.Errorf("no text found in that PDF - is it a scanned image?")
		}
		return job, nil
	case style.KindSlides:
		lines, err := pdftext.ReadLines(bytes.NewReader(pdf), int64(len(pdf)), pdftext.Options{DropSuperscriptDigits: true})
		if err != nil {
			return nil, err
		}
		entries, unrec := parse.NotesWith(parse.NoteLines(lines), opt.Authors)
		if len(entries) == 0 {
			return nil, fmt.Errorf("no Title:/POINT N:/scripture labels found - is this a Notes PDF?")
		}
		parse.SentenceCaseEntries(entries)
		return &Job{Mode: mode, Entries: entries, Unrecognized: unrec}, nil
	}
	return nil, fmt.Errorf("unknown mode %q", mode)
}

// newPromptsJob starts a Prompts job with the options' defaults filled in.
func newPromptsJob(opt Options) *Job {
	job := &Job{Mode: style.KindPrompts, Colors: opt.Colors, MaxLines: opt.MaxLines}
	if job.Colors == "" {
		job.Colors = ColorsAuto
	}
	if job.MaxLines <= 0 {
		job.MaxLines = parse.DefaultMaxLines
	}
	return job
}

// freeformOptions sizes free-form splitting to the style's text box, or to
// the Message template's if there is no style.
func freeformOptions(job *Job, opt Options) parse.FreeformOptions {
	box := defaultBox
	if opt.Style != nil {
		if b, err := pro.TextBox(opt.Style); err == nil && b.Width > 0 && b.FontSize > 0 {
			box = b
		}
	}
	return parse.FreeformOptions{Box: box, MaxLines: job.MaxLines}
}

// Rows describes the job for review.
func (j *Job) Rows() []Row {
	var rows []Row
	if j.Mode == style.KindPrompts {
		for i, s := range j.Prompts {
			rows = append(rows, Row{Kind: fmt.Sprintf("Slide %d", i+1), Text: truncate(s.Text(), 160)})
		}
		return rows
	}
	for _, e := range j.Entries {
		k, t := e.Summary()
		rows = append(rows, Row{Kind: k, KindID: string(e.Kind), Text: t, Image: e.Kind == parse.KindImage})
	}
	return rows
}

// Remove drops review row i.
func (j *Job) Remove(i int) {
	if j.Mode == style.KindPrompts && i >= 0 && i < len(j.Prompts) {
		j.Prompts = append(j.Prompts[:i], j.Prompts[i+1:]...)
	}
	if j.Mode == style.KindSlides && i >= 0 && i < len(j.Entries) {
		j.Entries = append(j.Entries[:i], j.Entries[i+1:]...)
	}
}

// Reassign changes slide i (slides mode) to another type, keeping its text.
// ref is what the new type needs when the entry has none: the reference for
// Scripture, or the slide to return to for Back to. A leading copy of ref in
// the text ("A.W. Tozer “…”") is dropped when it becomes the reference.
func (j *Job) Reassign(i int, kind parse.Kind, ref string) error {
	if j.Mode != style.KindSlides || i < 0 || i >= len(j.Entries) {
		return fmt.Errorf("no such slide")
	}
	e := j.Entries[i]
	ref = strings.TrimSpace(ref)
	var text string
	switch e.Kind {
	case parse.KindScripture:
		text = e.Verse
	case parse.KindBackTo:
		text = e.Trigger
	default:
		text = e.Text
	}
	var n parse.Entry
	switch kind {
	case parse.KindTitle, parse.KindImage:
		n = parse.Entry{Kind: kind, Text: text}
		if kind == parse.KindTitle {
			n.Text = parse.SentenceCase(text, parse.ProperNouns(j.Entries))
		}
	case parse.KindPoint:
		label := e.Label
		if e.Kind != parse.KindPoint || label == "" {
			label = j.nextPointLabel()
		}
		n = parse.Entry{Kind: kind, Label: label, Text: parse.SentenceCase(text, parse.ProperNouns(j.Entries))}
	case parse.KindScripture:
		if ref == "" {
			ref = e.Reference
		}
		if ref == "" {
			return fmt.Errorf("enter a reference or author for the scripture/quote")
		}
		if len(text) >= len(ref) && strings.EqualFold(text[:len(ref)], ref) {
			text = strings.TrimSpace(strings.TrimLeft(text[len(ref):], ":"))
		}
		n = parse.Entry{Kind: kind, Reference: ref, Verse: text}
	case parse.KindBackTo:
		if ref == "" {
			ref = e.Ref
		}
		if ref == "" {
			return fmt.Errorf("enter which slide to go back to, e.g. Point 1")
		}
		n = parse.Entry{Kind: kind, Ref: ref, Trigger: text}
	default:
		return fmt.Errorf("unknown slide type %q", kind)
	}
	j.Entries[i] = n
	return nil
}

// QuoteAuthors lists the people behind quote slides - scripture-style entries
// whose reference isn't a Bible reference (no chapter:verse digits) - for the
// quotes list to learn from.
func (j *Job) QuoteAuthors() []string {
	var out []string
	for _, e := range j.Entries {
		if e.Kind == parse.KindScripture && e.Reference != "" && !strings.ContainsAny(e.Reference, "0123456789") {
			out = append(out, e.Reference)
		}
	}
	return out
}

// nextPointLabel is "Point N" with N one past the highest numbered point.
func (j *Job) nextPointLabel() string {
	max := 0
	for _, e := range j.Entries {
		var num int
		if e.Kind == parse.KindPoint {
			if _, err := fmt.Sscanf(e.Label, "Point %d", &num); err == nil && num > max {
				max = num
			}
		}
	}
	return fmt.Sprintf("Point %d", max+1)
}

// PDFColors reports whether Prompts slides keep the PDF's own colours.
func (j *Job) PDFColors() bool {
	return j.Colors == ColorsPDF || (j.Colors != ColorsStyle && j.Freeform)
}

// Warnings lists what the user should check before generating.
func (j *Job) Warnings() []string {
	var w []string
	if j.Freeform {
		source := "the PDF's own paragraphs (each block of lines is a slide"
		if j.FromText {
			source = "your paragraphs (each block of lines between blank lines, or each long line, is a slide"
		}
		w = append(w, fmt.Sprintf("No “SLIDE 1:” markers found, so slides were split using %s, "+
			"long ones split to about %d lines). Remove or tidy any you don't want.", source, j.MaxLines))
	}
	if len(j.Unrecognized) > 0 {
		w = append(w, "Lines not recognised (skipped): "+strings.Join(j.Unrecognized, "; "))
	}
	if j.Mode == style.KindSlides {
		// Dry-run the "Back to" and image logic so problems show up here.
		seen := map[string]bool{"title": false}
		var unresolved []string
		for _, e := range j.Entries {
			switch e.Kind {
			case parse.KindTitle:
				seen["title"] = true
			case parse.KindPoint:
				seen[strings.ToLower(e.Label)] = true
			case parse.KindScripture:
				seen[strings.ToLower(e.Reference)] = true
			case parse.KindBackTo:
				if !seen[strings.ToLower(e.Ref)] {
					unresolved = append(unresolved, "Back to "+e.Ref)
				}
			}
		}
		w = append(w, pro.Report{UnresolvedBackTo: unresolved}.Warnings()...)
	}
	return w
}

// Build produces the .pro file.
func (j *Job) Build(st *style.Profile) ([]byte, pro.Report, error) {
	if st.Kind != j.Mode {
		return nil, pro.Report{}, fmt.Errorf("style %q is a %s style, but this is a %s conversion", st.Name, st.Kind, j.Mode)
	}
	if missing := st.Missing(); len(missing) > 0 {
		return nil, pro.Report{}, fmt.Errorf("style %q is missing templates: %s", st.Name, strings.Join(missing, ", "))
	}
	if j.TextColor != "" {
		// Build with a copy of the style whose normal text colour is the
		// chosen one, so the saved style (and any other download) is untouched.
		c := *st
		c.Settings.RegularColor = j.TextColor
		st = &c
	}
	if j.Mode == style.KindPrompts {
		data, err := pro.BuildPrompts(st, j.Prompts, j.Name, pro.PromptOptions{PDFColors: j.PDFColors(), RemoveAudienceLooks: j.RemoveLooks})
		return data, pro.Report{}, err
	}
	return pro.BuildSlides(st, j.Entries, j.Name, pro.SlideOptions{DefaultCopies: j.DefaultCopies, DisableCopies: j.DisableCopies, CenterScriptures: j.CenterVerses, RemoveAudienceLooks: j.RemoveLooks})
}

// NormalizeHex reads a colour typed as a hex code - "#FFFF00", "ffff00" or the
// short "#ff0" form, in any case - and returns it as "#RRGGBB". Empty input
// is not an error: it returns "", meaning "no colour chosen".
func NormalizeHex(s string) (string, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if h == "" {
		return "", nil
	}
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return "", fmt.Errorf("%q isn't a hex colour - use something like #FFFFFF", strings.TrimSpace(s))
	}
	for _, c := range h {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return "", fmt.Errorf("%q isn't a hex colour - use something like #FFFFFF", strings.TrimSpace(s))
		}
	}
	return "#" + strings.ToUpper(h), nil
}

// FileName turns a presentation name into a safe .pro file name.
func FileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Presentation"
	}
	r := strings.NewReplacer("/", "-", `\`, "-", ":", "-", "*", "", "?", "", `"`, "", "<", "", ">", "", "|", "-")
	return r.Replace(name) + ".pro"
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
