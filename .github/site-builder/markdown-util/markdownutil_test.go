package markdownutil_test

import (
	"testing"

	markdownutil "github.com/jeonghyeon-net/jeonghyeon.net/.github/site-builder/markdown-util"
)

// ExtractH1 tests

func TestExtractH1_Basic(t *testing.T) {
	src := []byte("# Hello World\n\nSome paragraph.")
	got := markdownutil.ExtractH1(src)
	if got != "Hello World" {
		t.Errorf("got %q, want %q", got, "Hello World")
	}
}

func TestExtractH1_NoH1(t *testing.T) {
	src := []byte("## Section\n\nSome paragraph.")
	got := markdownutil.ExtractH1(src)
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

func TestExtractH1_WithInlineBold(t *testing.T) {
	src := []byte("# Hello **World**\n\nSome paragraph.")
	got := markdownutil.ExtractH1(src)
	if got != "Hello World" {
		t.Errorf("got %q, want %q", got, "Hello World")
	}
}

// ExtractFirstParagraph tests

func TestExtractFirstParagraph_Basic(t *testing.T) {
	src := []byte("# Title\n\nThis is a paragraph.")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "This is a paragraph." {
		t.Errorf("got %q, want %q", got, "This is a paragraph.")
	}
}

func TestExtractFirstParagraph_WithBold(t *testing.T) {
	src := []byte("A paragraph with **bold** text.")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "A paragraph with bold text." {
		t.Errorf("got %q, want %q", got, "A paragraph with bold text.")
	}
}

func TestExtractFirstParagraph_WithLink(t *testing.T) {
	src := []byte("See [the docs](https://example.com) for more.")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "See the docs for more." {
		t.Errorf("got %q, want %q", got, "See the docs for more.")
	}
}

func TestExtractFirstParagraph_WithCodeSpan(t *testing.T) {
	src := []byte("Use `go build` to compile.")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "Use go build to compile." {
		t.Errorf("got %q, want %q", got, "Use go build to compile.")
	}
}

func TestExtractFirstParagraph_Empty(t *testing.T) {
	src := []byte("")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

func TestExtractFirstParagraph_HeadingOnly(t *testing.T) {
	src := []byte("# Just a heading")
	got := markdownutil.ExtractFirstParagraph(src)
	if got != "" {
		t.Errorf("got %q, want empty string", got)
	}
}

// MarkdownToStyledHTML tests

func TestMarkdownToStyledHTML(t *testing.T) {
	style := markdownutil.FontStyle{Face: "x", Size: 2}
	f := `<font face="x" size="2">`
	tests := []struct{ name, in, want string }{
		{"heading", "# T", `<h1><font face="x" size="5">T</font></h1>` + "\n"},
		{"font stays inside paragraph", "a **b**", "<p>" + f + "a <strong>b</strong></font></p>\n"},
		{"no font in code block", "```\nls\n```", "<pre><code>ls\n</code></pre>\n"},
		{"nested list", "- a\n  - b", "<ul>\n<li>" + f + "a</font>\n<ul>\n<li>" + f + "b</font></li>\n</ul>\n</li>\n</ul>\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := markdownutil.MarkdownToStyledHTML([]byte(tt.in), style)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}
