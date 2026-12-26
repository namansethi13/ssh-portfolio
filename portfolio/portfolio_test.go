package portfolio

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"ssh-portfolio/api"
)

func TestHTMLToText(t *testing.T) {
	got := htmlToText("a &amp; b\r\n<br>\r\nif x < 3:\r\n<ul style=\"x\">\r\n  <li>one</li>\r\n  <li>two</li>\r\n</ul>\r\n<br>\r\nend")
	want := "a & b\n\nif x < 3:\n\n- one\n- two\n\nend"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// press sends a key and runs the resulting command, if any.
func press(m tea.Model, key tea.KeyPressMsg) tea.Model {
	m, cmd := m.Update(key)
	if cmd != nil {
		m, _ = m.Update(cmd())
	}
	return m
}

func screen(m tea.Model) string {
	return ansi.Strip(m.View().Content)
}

var (
	left  = tea.KeyPressMsg{Code: tea.KeyLeft}
	right = tea.KeyPressMsg{Code: 'l', Text: "l"}
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	retry = tea.KeyPressMsg{Code: 'r', Text: "r"}
)

func TestSwitchTabsAndRetry(t *testing.T) {
	fail := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		w.Write([]byte(`[{"role":"SDE","company":"Acme","period":"2026","description":["Built things"]}]`))
	}))
	defer srv.Close()

	var m tea.Model = NewModel(api.NewClient(srv.URL))
	m = press(m, right)
	if !strings.Contains(screen(m), "Couldn't load") {
		t.Fatalf("expected an error, got:\n%s", screen(m))
	}

	fail = false
	m = press(m, retry)
	if !strings.Contains(screen(m), "SDE @ Acme") {
		t.Fatalf("expected experience, got:\n%s", screen(m))
	}

	m = press(m, right)
	if strings.Contains(screen(m), "SDE @ Acme") {
		t.Fatalf("expected projects, got:\n%s", screen(m))
	}

	m, cmd := m.Update(left)
	if cmd != nil || !strings.Contains(screen(m), "SDE @ Acme") {
		t.Fatalf("expected experience without reloading, got:\n%s", screen(m))
	}
}

func TestLateResponseDoesNotReplaceCurrentPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"role":"SDE","company":"Acme"}]`))
	}))
	defer srv.Close()

	var m tea.Model = NewModel(api.NewClient(srv.URL))
	m, cmd := m.Update(right)
	m = press(m, right)
	m, _ = m.Update(cmd())
	if strings.Contains(screen(m), "SDE @ Acme") {
		t.Fatalf("expected projects, got:\n%s", screen(m))
	}
}

func TestOpenPostAndGoBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/blog/hello/" {
			w.Write([]byte(`{"title":"Hello","url":"hello","sections":[
				{"id":5,"section_type":"image","image":"/media/a.jpg","alt_text":"a JSX component"}]}`))
			return
		}
		w.Write([]byte(`[{"title":"Hello","url":"hello"}]`))
	}))
	defer srv.Close()

	var m tea.Model = NewModel(api.NewClient(srv.URL))
	for range 4 {
		m = press(m, right)
	}
	m = press(m, enter)
	if !strings.Contains(screen(m), "[image: a JSX component]") {
		t.Fatalf("expected the post, got:\n%s", screen(m))
	}
	if !strings.Contains(screen(m), siteURL+"/go/image/5") {
		t.Fatalf("expected a link to the image, got:\n%q", m.View().Content)
	}

	m = press(m, esc)
	if !strings.Contains(screen(m), "> Hello") {
		t.Fatalf("expected the post list, got:\n%s", screen(m))
	}
}

func TestLinksAreClickable(t *testing.T) {
	tests := []struct{ in, target, text string }{
		{`see https://a.com/x.`, "https://a.com/x", "see https://a.com/x."},
		{`(https://a.com/x)`, "https://a.com/x", "(https://a.com/x)"},
		{`https://a.com/x_(y)`, "https://a.com/x_(y)", "https://a.com/x_(y)"},
		{`<a class="b" href="https://a.com/?p=1&amp;q=2">my <b>site</b></a>!`, "https://a.com/?p=1&q=2", "my site (https://a.com/?p=1&q=2)!"},
		{`<a href='/blog/x'>post</a>`, siteURL + "/blog/x", "post (" + siteURL + "/blog/x)"},
	}
	for _, tt := range tests {
		got := htmlToText(tt.in)
		if strings.ReplaceAll(ansi.Strip(got), urlHyphen, "-") != tt.text {
			t.Errorf("%s: text %q, want %q", tt.in, ansi.Strip(got), tt.text)
		}
		if !strings.Contains(got, "\x1b]8;;"+tt.target+"\x07") {
			t.Errorf("%s: no link to %s in %q", tt.in, tt.target, got)
		}
	}
	if got := htmlToText(`<a href="javascript:alert(1)">x</a>`); got != "x" {
		t.Errorf("unsafe link kept: %q", got)
	}
}

// Terminals that don't know the underline color code, like the macOS one, read
// the 5 in "58;5;n" as "blink".
func TestNoUnderlineColor(t *testing.T) {
	m := NewModel(api.NewClient("http://localhost"))
	if got := m.View().Content; strings.Contains(got, "58;") {
		t.Errorf("underline color in %q", got)
	}
}

func TestURLsStayOnOneLine(t *testing.T) {
	url := "https://a.com/some-long-path"
	got := ansi.Strip(textContent([]string{link("GitHub", url)}).text(30))
	if !strings.Contains(got, "\n"+url) {
		t.Errorf("URL is broken up:\n%s", got)
	}
}
