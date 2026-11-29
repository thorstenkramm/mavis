package render

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type parsedQuote struct {
	alert bool
	kind  string
	text  string
}

// parseQuotes describes every block quote in source in document order.
func parseQuotes(t *testing.T, source string) []parsedQuote {
	t.Helper()
	data := []byte(source)
	document := NewMarkdown().Parser().Parse(text.NewReader(data))
	var quotes []parsedQuote
	err := ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != ast.KindBlockquote {
			return ast.WalkContinue, nil
		}
		kind, alert := alertKind(node)
		var parts []string
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			parts = append(parts, plainText(child, data))
		}
		quotes = append(quotes, parsedQuote{alert: alert, kind: kind, text: strings.Join(parts, " | ")})
		return ast.WalkContinue, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return quotes
}

func TestAlertRecognition(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []parsedQuote
	}{
		{name: "note", source: "> [!note]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "note", text: "Note | Body."}}},
		{name: "tip", source: "> [!tip]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "tip", text: "Tip | Body."}}},
		{name: "important", source: "> [!important]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "important", text: "Important | Body."}}},
		{name: "caution", source: "> [!caution]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "caution", text: "Caution | Body."}}},
		{name: "warning", source: "> [!warning]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "warning", text: "Warning | Body."}}},
		{name: "upper case", source: "> [!NOTE]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "note", text: "Note | Body."}}},
		{name: "mixed case", source: "> [!Important]\n> Body.\n", want: []parsedQuote{{alert: true, kind: "important", text: "Important | Body."}}},
		{name: "custom title", source: "> [!warning] Data deletion\n> Gone.\n", want: []parsedQuote{{alert: true, kind: "warning", text: "Data deletion | Gone."}}},
		{name: "custom title is not Markdown", source: "> [!tip] **Bold** [link](x.md)\n> Body.\n", want: []parsedQuote{{alert: true, kind: "tip", text: "**Bold** [link](x.md) | Body."}}},
		{name: "trailing space after marker", source: "> [!note]   \n> Body.\n", want: []parsedQuote{{alert: true, kind: "note", text: "Note | Body."}}},
		{name: "marker only", source: "> [!note]\n", want: []parsedQuote{{alert: true, kind: "note", text: "Note"}}},
		{name: "body after blank quote line", source: "> [!caution]\n>\n> Body.\n", want: []parsedQuote{{alert: true, kind: "caution", text: "Caution | Body."}}},
		{
			name:   "bold paragraph and ordered list",
			source: "> [!IMPORTANT]\n> **Summary**\n>\n> 1. First\n> 2. Second\n",
			want:   []parsedQuote{{alert: true, kind: "important", text: "Important | Summary | FirstSecond"}},
		},
		{name: "lazy continuation", source: "> [!note]\nBody.\n", want: []parsedQuote{{alert: true, kind: "note", text: "Note | Body."}}},
		{name: "unknown type", source: "> [!danger]\n> Body.\n", want: []parsedQuote{{text: "[!danger] Body."}}},
		{name: "no space before title", source: "> [!note]Title\n> Body.\n", want: []parsedQuote{{text: "[!note]Title Body."}}},
		{name: "marker on a later line", source: "> Intro.\n> [!note]\n", want: []parsedQuote{{text: "Intro. [!note]"}}},
		{name: "marker in a later paragraph", source: "> Intro.\n>\n> [!note]\n", want: []parsedQuote{{text: "Intro. | [!note]"}}},
		{name: "marker outside a quote", source: "[!note]\nBody.\n", want: nil},
		{name: "escaped marker", source: "> \\[!note]\n> Body.\n", want: []parsedQuote{{text: "\\[!note] Body."}}},
		{name: "ordinary quote", source: "> Just a quote.\n", want: []parsedQuote{{text: "Just a quote."}}},
		{name: "inside a list item", source: "- Item\n\n  > [!tip]\n  > Body.\n", want: []parsedQuote{{alert: true, kind: "tip", text: "Tip | Body."}}},
		{
			name:   "two alerts",
			source: "> [!note]\n> One.\n\n> [!warning] Two\n> Three.\n",
			want:   []parsedQuote{{alert: true, kind: "note", text: "Note | One."}, {alert: true, kind: "warning", text: "Two | Three."}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseQuotes(t, test.source)
			if len(got) != len(test.want) {
				t.Fatalf("quotes = %+v, want %+v", got, test.want)
			}
			for index := range got {
				if got[index] != test.want[index] {
					t.Errorf("quote %d = %+v, want %+v", index, got[index], test.want[index])
				}
			}
		})
	}
}

func TestAlertTitleIsALeadingBoldParagraph(t *testing.T) {
	source := []byte("> [!note] Read me\n> Body.\n")
	document := NewMarkdown().Parser().Parse(text.NewReader(source))
	quote := document.FirstChild()
	title, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok {
		t.Fatalf("first child = %T, want paragraph", quote.FirstChild())
	}
	class, _ := title.AttributeString("class")
	if value, ok := class.([]byte); !ok || string(value) != alertTitleClass {
		t.Fatalf("title class = %v", class)
	}
	strong, ok := title.FirstChild().(*ast.Emphasis)
	if !ok || strong.Level != 2 {
		t.Fatalf("title child = %#v, want strong emphasis", title.FirstChild())
	}
	label, ok := strong.FirstChild().(*ast.String)
	if !ok || string(label.Value) != "Read me" || !label.IsRaw() {
		t.Fatalf("title label = %#v", strong.FirstChild())
	}
}

func TestAlertHTML(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		want     []string
		unwanted []string
	}{
		{
			name:   "default title",
			source: "> [!IMPORTANT]\n> Read this first.\n",
			want: []string{
				"<div class=\"markdown-alert markdown-alert-important\" role=\"note\">\n" +
					"<p class=\"markdown-alert-title\"><strong>Important</strong></p>\n<p>Read this first.</p>\n</div>",
			},
			unwanted: []string{"[!", "<blockquote"},
		},
		{
			name:   "custom title",
			source: "> [!warning] Data deletion\n> This cannot be undone.\n",
			want: []string{
				`<div class="markdown-alert markdown-alert-warning" role="note">`,
				`<p class="markdown-alert-type">Warning</p>`,
				`<p class="markdown-alert-title"><strong>Data deletion</strong></p>`,
				"<p>This cannot be undone.</p>",
			},
			unwanted: []string{"[!"},
		},
		{
			name:     "a later marker is ordinary body text",
			source:   "> [!warning] First title\n>\n> [!tip] Second title\n> Body\n",
			want:     []string{`markdown-alert-warning`, `<strong>First title</strong>`, `[!tip] Second title`},
			unwanted: []string{`markdown-alert-tip`},
		},
		{
			name:   "body starts with an indented code block",
			source: "> [!tip]\n>     line of code\n",
			want:   []string{"<pre><code>line of code\n</code></pre>"},
		},
		{
			name:     "body starts with a link definition",
			source:   "> [!note]\n> [guide]: /setup.md\n>\n> [guide]\n",
			want:     []string{`<a href="/setup.md"`, `>guide</a>`},
			unwanted: []string{"[guide]:"},
		},
		{
			name:   "structured body",
			source: "> [!IMPORTANT]\n> **Das Wichtigste**\n>\n> 1. Eins\n> 2. Zwei\n",
			want:   []string{"<p><strong>Das Wichtigste</strong></p>", "<ol>", "<li>Eins</li>", "<li>Zwei</li>", "</ol>\n</div>"},
		},
		{
			name:     "title markup is text",
			source:   "> [!tip] <script>alert(1)</script> **bold** &amp; \\* [x](y)\n> Body.\n",
			want:     []string{`<strong>&lt;script&gt;alert(1)&lt;/script&gt; **bold** &amp;amp; \* [x](y)</strong>`},
			unwanted: []string{"<script", "<strong>bold</strong>", "<a "},
		},
		{
			name:     "ordinary quote",
			source:   "> Just a quote.\n",
			want:     []string{"<blockquote>\n<p>Just a quote.</p>\n</blockquote>"},
			unwanted: []string{"markdown-alert"},
		},
		{
			name:     "unknown type",
			source:   "> [!danger]\n> Body.\n",
			want:     []string{"<blockquote>", "[!danger]", "Body."},
			unwanted: []string{"markdown-alert"},
		},
		{
			name:     "escaped marker stays literal",
			source:   "> \\[!note]\n> Body.\n",
			want:     []string{"<blockquote>\n<p>[!note]\nBody.</p>\n</blockquote>"},
			unwanted: []string{"markdown-alert"},
		},
		{
			name:     "marker outside a quote",
			source:   "[!note]\n",
			want:     []string{"<p>[!note]</p>"},
			unwanted: []string{"markdown-alert"},
		},
		{
			name:     "nested quote in an alert",
			source:   "> [!note]\n> > Quoted.\n",
			want:     []string{`markdown-alert-note`, "<blockquote>\n<p>Quoted.</p>\n</blockquote>\n</div>"},
			unwanted: []string{"[!"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document, err := Render([]byte(test.source), "doc.md", nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range test.want {
				if !strings.Contains(document.HTML, want) {
					t.Errorf("HTML does not contain %q:\n%s", want, document.HTML)
				}
			}
			for _, unwanted := range test.unwanted {
				if strings.Contains(document.HTML, unwanted) {
					t.Errorf("HTML contains %q:\n%s", unwanted, document.HTML)
				}
			}
		})
	}
}

func TestAlertsDoNotChangeTheTableOfContents(t *testing.T) {
	plain, err := Render([]byte("# Title\n\n## Section\n"), "doc.md", nil)
	if err != nil {
		t.Fatal(err)
	}
	withAlerts, err := Render([]byte("# Title\n\n> [!note] Heads up\n> Body.\n\n## Section\n\n> [!warning]\n> More.\n"), "doc.md", nil)
	if err != nil {
		t.Fatal(err)
	}
	if withAlerts.Title != "Title" || len(withAlerts.TOC) != 1 || len(withAlerts.TOC[0].Children) != 1 {
		t.Fatalf("TOC = %+v, title = %q", withAlerts.TOC, withAlerts.Title)
	}
	if want, got := plain.TOC[0].Children[0], withAlerts.TOC[0].Children[0]; want.Title != got.Title || want.Fragment != got.Fragment || len(got.Children) != 0 {
		t.Fatalf("TOC entry changed: %+v != %+v", want, got)
	}
}

func TestSanitizerAllowsOnlyAlertAttributes(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`<div class="markdown-alert markdown-alert-note" role="note">x</div>`, `<div class="markdown-alert markdown-alert-note" role="note">x</div>`},
		{`<p class="markdown-alert-title">x</p>`, `<p class="markdown-alert-title">x</p>`},
		{`<div class="markdown-alert markdown-alert-danger">x</div>`, `<div>x</div>`},
		{`<div class="markdown-alert markdown-alert-note sidebar">x</div>`, `<div>x</div>`},
		{`<div class="sidebar" role="navigation">x</div>`, `<div>x</div>`},
		{`<div role="note alert">x</div>`, `<div>x</div>`},
		{`<p class="markdown-alert-title topbar" role="note">x</p>`, `<p>x</p>`},
		{`<p class="skip-link">x</p>`, `<p>x</p>`},
		{`<span class="markdown-alert-title">x</span>`, `<span>x</span>`},
	}
	for _, test := range tests {
		if got := NewSanitizer().Sanitize(test.input); got != test.want {
			t.Errorf("Sanitize(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
