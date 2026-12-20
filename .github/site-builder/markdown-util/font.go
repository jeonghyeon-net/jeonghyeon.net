package markdownutil

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// FontStyle describes the FONT elements placed around text. HTML 4.01 allows FONT
// only around inline content, so it goes inside every paragraph, item, and cell.
type FontStyle struct {
	Face      string
	Size      int
	Color     string // text color; empty inherits from BODY
	LinkColor string // link color; empty inherits from BODY
	Small     bool   // one step smaller, for a size between two FONT sizes
}

// Tag returns the opening FONT tag.
func (s FontStyle) Tag(size int, color string) string {
	tag := `<font face="` + string(util.EscapeHTML([]byte(s.Face))) + `" size="` + strconv.Itoa(size) + `"`
	if color != "" {
		tag += ` color="` + color + `"`
	}
	return tag + ">"
}

var kindFont = ast.NewNodeKind("Font")

type fontNode struct {
	ast.BaseInline
	open, close string
}

func (n *fontNode) Kind() ast.NodeKind            { return kindFont }
func (n *fontNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type fontTransformer struct{ style FontStyle }

func (t fontTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	tags := map[ast.Node]string{}
	small := map[ast.Node]bool{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || n.FirstChild() == nil {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindParagraph, ast.KindTextBlock, extast.KindTableCell:
			tags[n] = t.style.Tag(t.style.Size, t.style.Color)
			small[n] = t.style.Small
		case ast.KindHeading:
			size := max(6-n.(*ast.Heading).Level, 3)
			tags[n] = t.style.Tag(size, t.style.Color)
		case ast.KindLink:
			if t.style.LinkColor != "" {
				tags[n] = `<font color="` + t.style.LinkColor + `">`
			}
		}
		return ast.WalkContinue, nil
	})
	for n, tag := range tags {
		font := &fontNode{open: tag, close: "</font>"}
		if small[n] {
			font.open, font.close = tag+"<small>", "</small></font>"
		}
		for c := n.FirstChild(); c != nil; {
			next := c.NextSibling()
			font.AppendChild(font, c)
			c = next
		}
		n.AppendChild(n, font)
	}
}

type fontRenderer struct{}

func (fontRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindFont, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(n.(*fontNode).open)
		} else {
			_, _ = w.WriteString(n.(*fontNode).close)
		}
		return ast.WalkContinue, nil
	})
}

// MarkdownToStyledHTML converts Markdown to HTML 4.01 Transitional with FONT styling.
func MarkdownToStyledHTML(source []byte, style FontStyle) (string, error) {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.Linkify, extension.Strikethrough, extension.TaskList,
			extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
		),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(fontTransformer{style}, 1000))),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(fontRenderer{}, 100))),
	)
	var buf bytes.Buffer
	if err := md.Convert(source, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// InlineHTML converts a single line of Markdown to HTML without a paragraph.
func InlineHTML(line string) (string, error) {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(line), &buf); err != nil {
		return "", err
	}
	html := strings.TrimSpace(buf.String())
	return strings.TrimSuffix(strings.TrimPrefix(html, "<p>"), "</p>"), nil
}
