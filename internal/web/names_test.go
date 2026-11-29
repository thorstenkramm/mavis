package web

import (
	"bytes"
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/thorstenkramm/mavis/internal/content"
	"github.com/thorstenkramm/mavis/internal/render"
)

func TestSplitName(t *testing.T) {
	tests := []struct {
		name string
		head string
		tail string
	}{
		{name: "README.md", head: "README.md"},
		{name: "", head: ""},
		{name: strings.Repeat("a", 12), head: strings.Repeat("a", 12)},
		// Just above the threshold the tail is half of the name.
		{name: "abcdefghijklm", head: "abcdefg", tail: "hijklm"},
		{name: "reference-guide.md", head: "reference", tail: "-guide.md"},
		// From 28 characters on, the tail has its full 14 characters.
		{name: strings.Repeat("a", 13) + strings.Repeat("b", 14), head: strings.Repeat("a", 13) + "b", tail: strings.Repeat("b", 13)},
		{name: strings.Repeat("a", 14) + strings.Repeat("b", 14), head: strings.Repeat("a", 14), tail: strings.Repeat("b", 14)},
		{name: strings.Repeat("a", 15) + strings.Repeat("b", 14), head: strings.Repeat("a", 15), tail: strings.Repeat("b", 14)},
		{
			name: "20250515_Technische_und_organisatorische_Massnahmen_dimedis.md",
			head: "20250515_Technische_und_organisatorische_Massnah", tail: "men_dimedis.md",
		},
		{
			name: "20250515_Technische_und_organisatorische_Massnahmen_dimedis.pdf",
			head: "20250515_Technische_und_organisatorische_Massnahm", tail: "en_dimedis.pdf",
		},
		// Multi-byte characters count once and are never cut in half.
		{name: strings.Repeat("ä", 20) + strings.Repeat("ö", 14), head: strings.Repeat("ä", 20), tail: strings.Repeat("ö", 14)},
		{name: strings.Repeat("文", 30), head: strings.Repeat("文", 16), tail: strings.Repeat("文", 14)},
		{name: strings.Repeat("ä", 12), head: strings.Repeat("ä", 12)},
		// A space on either side of the split belongs to exactly one part.
		{name: strings.Repeat("a", 20) + " " + strings.Repeat("b", 13), head: strings.Repeat("a", 20), tail: " " + strings.Repeat("b", 13)},
		{name: strings.Repeat("a", 19) + " " + strings.Repeat("b", 14), head: strings.Repeat("a", 19) + " ", tail: strings.Repeat("b", 14)},
		// A combining mark stays with its base character.
		{name: strings.Repeat("a", 20) + "e\u0301" + strings.Repeat("b", 13), head: strings.Repeat("a", 20), tail: "e\u0301" + strings.Repeat("b", 13)},
		{name: strings.Repeat("a", 19) + "e\u0301\u0302" + strings.Repeat("b", 13), head: strings.Repeat("a", 19), tail: "e\u0301\u0302" + strings.Repeat("b", 13)},
		// A joined emoji sequence is not separated at its joiner.
		{name: strings.Repeat("a", 19) + "👩\u200d💻" + strings.Repeat("b", 12), head: strings.Repeat("a", 19), tail: "👩\u200d💻" + strings.Repeat("b", 12)},
		{name: strings.Repeat("a", 19) + "👩\u200d💻" + strings.Repeat("b", 13), head: strings.Repeat("a", 19), tail: "👩\u200d💻" + strings.Repeat("b", 13)},
		// A name of marks only has no safe boundary and stays whole.
		{name: strings.Repeat("\u0301", 40), head: strings.Repeat("\u0301", 40)},
	}
	for _, test := range tests {
		parts := splitName(test.name)
		if parts.Head != test.head || parts.Tail != test.tail {
			t.Errorf("splitName(%q) = %q + %q, want %q + %q", test.name, parts.Head, parts.Tail, test.head, test.tail)
		}
		if parts.Head+parts.Tail != test.name || !utf8.ValidString(parts.Head) || !utf8.ValidString(parts.Tail) {
			t.Errorf("splitName(%q) does not preserve the name: %q + %q", test.name, parts.Head, parts.Tail)
		}
	}
}

var navigationLinkPattern = regexp.MustCompile(`<a class="navigation-link" href="[^"]*"(?: aria-current="page")? title="([^"]*)" aria-label="([^"]*)">` +
	`<img [^>]*>(?:<span class="navigation-name">([^<]*)</span>|` +
	`<span class="navigation-name navigation-name-split"><span class="navigation-name-head">([^<]+)</span><span class="navigation-name-tail">([^<]+)</span></span>)</a>`)

func TestFileBrowserNamesCarryFullNameAndSplit(t *testing.T) {
	const longFile = "20250515_Technische_und_organisatorische_Massnahmen_dimedis.md"
	const longFolder = "A folder whose name is clearly longer than the limit"
	const special = `Tom & Jerry's notes for the quarterly review.md`
	root := t.TempDir()
	writeWebFile(t, root, "archive/"+longFile, "# TOMs\n")
	writeWebFile(t, root, "archive/short.md", "# Short\n")
	writeWebFile(t, root, "archive/"+special, "# Special\n")
	writeWebFile(t, root, "archive/"+longFolder+"/inner.md", "# Inner\n")
	handler := newWebHandler(t, root, render.NewRenderer(), nil)

	page := requestWeb(handler, "/archive/short.md").Body.String()
	found := map[string][2]string{}
	for _, match := range navigationLinkPattern.FindAllStringSubmatch(page, -1) {
		title, label := html.UnescapeString(match[1]), html.UnescapeString(match[2])
		head, tail := html.UnescapeString(match[3]+match[4]), html.UnescapeString(match[5])
		if title != label || head+tail != title {
			t.Errorf("entry title %q, label %q, spans %q + %q disagree", title, label, head, tail)
		}
		found[title] = [2]string{head, tail}
	}
	want := map[string][2]string{
		"archive":  {"archive", ""},
		"short.md": {"short.md", ""},
		longFile:   {"20250515_Technische_und_organisatorische_Massnah", "men_dimedis.md"},
		longFolder: {"A folder whose name is clearly longer ", "than the limit"},
		special:    {`Tom & Jerry's notes for the quart`, "erly review.md"},
	}
	if len(found) != len(want) || strings.Count(page, `class="navigation-link"`) != len(want) {
		t.Fatalf("file-browser entries = %v, want %d matching entries:\n%s", found, len(want), page)
	}
	for name, parts := range want {
		if found[name] != parts {
			t.Errorf("entry %q spans = %q, want %q", name, found[name], parts)
		}
	}

	response := requestWeb(handler, navigationPath+"?path=archive")
	var body navigationResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Entries) != 4 {
		t.Fatalf("navigation entries = %+v", body.Entries)
	}
	for _, entry := range body.Entries {
		parts, known := want[entry.Name]
		if !known || entry.Head != parts[0] || entry.Tail != parts[1] || entry.Head+entry.Tail != entry.Name {
			t.Errorf("navigation entry %q = %q + %q, want %q", entry.Name, entry.Head, entry.Tail, parts)
		}
	}
	if !strings.Contains(response.Body.String(), `"name":"short.md","head":"short.md","tail":""`) {
		t.Fatalf("short names must carry an empty tail: %s", response.Body.String())
	}
}

func TestNavigationEscapesNonportableFilename(t *testing.T) {
	const name = `Tom & "Jerry" <draft>.md`
	pages, err := parsePages()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := pages.ExecuteTemplate(&out, "navigation-item", content.NavigationItem{Name: name, URL: "/file"}); err != nil {
		t.Fatal(err)
	}
	m := navigationLinkPattern.FindStringSubmatch(out.String())
	if m == nil || html.UnescapeString(m[1]) != name || html.UnescapeString(m[2]) != name || html.UnescapeString(m[4]+m[5]) != name {
		t.Fatalf("incorrectly escaped navigation entry: %s", out.String())
	}
}
