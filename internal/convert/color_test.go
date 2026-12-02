package convert

import (
	"strings"
	"testing"

	"github.com/rivers-church/propresenter-toolkit/internal/style"
)

func TestNormalizeHex(t *testing.T) {
	for in, want := range map[string]string{
		"#FFFF00":    "#FFFF00",
		"ffff00":     "#FFFF00",
		"  #12ab34 ": "#12AB34",
		"#fa0":       "#FFAA00",
		"0f0":        "#00FF00",
		"":           "",
		"   ":        "",
		"#":          "",
	} {
		if got, err := NormalizeHex(in); err != nil || got != want {
			t.Errorf("NormalizeHex(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"red", "#ggg", "#12345", "#1234567", "#12 345", "##FFFFFF", "0xFFFFFF", "#ffff0g"} {
		if got, err := NormalizeHex(in); err == nil {
			t.Errorf("NormalizeHex(%q) = %q, want an error", in, got)
		} else if !strings.Contains(err.Error(), "hex colour") {
			t.Errorf("NormalizeHex(%q) error %q doesn't say what's wanted", in, err)
		}
	}
}

func defaultStyle(t *testing.T, kind style.Kind) *style.Profile {
	t.Helper()
	for _, data := range style.Defaults() {
		if p, err := style.Parse(data); err == nil && p.Kind == kind {
			return p
		}
	}
	t.Fatalf("no default %s style", kind)
	return nil
}

// The colour chosen on the review page replaces the style's normal text
// colour, for Prompts and for Slides; highlighted words keep the style's
// highlight colour, and the saved style itself is left alone.
func TestBuildTextColor(t *testing.T) {
	const white, custom = `{\colortbl;\red255\green255\blue255;`, `{\colortbl;\red18\green171\blue52;`

	st := messageStyle(t)
	before := st.Settings.RegularColor
	job, err := ParseText("SLIDE 1:\nHello **bold** world\n", style.KindPrompts, Options{Style: st})
	if err != nil {
		t.Fatal(err)
	}
	job.Name = "Colour"
	data, _, err := job.Build(st)
	if err != nil {
		t.Fatal(err)
	}
	if s := rtfOf(t, data, 0); !strings.Contains(s, white) {
		t.Errorf("default text colour should be the style's white: %s", s)
	}

	job.TextColor = "#12AB34"
	data, _, err = job.Build(st)
	if err != nil {
		t.Fatal(err)
	}
	s := rtfOf(t, data, 0)
	if !strings.Contains(s, custom) || !strings.Contains(s, `\cf1 Hello`) || strings.Contains(s, white) {
		t.Errorf("Prompts text should be the chosen colour: %s", s)
	}
	if !strings.Contains(s, `\cf2 bold`) {
		t.Errorf("a highlighted word should keep the emphasis colour: %s", s)
	}
	if st.Settings.RegularColor != before {
		t.Errorf("Build changed the style's text colour from %q to %q", before, st.Settings.RegularColor)
	}

	sl := defaultStyle(t, style.KindSlides)
	sjob, err := ParseText("Title: Hello there\nPOINT 1: A point\nJohn 3:16 (NIV)\nFor God so loved the world\n", style.KindSlides, Options{})
	if err != nil {
		t.Fatal(err)
	}
	sjob.Name = "Colour"
	data, _, err = sjob.Build(sl)
	if err != nil {
		t.Fatal(err)
	}
	if s := rtfOf(t, data, 0); !strings.Contains(s, white) {
		t.Errorf("default Slides text colour should be the style's white: %s", s)
	}
	sjob.TextColor = "#12AB34"
	data, _, err = sjob.Build(sl)
	if err != nil {
		t.Fatal(err)
	}
	// Title, point and scripture (reference and verse) all take the colour.
	for cue := 0; cue < 3; cue++ {
		if s := rtfOf(t, data, cue); !strings.Contains(s, custom) || strings.Contains(s, white) {
			t.Errorf("Slides cue %d should use the chosen colour: %s", cue, s)
		}
	}
}
