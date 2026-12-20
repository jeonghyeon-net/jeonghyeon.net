package mdtohtml

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/webp"

	markdownutil "github.com/jeonghyeon-net/jeonghyeon.net/.github/site-builder/markdown-util"
)

// Pages use only elements and attributes defined by HTML 4.01 Transitional.
// https://www.w3.org/TR/html4/loose.dtd
const (
	doctype = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">`

	groundColor = "#f8f4ec"
	inkColor    = "#2c2520" // text
	quietColor  = "#857767" // secondary text
	accentColor = "#b8482a" // links in articles
	softColor   = "#d0c2ae" // underlines in lists, where the link text has its own color
	lineColor   = "#ddd2c2"
	codeColor   = "#efe8db"

	listWidth   = "480"
	recentPosts = 5 // posts on the home page
)

// quietFont is for secondary text: descriptions, labels, the footer.
func quietFont(cfg markdownutil.SiteConfig) markdownutil.FontStyle {
	return markdownutil.FontStyle{Face: cfg.Font, Size: 2, Color: quietColor, LinkColor: quietColor}
}

// articleFont is 15px: size 4 (18px) made one step smaller.
func articleFont(cfg markdownutil.SiteConfig) markdownutil.FontStyle {
	return markdownutil.FontStyle{Face: cfg.Font, Size: 4, Small: true}
}

var (
	titleRe = regexp.MustCompile(`(?s)^\s*<h1[^>]*>(.*?)</h1>`)
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	// logoRe matches the site logo in the header.
	logoRe = regexp.MustCompile(`<img src="/([^":]+)" alt="([^"]*)">`)
	// imageRe matches a paragraph that holds only a local image.
	imageRe = regexp.MustCompile(`<p><font[^>]*><small><img src="([^":]+)" alt="([^"]*)"></small></font></p>`)
	// iconRe matches an image at the start of a home page entry.
	iconRe = regexp.MustCompile(`^<img src="([^"]+)" alt="[^"]*">\s*`)
	linkRe = regexp.MustCompile(`(?s)<a href="([^"]*)">(.*?)</a>`)

	preRe  = regexp.MustCompile(`(?s)<pre>.*?</pre>\n?`)
	nestRe = regexp.MustCompile(`<(/?)(?:ul|ol|blockquote)\b`)
	// childLinkRe matches a list item that links to a page below the current one.
	childLinkRe = regexp.MustCompile(`^(?:[-*]|\d+\.) \[(.+)\]\(([^):]+)\)$`)
)

// column centers content. The cell width acts as a maximum, so it shrinks on
// narrow screens.
func column(width, attrs, content string) string {
	return `<table align="center" border="0" cellspacing="0" cellpadding="8"` + attrs + `><tr><td width="` + escapeAttr(width) + `">` + "\n" + content + "\n</td></tr></table>\n"
}

// gap is vertical space.
func gap(height int) string {
	return `<table border="0" cellspacing="0" cellpadding="0"><tr><td height="` + strconv.Itoa(height) + `"></td></tr></table>` + "\n"
}

// line is a thin horizontal rule. HR has no color attribute in HTML 4.01.
const line = `<table width="100%" border="0" cellspacing="0" cellpadding="0"><tr><td bgcolor="` + lineColor + `" height="1"></td></tr></table>` + "\n"

// colorLinks gives link text its own color, so that only the underline uses the
// link color of the page.
func colorLinks(html, color string) string {
	return linkRe.ReplaceAllString(html, `<a href="$1"><font color="`+color+`">$2</font></a>`)
}

func centered(html string) string {
	return strings.ReplaceAll(html, "<p>", `<p align="center">`)
}

func footerBlock(footerHTML string) string {
	links := strings.TrimSpace(strings.NewReplacer("<hr>", "", " | ", " &nbsp;&nbsp; ").Replace(footerHTML))
	return gap(36) + line + gap(12) + centered(links)
}

// logo sets the width of the logo in the header, which is an image at the site
// root. It returns false when the header has no such image.
func logo(contentDir, headerHTML string, width int) (img, header string, ok bool) {
	m := logoRe.FindStringSubmatch(headerHTML)
	if m == nil {
		return "", headerHTML, false
	}
	w, h, err := imageSize(contentDir, m[1])
	if err != nil {
		return "", headerHTML, false
	}
	img = fmt.Sprintf(`<img src="/%s" alt="%s" width="%d" height="%d" border="0">`, m[1], m[2], width, (h*width+w/2)/w)
	return img, strings.Replace(headerHTML, m[0], img, 1), true
}

func imageSize(dir, src string) (width, height int, err error) {
	name, err := url.PathUnescape(src)
	if err != nil {
		return 0, 0, err
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	size, err := webp.DecodeConfig(f)
	return size.Width, size.Height, err
}

// layoutPage picks the layout of a page: home, list of child pages, or article.
// It returns the link color for BODY and the contents of BODY.
func layoutPage(cfg markdownutil.SiteConfig, contentDir, slashRel string, src []byte, meta markdownutil.PostMeta, headerHTML, bodyHTML, footerHTML string) (link, body string, err error) {
	if slashRel == "index.md" {
		body, err = homePage(cfg, contentDir, string(src), headerHTML)
		return softColor, column(listWidth, "", body+footerBlock(footerHTML)), err
	}

	_, header, _ := logo(contentDir, headerHTML, 48)
	header = gap(12) + centered(strings.TrimSpace(strings.ReplaceAll(header, "<hr>", ""))) + gap(12)
	title := ""
	if m := titleRe.FindStringSubmatch(bodyHTML); m != nil {
		title = tagRe.ReplaceAllString(m[1], "")
		bodyHTML = bodyHTML[len(m[0]):]
	}

	pageDir := filepath.Dir(filepath.Join(contentDir, filepath.FromSlash(slashRel)))
	_, rest, _ := strings.Cut(strings.TrimSpace(string(src)), "\n")
	entries, err := childPages(cfg, pageDir, "", rest)
	if err != nil {
		return "", "", err
	}
	if len(entries) > 0 {
		list := header + label(cfg, "h1", title, "") + strings.Join(entries, "")
		return softColor, column(listWidth, "", list+footerBlock(footerHTML)), nil
	}

	bodyHTML = fitImages(cfg, pageDir, bodyHTML) + seriesNavHTML(cfg, contentDir, slashRel)
	date := ""
	if meta.Date != "" {
		date = `<p align="center">` + quietFont(cfg).Tag(2, quietColor) + showDate(meta.Date) + "</font></p>\n"
	}
	return accentColor, column(cfg.Width, "", header+`<h1 align="center">`+quietFont(cfg).Tag(5, inkColor)+"<small>"+title+"</small></font></h1>\n"+date+gap(16)) +
		articleBody(cfg, bodyHTML) + column(cfg.Width, "", footerBlock(footerHTML)), nil
}

// label is a small heading with a line below it.
func label(cfg markdownutil.SiteConfig, tag, text, more string) string {
	html := `<table width="100%" border="0" cellspacing="0" cellpadding="0"><tr><td><` + tag + ">" + quietFont(cfg).Tag(2, quietColor) + text + "</font></" + tag + "></td>"
	if more != "" {
		html += `<td align="right">` + quietFont(cfg).Tag(2, quietColor) + colorLinks(more, quietColor) + "</font></td>"
	}
	return html + "</tr></table>\n" + line
}

// entry is one item of a list: an image beside a title and its details.
func entry(cfg markdownutil.SiteConfig, image, href, title, extra, details string) string {
	link := func(html string) string {
		if href == "" {
			return html
		}
		return `<a href="` + href + `">` + html + "</a>"
	}
	html := gap(14) + `<table width="100%" border="0" cellspacing="0" cellpadding="0"><tr>`
	if image != "" {
		html += `<td width="74" valign="top">` + link(`<img src="`+image+`" alt="" width="60" height="60" border="0">`) + "</td>"
	}
	html += `<td valign="top">` + quietFont(cfg).Tag(3, inkColor) + "<b>" + colorLinks(link(title), inkColor) + "</b></font>"
	if extra != "" {
		html += " " + quietFont(cfg).Tag(2, quietColor) + colorLinks(extra, quietColor) + "</font>"
	}
	if details != "" {
		html += "<br>" + quietFont(cfg).Tag(2, quietColor) + colorLinks(details, quietColor) + "</font>"
	}
	return html + "</td></tr></table>\n"
}

// childPages renders a Markdown list made only of links to child pages as
// entries. It returns none for any other content.
func childPages(cfg markdownutil.SiteConfig, pageDir, hrefPrefix, list string) ([]string, error) {
	var entries []string
	for _, item := range strings.Split(strings.TrimSpace(list), "\n") {
		m := childLinkRe.FindStringSubmatch(item)
		if m == nil || strings.HasPrefix(m[2], "/") {
			return nil, nil
		}
		dir := filepath.Join(pageDir, filepath.FromSlash(m[2]))
		src, err := os.ReadFile(filepath.Join(dir, "index.md"))
		if err != nil {
			return nil, nil
		}
		meta, err := markdownutil.LoadPostMeta(dir)
		if err != nil {
			return nil, err
		}
		href, image := escapeAttr(hrefPrefix+m[2]), ""
		if meta.Image != "" {
			image = escapeAttr(hrefPrefix + m[2] + meta.Image)
		}
		details := escapeHTML(describe(src, meta))
		if meta.Date != "" {
			details += "<br>" + showDate(meta.Date)
		}
		entries = append(entries, entry(cfg, image, href, escapeHTML(m[1]), "", details))
	}
	return entries, nil
}

// showDate formats a YYYY-MM-DD date for reading.
func showDate(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return escapeHTML(date)
	}
	return t.Format("2006년 1월 2일")
}

// describe returns the description of a page: the one written for it, or its
// first paragraph on one line.
func describe(src []byte, meta markdownutil.PostMeta) string {
	if meta.Description != "" {
		return meta.Description
	}
	return strings.Join(strings.Fields(markdownutil.ExtractFirstParagraph(src)), " ")
}

// homePage shows the logo and the introduction, then the recent posts and each
// h2 section, whose list items become entries and nested items their details.
func homePage(cfg markdownutil.SiteConfig, contentDir, src, headerHTML string) (string, error) {
	sections := strings.Split(strings.TrimSpace(src), "\n## ")
	name, intro, _ := strings.Cut(sections[0], "\n")
	heading := quietFont(cfg).Tag(5, inkColor) + escapeHTML(strings.TrimPrefix(name, "# ")) + "</font>"
	if img, _, ok := logo(contentDir, headerHTML, 72); ok {
		heading = img
	}
	font := quietFont(cfg)
	font.Size = 3
	intro, err := markdownutil.MarkdownToStyledHTML([]byte(intro), font)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(gap(20) + `<h1 align="center">` + heading + "</h1>\n" + centered(intro) + gap(20))
	labels := 0
	addLabel := func(text, more string) {
		if labels++; labels > 1 {
			b.WriteString(gap(24))
		}
		b.WriteString(label(cfg, "h2", escapeHTML(text), more))
	}

	if posts, err := os.ReadFile(filepath.Join(contentDir, "posts", "index.md")); err == nil {
		name, list, _ := strings.Cut(strings.TrimSpace(string(posts)), "\n")
		entries, err := childPages(cfg, filepath.Join(contentDir, "posts"), "/posts/", list)
		if err != nil {
			return "", err
		}
		if len(entries) > 0 {
			more := ""
			if len(entries) > recentPosts {
				entries, more = entries[:recentPosts], `<a href="/posts/">전체 보기</a>`
			}
			addLabel(strings.TrimPrefix(name, "# "), more)
			b.WriteString(strings.Join(entries, ""))
		}
	}

	for _, section := range sections[1:] {
		name, section, _ := strings.Cut(section, "\n")
		addLabel(name, "")
		var head string
		var details []string
		flush := func() {
			if head == "" {
				return
			}
			image, href, title, extra := "", "", head, ""
			if icon := iconRe.FindStringSubmatch(title); icon != nil {
				image, title = icon[1], title[len(icon[0]):]
			}
			if loc := linkRe.FindStringSubmatchIndex(title); loc != nil && loc[0] == 0 {
				href, extra, title = title[loc[2]:loc[3]], strings.TrimSpace(title[loc[1]:]), title[loc[4]:loc[5]]
			}
			b.WriteString(entry(cfg, image, href, title, extra, strings.Join(details, "<br>")))
			head, details = "", nil
		}
		for _, item := range strings.Split(strings.TrimSpace(section), "\n") {
			text := strings.TrimSpace(item)
			if text == "" {
				continue
			}
			html, err := markdownutil.InlineHTML(strings.TrimPrefix(text, "- "))
			if err != nil {
				return "", err
			}
			if strings.HasPrefix(item, " ") {
				details = append(details, html)
				continue
			}
			flush()
			head = html
		}
		flush()
	}
	return b.String(), nil
}

// fitImages centers each image in an article at its own size, or narrower when
// the column is narrower. Files named *@2x.webp are Retina images, shown at half size.
func fitImages(cfg markdownutil.SiteConfig, pageDir, html string) string {
	return imageRe.ReplaceAllStringFunc(html, func(paragraph string) string {
		m := imageRe.FindStringSubmatch(paragraph)
		width, _, err := imageSize(pageDir, m[1])
		if err != nil {
			return paragraph
		}
		if strings.HasSuffix(m[1], "@2x.webp") {
			width /= 2
		}
		if column, err := strconv.Atoi(cfg.Width); err == nil {
			width = min(width, column)
		}
		return `<table align="center" border="0" cellspacing="0" cellpadding="0"><tr><td width="` + strconv.Itoa(width) + `"><p><img src="` + m[1] +
			`" alt="` + m[2] + `" width="100%"></p></td></tr></table>`
	})
}

// articleBody gives each top-level code block its own panel, so that a long line
// of code never widens the text around it.
func articleBody(cfg markdownutil.SiteConfig, html string) string {
	html = strings.NewReplacer(
		"<table>", `<table width="100%" border="0" frame="hsides" rules="rows" cellspacing="0" cellpadding="8">`,
		"<tr>\n", "<tr align=\"center\">\n",
	).Replace(html)

	var b strings.Builder
	text := func(part string) {
		if part = strings.TrimSpace(part); part != "" {
			b.WriteString(column(cfg.Width, "", part))
		}
	}
	start := 0
	for _, loc := range preRe.FindAllStringIndex(html, -1) {
		depth := 0
		for _, m := range nestRe.FindAllStringSubmatch(html[start:loc[0]], -1) {
			if m[1] == "" {
				depth++
			} else {
				depth--
			}
		}
		if depth != 0 {
			continue // inside a list or quote: cannot be split out
		}
		text(html[start:loc[0]])
		b.WriteString(column(cfg.Width, ` bgcolor="`+codeColor+`"`, strings.TrimSpace(html[loc[0]:loc[1]])))
		start = loc[1]
	}
	text(html[start:])
	return b.String()
}
