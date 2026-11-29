package render

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const (
	alertTypeAttribute  = "data-alert"
	alertTitleAttribute = "data-alert-title"
	alertTitleClass     = "markdown-alert-title"
)

// alertMarker matches the complete first line of a GitLab alert block quote.
var alertMarker = regexp.MustCompile(`(?i)^\[!(note|tip|important|caution|warning)\](?:[ \t]+(.*))?$`)

var alertTitles = map[string]string{
	"note":      "Note",
	"tip":       "Tip",
	"important": "Important",
	"caution":   "Caution",
	"warning":   "Warning",
}

type alertOption struct{}

// WithAlerts returns the parser option that recognizes GitLab alert blocks.
// A recognized block quote loses its marker line and gains a leading bold
// title paragraph, so every renderer that understands block quotes and
// paragraphs presents the alert without knowing about it.
func WithAlerts() parser.Option {
	return alertOption{}
}

func (alertOption) SetParserOption(config *parser.Config) {
	config.BlockParsers = append(config.BlockParsers, util.Prioritized(alertOpener{parser.NewParagraphParser()}, 50))
	config.ASTTransformers = append(config.ASTTransformers, util.Prioritized(alertTitleTransformer{}, 200))
}

// Consume the marker as its own block: the following quoted line starts a fresh
// Markdown block, including indented code and reference definitions.
type alertOpener struct{ parser.BlockParser }

func (alertOpener) Trigger() []byte { return []byte{'['} }

func (alertOpener) Open(parent ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	quote, ok := parent.(*ast.Blockquote)
	line, segment := reader.PeekLine()
	if !ok || quote.FirstChild() != nil || bytes.IndexByte(reader.Source()[quote.Pos():segment.Start], '\n') >= 0 {
		return nil, parser.NoChildren
	}
	match := alertMarker.FindSubmatch(bytes.TrimSpace(line))
	if match == nil {
		return nil, parser.NoChildren
	}
	kind := strings.ToLower(string(match[1]))
	title := strings.TrimSpace(string(match[2]))
	if title == "" {
		title = alertTitles[kind]
	}
	quote.SetAttributeString(alertTypeAttribute, kind)
	quote.SetAttributeString(alertTitleAttribute, title)
	reader.AdvanceToEOL()
	// Goldmark allows an unquoted lazy continuation only after a paragraph.
	// Seed an empty one when the next line omits a quote prefix; Goldmark then
	// decides whether that line actually continues it or opens a sibling block.
	if segment.Stop < len(reader.Source()) && missingQuotePrefix(reader.Source()[segment.Stop:], quote) {
		return ast.NewParagraph(), parser.NoChildren
	}
	return ast.NewTextBlock(), parser.NoChildren
}

func missingQuotePrefix(next []byte, quote ast.Node) bool {
	for n := quote; n != nil; n = n.Parent() {
		if n.Kind() != ast.KindBlockquote {
			continue
		}
		next = bytes.TrimLeft(next, " \t")
		if len(next) == 0 || next[0] != '>' {
			return true
		}
		next = next[1:]
	}
	return false
}

func (p alertOpener) Continue(node ast.Node, r text.Reader, ctx parser.Context) parser.State {
	if ast.IsParagraph(node) {
		return p.BlockParser.Continue(node, r, ctx)
	}
	return parser.Close
}

func (p alertOpener) Close(node ast.Node, r text.Reader, ctx parser.Context) {
	if ast.IsParagraph(node) {
		p.BlockParser.Close(node, r, ctx)
		return
	}
	node.Parent().RemoveChild(node.Parent(), node)
}

// alertTitleTransformer inserts the title once inline parsing is complete;
// the inline pass cannot visit a paragraph that already has inline children.
type alertTitleTransformer struct{}

func (alertTitleTransformer) Transform(document *ast.Document, _ text.Reader, _ parser.Context) {
	// Titles are inserted after the walk so it never visits them.
	titles := map[ast.Node]string{}
	var quotes []ast.Node
	err := ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Kind() != ast.KindBlockquote {
			return ast.WalkContinue, nil
		}
		if title, ok := alertTitle(node); ok {
			titles[node] = title
			quotes = append(quotes, node)
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		// The walker above never fails; an alert without a title is still an alert.
		return
	}
	for _, quote := range quotes {
		// A raw string is escaped on output but never read as Markdown.
		label := ast.NewString([]byte(titles[quote]))
		label.SetRaw(true)
		strong := ast.NewEmphasis(2)
		strong.AppendChild(strong, label)
		paragraph := ast.NewParagraph()
		paragraph.SetAttributeString("class", []byte(alertTitleClass))
		paragraph.AppendChild(paragraph, strong)
		if first := quote.FirstChild(); first != nil {
			quote.InsertBefore(quote, first, paragraph)
		} else {
			quote.AppendChild(quote, paragraph)
		}
	}
}

func alertKind(node ast.Node) (string, bool) {
	return stringAttribute(node, alertTypeAttribute)
}

func alertTitle(node ast.Node) (string, bool) {
	return stringAttribute(node, alertTitleAttribute)
}

func stringAttribute(node ast.Node, name string) (string, bool) {
	value, ok := node.AttributeString(name)
	if !ok {
		return "", false
	}
	text, ok := value.(string)
	return text, ok
}

// alertRenderer writes alerts as titled notes and other block quotes as
// ordinary quotations.
type alertRenderer struct{}

func newAlertRenderer() renderer.NodeRenderer {
	return alertRenderer{}
}

func (alertRenderer) RegisterFuncs(registrar renderer.NodeRendererFuncRegisterer) {
	registrar.Register(ast.KindBlockquote, renderAlert)
}

func renderAlert(writer util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	kind, alert := alertKind(node)
	var output string
	switch {
	case alert && entering:
		output = `<div class="markdown-alert markdown-alert-` + kind + `" role="note">` + "\n"
		if title, ok := alertTitle(node); ok && title != alertTitles[kind] {
			output += `<p class="markdown-alert-type">` + alertTitles[kind] + "</p>\n"
		}
	case alert:
		output = "</div>\n"
	case entering:
		output = "<blockquote>\n"
	default:
		output = "</blockquote>\n"
	}
	if _, err := writer.WriteString(output); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, nil
}
