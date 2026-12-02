package web

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/rivers-church/propresenter-toolkit/internal/convert"
	"github.com/rivers-church/propresenter-toolkit/internal/parse"
	"github.com/rivers-church/propresenter-toolkit/internal/pb"
	"github.com/rivers-church/propresenter-toolkit/internal/pro"
	"github.com/rivers-church/propresenter-toolkit/internal/style"
	"github.com/rivers-church/propresenter-toolkit/internal/testpdf"
)

func newTestServer(t *testing.T, cfg Config) (*httptest.Server, *http.Client) {
	t.Helper()
	if cfg.Styles.Dir == "" {
		cfg.Styles = style.Store{Dir: t.TempDir()}
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	return ts, &http.Client{Jar: jar}
}

func upload(t *testing.T, c *http.Client, u string, fields map[string]string, fileField, fileName string, file []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile(fileField, fileName)
	_, _ = fw.Write(file)
	_ = mw.Close()
	resp, err := c.Post(u, mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func body(t *testing.T, r *http.Response) string {
	t.Helper()
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

// examplePro builds a .pro whose single cue is the default prompts style's
// body template - standing in for a real show file.
func examplePro(t *testing.T) []byte {
	t.Helper()
	var tmpl []byte
	for _, data := range style.Defaults() {
		p, _ := style.Parse(data)
		if p.Kind == style.KindPrompts {
			tmpl = p.Templates[style.RoleBody]
		}
	}
	cue := &pb.Cue{}
	if err := proto.Unmarshal(tmpl, cue); err != nil {
		t.Fatal(err)
	}
	data, err := proto.Marshal(&pb.Presentation{Name: "Example", Cues: []*pb.Cue{cue}})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestLearnStyleThenConvert(t *testing.T) {
	ts, c := newTestServer(t, Config{})

	// Style Manager: upload an example, pick the body slide, save.
	resp := upload(t, c, ts.URL+"/styles/new", map[string]string{"kind": "prompts"}, "pro", "Example.pro", examplePro(t))
	if !strings.Contains(resp.Request.URL.Path, "/styles/new/") {
		t.Fatalf("expected redirect to picker, got %s: %s", resp.Request.URL, body(t, resp))
	}
	pick := resp.Request.URL.String()
	body(t, resp)
	resp, _ = c.PostForm(pick+"/capture", url.Values{"cue": {"0"}, "role": {"body"}})
	if b := body(t, resp); !strings.Contains(b, "slide 1") {
		t.Fatalf("capture didn't register: %s", b)
	} else if n := strings.Count(b, `class="small picked"`); n != 1 {
		t.Fatalf("want exactly one highlighted role button, got %d", n)
	}
	resp, _ = c.PostForm(pick+"/save", url.Values{"name": {"Test Style"}, "regular_color": {"#FFFFFF"}, "emphasis_color": {"#00FF00"}, "highlight_bold": {"on"}})
	if b := body(t, resp); !strings.Contains(b, `Style &#34;Test Style&#34; saved.`) {
		t.Fatalf("save failed: %s", b)
	}

	// Convert: upload a PDF, review, download.
	pdf := testpdf.Build([]testpdf.Line{
		{testpdf.Regular("SLIDE 1:")},
		{testpdf.Regular("We are "), testpdf.Bold("SAVED")},
		{testpdf.Regular("SLIDE 2:")},
		{testpdf.Regular("By grace")},
	})
	resp = upload(t, c, ts.URL+"/convert", map[string]string{"mode": "prompts", "style_prompts": "Test Style", "name": "Sunday"}, "pdf", "notes.pdf", pdf)
	review := body(t, resp)
	if !strings.Contains(review, "2 slides found") || !strings.Contains(review, "We are SAVED") {
		t.Fatalf("review page wrong: %s", review)
	}
	token := strings.TrimPrefix(resp.Request.URL.Path, "/convert/")

	resp, _ = c.PostForm(ts.URL+"/convert/"+token+"/remove", url.Values{"idx": {"1"}})
	if b := body(t, resp); !strings.Contains(b, "1 slides found") {
		t.Fatalf("remove didn't work: %s", b)
	}

	resp, _ = c.PostForm(ts.URL+"/convert/"+token+"/download", nil)
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, `Sunday.pro`) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	p, err := pro.Parse([]byte(body(t, resp)))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.GetCues()) != 1 || p.GetName() != "Sunday" {
		t.Fatalf("got %d cues named %q", len(p.GetCues()), p.GetName())
	}
	rtfData := string(pro.SlideAction(p.GetCues()[0]).GetSlide().GetPresentation().GetBaseSlide().GetElements()[0].GetElement().GetText().GetRtfData())
	if !strings.Contains(rtfData, `\red0\green255\blue0`) {
		t.Errorf("emphasis color not applied: %s", rtfData)
	}
}

func TestPagesRender(t *testing.T) {
	ts, c := newTestServer(t, Config{})
	for _, path := range []string{"/", "/styles", "/styles/new", "/static/style.css", "/static/paste.js"} {
		resp, err := c.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d", path, resp.StatusCode)
		}
		body(t, resp)
	}
}

func TestBadUploads(t *testing.T) {
	ts, c := newTestServer(t, Config{})
	resp := upload(t, c, ts.URL+"/convert", map[string]string{"mode": "prompts", "style_prompts": "x"}, "pdf", "x.pdf", []byte("not a pdf"))
	if b := body(t, resp); !strings.Contains(b, "Couldn&#39;t read that PDF") {
		t.Errorf("bad PDF not reported: %s", b)
	}
	resp = upload(t, c, ts.URL+"/styles/new", map[string]string{"kind": "prompts"}, "pro", "x.pro", []byte{0xff, 0xff, 0xff})
	if b := body(t, resp); !strings.Contains(b, "not a ProPresenter 7 .pro file") {
		t.Errorf("bad .pro not reported: %s", b)
	}
	resp, _ = c.Get(ts.URL + "/convert/doesnotexist")
	if b := body(t, resp); !strings.Contains(b, "expired") {
		t.Errorf("missing session not reported: %s", b)
	}
}

func TestBasicAuth(t *testing.T) {
	ts, c := newTestServer(t, Config{Username: "team", Password: "secret"})
	resp, _ := c.Get(ts.URL + "/")
	body(t, resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("no credentials: status %d", resp.StatusCode)
	}
	req, _ := http.NewRequest("GET", ts.URL+"/", nil)
	req.SetBasicAuth("team", "secret")
	resp, _ = c.Do(req)
	body(t, resp)
	if resp.StatusCode != 200 {
		t.Errorf("with credentials: status %d", resp.StatusCode)
	}
}

// "Image:" rows are flagged in the table itself rather than in a notice at
// the top of the page.
func TestReviewHighlightsImageRows(t *testing.T) {
	ts, c := newTestServer(t, Config{})
	pdf := testpdf.Build([]testpdf.Line{
		{testpdf.Regular("Title: The Wall")},
		{testpdf.Regular("Image: A memorial stone")},
		{testpdf.Regular("POINT 1: Remember")},
	})
	var styleName string
	for _, data := range style.Defaults() {
		if p, _ := style.Parse(data); p.Kind == style.KindSlides {
			styleName = p.Name
		}
	}
	resp := upload(t, c, ts.URL+"/convert", map[string]string{"mode": "slides", "style_slides": styleName, "name": "x"}, "pdf", "n.pdf", pdf)
	html := body(t, resp)
	if !strings.Contains(html, `class="image-row"`) || !strings.Contains(html, "Image (add manually)") {
		t.Errorf("image row not highlighted/labelled:\n%s", html)
	}
	if strings.Contains(html, "Images skipped") || strings.Contains(html, "class=\"flash warn\"") {
		t.Errorf("unexpected notice at the top of the review page")
	}
	if n := strings.Count(html, `class="image-row"`); n != 1 {
		t.Errorf("%d image rows, want 1", n)
	}
}

func TestReviewReassign(t *testing.T) {
	srv, err := New(Config{Styles: style.Store{Dir: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	srv.jobs["tok"] = &jobSession{touched: time.Now(), job: &convert.Job{
		Mode: style.KindSlides, Name: "X", StyleName: "S",
		Entries: []parse.Entry{{Kind: parse.KindBackTo, Ref: "Point 1", Trigger: "A.W. Tozer “Hi.”"}},
	}}
	resp, _ := c.Get(ts.URL + "/convert/tok")
	if b := body(t, resp); !strings.Contains(b, `class="reassign"`) || !strings.Contains(b, `value="scripture"`) {
		t.Fatalf("review page has no reassign menu: %s", b)
	}
	resp, _ = c.PostForm(ts.URL+"/convert/tok/reassign", url.Values{"idx": {"0"}, "kind": {"scripture"}})
	if b := body(t, resp); !strings.Contains(b, "enter a reference") {
		t.Errorf("missing-reference error not shown: %s", b)
	}
	resp, _ = c.PostForm(ts.URL+"/convert/tok/reassign", url.Values{"idx": {"0"}, "kind": {"scripture"}, "ref": {"A.W. Tozer"}})
	if b := body(t, resp); !strings.Contains(b, "A.W. Tozer: “Hi.”") {
		t.Errorf("reassign didn't take: %s", b)
	}
}

// ------------------------------------------------------------- text input --

func seededServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	store := style.Store{Dir: t.TempDir()}
	if err := store.Seed(style.Defaults()); err != nil {
		t.Fatal(err)
	}
	return newTestServer(t, Config{Styles: store})
}

type filePart struct {
	name string
	data []byte
}

// postConvert submits the Convert form as a browser does: multipart, with an
// empty file part for any file input left unchosen.
func postConvert(t *testing.T, c *http.Client, base string, fields map[string]string, files map[string]filePart) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, field := range []string{"pdf", "textfile"} {
		f := files[field]
		fw, _ := mw.CreateFormFile(field, f.name)
		_, _ = fw.Write(f.data)
	}
	_ = mw.Close()
	resp, err := c.Post(base+"/convert", mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func textFields(mode, text string) map[string]string {
	return map[string]string{
		"source": "text", "mode": mode, "text": text, "name": "Sunday", "max_lines": "7", "colors": "auto",
		"style_prompts": "Message (Prompts)", "style_slides": "2026-09-27 (Slides)",
	}
}

func TestConvertFormOffersText(t *testing.T) {
	ts, c := newTestServer(t, Config{})
	resp, _ := c.Get(ts.URL + "/")
	b := body(t, resp)
	for _, want := range []string{"Convert a message", `name="source" value="pdf" checked`, `name="source" value="text"`,
		`<textarea id="text" name="text"`, `name="textfile"`, `name="pdf"`} {
		if !strings.Contains(b, want) {
			t.Errorf("Convert page lacks %q", want)
		}
	}
}

// Pasting a SLIDE script gives the review page, and downloading it highlights
// the **bold** word in the style's emphasis colour.
func TestConvertPastedPromptsScript(t *testing.T) {
	ts, c := seededServer(t)
	text := "Notes\nSLIDE 1:\nWe are **SAVED**\nSLIDE 2:\nBy grace\n"
	resp := postConvert(t, c, ts.URL, textFields("prompts", text), nil)
	review := body(t, resp)
	if !strings.Contains(review, "2 slides found") || !strings.Contains(review, "We are SAVED") || strings.Contains(review, "**") {
		t.Fatalf("review page wrong: %s", review)
	}
	token := strings.TrimPrefix(resp.Request.URL.Path, "/convert/")
	resp, _ = c.PostForm(ts.URL+"/convert/"+token+"/download", nil)
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "Sunday.pro") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	p, err := pro.Parse([]byte(body(t, resp)))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.GetCues()) != 2 {
		t.Fatalf("got %d cues, want 2", len(p.GetCues()))
	}
	rtfData := string(pro.SlideAction(p.GetCues()[0]).GetSlide().GetPresentation().GetBaseSlide().GetElements()[0].GetElement().GetText().GetRtfData())
	if !strings.Contains(rtfData, `\cf2 SAVED`) || strings.Contains(rtfData, `\cf2 We`) {
		t.Errorf("only the bold word should be highlighted: %s", rtfData)
	}
}

func TestConvertPastedFreeformNotes(t *testing.T) {
	ts, c := seededServer(t)
	text := "He is the God of process.\n\nHe holds the whole story in his hands.\n"
	resp := postConvert(t, c, ts.URL, textFields("prompts", text), nil)
	review := body(t, resp)
	if !strings.Contains(review, "2 slides found") || !strings.Contains(review, "your paragraphs") || strings.Contains(review, "the PDF") {
		t.Errorf("free-form text review wrong: %s", review)
	}
}

func TestConvertPastedOutline(t *testing.T) {
	ts, c := seededServer(t)
	text := "Title: The Wall\n\nPOINT 1: Remember\nEphesians 2:1-10 (NIV)\nFor it is by grace you have been saved.\n"
	resp := postConvert(t, c, ts.URL, textFields("slides", text), nil)
	review := body(t, resp)
	if !strings.Contains(review, "3 slides found") || !strings.Contains(review, "Ephesians 2:1-10 NIV") {
		t.Fatalf("outline review wrong: %s", review)
	}
	token := strings.TrimPrefix(resp.Request.URL.Path, "/convert/")
	resp, _ = c.PostForm(ts.URL+"/convert/"+token+"/download", nil)
	p, err := pro.Parse([]byte(body(t, resp)))
	if err != nil || len(p.GetCues()) < 3 {
		t.Fatalf("download: %d cues, %v", len(p.GetCues()), err)
	}
}

// A chosen file is used instead of the box. (The old PDF form, with no source
// field at all, is exercised by TestLearnStyleThenConvert and TestBadUploads.)
func TestConvertTextFileBeatsPastedText(t *testing.T) {
	ts, c := seededServer(t)
	files := map[string]filePart{"textfile": {"notes.txt", []byte("\xef\xbb\xbfFrom the file.\r\n")}}
	resp := postConvert(t, c, ts.URL, textFields("prompts", "Pasted words."), files)
	review := body(t, resp)
	if !strings.Contains(review, "From the file.") || strings.Contains(review, "Pasted words.") {
		t.Errorf("file should win over the box: %s", review)
	}
}

// A plain urlencoded post (not what a browser sends, but what curl does) works.
func TestConvertTextUrlencoded(t *testing.T) {
	ts, c := seededServer(t)
	v := url.Values{}
	for k, val := range textFields("prompts", "Just one paragraph.") {
		v.Set(k, val)
	}
	resp, _ := c.PostForm(ts.URL+"/convert", v)
	if b := body(t, resp); !strings.Contains(b, "1 slides found") {
		t.Errorf("urlencoded text post failed: %s", b)
	}
}

// When text can't be converted the form comes back with the text in it, so a
// long message isn't lost.
func TestConvertTextErrorsKeepTheText(t *testing.T) {
	ts, c := seededServer(t)
	cases := []struct {
		name    string
		mode    string
		text    string
		tweak   func(map[string]string)
		files   map[string]filePart
		wantMsg string
	}{
		{"no style chosen", "prompts", "Keep me.", func(f map[string]string) { f["style_prompts"] = "" }, nil, "Choose a style first"},
		{"outline without labels", "slides", "Keep me.\nNo labels here.", nil, nil, "Couldn&#39;t read that text"},
		{"not UTF-8 file", "prompts", "Keep me.", nil, map[string]filePart{"textfile": {"w.txt", []byte("It\x92s")}}, "UTF-8"},
	}
	for _, tc := range cases {
		fields := textFields(tc.mode, tc.text)
		fields["name"] = "Kept Name"
		fields["max_lines"] = "9"
		if tc.tweak != nil {
			tc.tweak(fields)
		}
		resp := postConvert(t, c, ts.URL, fields, tc.files)
		b := body(t, resp)
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", tc.name, resp.StatusCode)
		}
		for _, want := range []string{tc.wantMsg, ">" + tc.text + "</textarea>", `value="Kept Name"`, `value="9"`, `name="source" value="text" checked`} {
			if !strings.Contains(b, want) {
				t.Errorf("%s: page lacks %q", tc.name, want)
			}
		}
		if tc.mode == "slides" && !strings.Contains(b, `name="mode" value="slides" checked`) {
			t.Errorf("%s: mode not kept", tc.name)
		}
	}
}

func TestConvertTextEmpty(t *testing.T) {
	ts, c := seededServer(t)
	for _, text := range []string{"", "  \r\n \t\n"} {
		resp := postConvert(t, c, ts.URL, textFields("prompts", text), nil)
		if b := body(t, resp); resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(b, "no text to convert") {
			t.Errorf("%q: status %d, page: %s", text, resp.StatusCode, b)
		}
	}
}

// Text is untrusted: it is escaped when the form is shown again and in the
// review table.
func TestConvertTextIsEscaped(t *testing.T) {
	ts, c := seededServer(t)
	evil := `<script>alert(1)</script>`
	fields := textFields("prompts", evil)
	fields["style_prompts"] = ""
	b := body(t, postConvert(t, c, ts.URL, fields, nil))
	if strings.Contains(b, evil) || !strings.Contains(b, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("form redisplay isn't escaping the text: %s", b)
	}
	b = body(t, postConvert(t, c, ts.URL, textFields("prompts", evil), nil))
	if strings.Contains(b, evil) || !strings.Contains(b, "&lt;script&gt;") {
		t.Errorf("review page isn't escaping the text: %s", b)
	}
}

func TestConvertUnknownSource(t *testing.T) {
	ts, c := seededServer(t)
	fields := textFields("prompts", "x")
	fields["source"] = "carrier-pigeon"
	if b := body(t, postConvert(t, c, ts.URL, fields, nil)); !strings.Contains(b, "Choose PDF or Text.") {
		t.Errorf("unknown source not reported: %s", b)
	}
}

// A body over the limit is refused with a message saying so, for a pasted
// text and for a PDF, rather than "choose a file first".
func TestConvertUploadTooLarge(t *testing.T) {
	old := maxUpload
	maxUpload = 1 << 10
	t.Cleanup(func() { maxUpload = old })
	ts, c := seededServer(t)

	b := body(t, postConvert(t, c, ts.URL, textFields("prompts", strings.Repeat("word ", 1000)), nil))
	if !strings.Contains(b, "too large") {
		t.Errorf("oversized text not refused: %s", b)
	}
	resp := upload(t, c, ts.URL+"/convert", map[string]string{"mode": "prompts", "style_prompts": "Message (Prompts)"}, "pdf", "big.pdf", bytes.Repeat([]byte("x"), 4096))
	if b := body(t, resp); !strings.Contains(b, "too large") || strings.Contains(b, "choose a file first") {
		t.Errorf("oversized PDF not refused: %s", b)
	}
}

// With JavaScript off nothing may be hidden by the markup alone: the text
// fields, the Slides style and the redisplayed form all have to be usable.
func TestConvertFormWorksWithoutJavaScript(t *testing.T) {
	ts, c := seededServer(t)
	hidden := regexp.MustCompile(`<[a-z]+[^>]* hidden[ >]`)
	b := body(t, mustGet(t, c, ts.URL+"/"))
	if m := hidden.FindString(b); m != "" {
		t.Errorf("the page hides something in its markup: %s", m)
	}
	fields := textFields("slides", "no labels here")
	if m := hidden.FindString(body(t, postConvert(t, c, ts.URL, fields, nil))); m != "" {
		t.Errorf("the redisplayed form hides something in its markup: %s", m)
	}
}

func mustGet(t *testing.T, c *http.Client, u string) *http.Response {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// The message box keeps bold from a rich paste through a script the page
// loads; the conversion itself runs in the browser (see paste.js), so here we
// only pin that it is wired up and served.
func TestConvertPageLoadsPasteScript(t *testing.T) {
	ts, c := newTestServer(t, Config{})
	page := body(t, mustGet(t, c, ts.URL+"/"))
	if !strings.Contains(page, `<script src="/static/paste.js"></script>`) || !strings.Contains(page, `id="text"`) {
		t.Errorf("Convert page doesn't load the paste script for the message box")
	}
	resp := mustGet(t, c, ts.URL+"/static/paste.js")
	js := body(t, resp)
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("paste.js served as %q", ct)
	}
	if !strings.Contains(js, "getElementById('text')") || !strings.Contains(js, "'paste'") {
		t.Errorf("paste.js doesn't hook the message box's paste event")
	}
}

// ------------------------------------------------------ review text colour --

// convertPasted pastes a one-slide script and returns the review token.
func convertPasted(t *testing.T, c *http.Client, base string) (token, review string) {
	t.Helper()
	resp := postConvert(t, c, base, textFields("prompts", "SLIDE 1:\nHello world\n"), nil)
	review = body(t, resp)
	return strings.TrimPrefix(resp.Request.URL.Path, "/convert/"), review
}

func downloadRTF(t *testing.T, c *http.Client, base, token string, form url.Values) (string, *http.Response) {
	t.Helper()
	resp, err := c.PostForm(base+"/convert/"+token+"/download", form)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Header.Get("Content-Type") != "application/octet-stream" {
		return "", resp
	}
	p, err := pro.Parse([]byte(body(t, resp)))
	if err != nil {
		t.Fatal(err)
	}
	return string(pro.SlideAction(p.GetCues()[0]).GetSlide().GetPresentation().GetBaseSlide().GetElements()[0].GetElement().GetText().GetRtfData()), resp
}

func TestReviewOffersTextColour(t *testing.T) {
	ts, c := seededServer(t)
	_, review := convertPasted(t, c, ts.URL)
	for _, want := range []string{`name="text_color"`, `placeholder="#FFFFFF"`, `pattern="#?([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})"`} {
		if !strings.Contains(review, want) {
			t.Errorf("review page lacks %q", want)
		}
	}
}

func TestDownloadWithTextColour(t *testing.T) {
	ts, c := seededServer(t)
	token, _ := convertPasted(t, c, ts.URL)

	rtfWhite, _ := downloadRTF(t, c, ts.URL, token, url.Values{})
	if !strings.Contains(rtfWhite, `{\colortbl;\red255\green255\blue255;`) {
		t.Errorf("no colour chosen should leave the style's white: %s", rtfWhite)
	}
	for _, typed := range []string{"12ab34", "#12AB34", " #12ab34 "} {
		rtf, _ := downloadRTF(t, c, ts.URL, token, url.Values{"text_color": {typed}})
		if !strings.Contains(rtf, `{\colortbl;\red18\green171\blue52;`) {
			t.Errorf("text_color %q not applied: %s", typed, rtf)
		}
	}
	// The choice is for that download only: asking again with the box empty
	// goes back to the style's colour.
	if again, _ := downloadRTF(t, c, ts.URL, token, url.Values{"text_color": {""}}); !strings.Contains(again, `{\colortbl;\red255\green255\blue255;`) {
		t.Errorf("an empty colour box should mean the style's colour: %s", again)
	}
}

func TestDownloadRejectsBadTextColour(t *testing.T) {
	ts, c := seededServer(t)
	token, _ := convertPasted(t, c, ts.URL)
	for _, bad := range []string{"banana", "#12345", "#GGGGGG"} {
		_, resp := downloadRTF(t, c, ts.URL, token, url.Values{"text_color": {bad}})
		if resp.Header.Get("Content-Disposition") != "" {
			t.Errorf("%q: a file was downloaded", bad)
			continue
		}
		// Back on the review page with a notice, not a broken file.
		if resp.Request.URL.Path != "/convert/"+token {
			t.Errorf("%q: ended at %s, want the review page", bad, resp.Request.URL.Path)
		}
		if b := body(t, resp); !strings.Contains(b, "hex colour") || !strings.Contains(b, "slides found") {
			t.Errorf("%q: the review page should say what's wrong: %s", bad, b)
		}
	}
}
