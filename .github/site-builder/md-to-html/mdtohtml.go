package mdtohtml

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jeonghyeon-net/jeonghyeon.net/.github/site-builder/internal/sitepath"
	markdownutil "github.com/jeonghyeon-net/jeonghyeon.net/.github/site-builder/markdown-util"
)

var seriesPrefixRe = regexp.MustCompile(`^\d{2}-`)

// escapeHTML replaces &, <, > with HTML entities.
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// escapeAttr additionally escapes double-quotes for use in HTML attributes.
func escapeAttr(s string) string {
	s = escapeHTML(s)
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}

// relPathToURL converts a relative markdown path to an absolute URL.
// index.md -> siteURL + "/"
// 404.md   -> siteURL + "/404.html"
// posts/my-post/index.md -> siteURL + "/posts/my-post/"
func relPathToURL(relPath, siteURL string) string {
	slash := filepath.ToSlash(relPath)

	if slash == "index.md" {
		return siteURL + "/"
	}
	if slash == "404.md" {
		return siteURL + "/404.html"
	}
	// Remove trailing /index.md
	slash = strings.TrimSuffix(slash, "/index.md")
	return siteURL + "/" + slash + "/"
}

// pageTemplate builds a full HTML page.
func pageTemplate(cfg markdownutil.SiteConfig, title, description, pageURL, siteURL, imageURL, link, body string) string {
	var b strings.Builder
	b.WriteString(doctype + "\n<html lang=\"" + escapeAttr(cfg.Lang) + "\">\n<head>\n")
	b.WriteString("  <meta http-equiv=\"Content-Type\" content=\"text/html; charset=utf-8\">\n")
	b.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("  <meta name=\"theme-color\" content=\"" + groundColor + "\">\n")
	b.WriteString("  <meta name=\"description\" content=\"" + escapeAttr(description) + "\">\n")
	b.WriteString("  <meta name=\"author\" content=\"" + escapeAttr(cfg.Author) + "\">\n")
	b.WriteString("  <meta property=\"og:title\" content=\"" + escapeAttr(title) + "\">\n")
	b.WriteString("  <meta property=\"og:description\" content=\"" + escapeAttr(description) + "\">\n")
	b.WriteString("  <meta property=\"og:url\" content=\"" + escapeAttr(pageURL) + "\">\n")
	b.WriteString("  <meta property=\"og:type\" content=\"website\">\n")
	b.WriteString("  <meta property=\"og:site_name\" content=\"" + escapeAttr(cfg.Name) + "\">\n")
	if imageURL != "" {
		b.WriteString("  <meta property=\"og:image\" content=\"" + escapeAttr(imageURL) + "\">\n")
		b.WriteString("  <meta name=\"twitter:card\" content=\"summary_large_image\">\n")
		b.WriteString("  <meta name=\"twitter:image\" content=\"" + escapeAttr(imageURL) + "\">\n")
	} else {
		b.WriteString("  <meta name=\"twitter:card\" content=\"summary\">\n")
	}
	b.WriteString("  <meta name=\"twitter:title\" content=\"" + escapeAttr(title) + "\">\n")
	b.WriteString("  <meta name=\"twitter:description\" content=\"" + escapeAttr(description) + "\">\n")
	b.WriteString("  <title>" + escapeHTML(title) + "</title>\n")
	b.WriteString("  <link rel=\"canonical\" href=\"" + escapeAttr(pageURL) + "\">\n")
	b.WriteString("  <link rel=\"alternate\" type=\"application/rss+xml\" title=\"" + escapeAttr(cfg.Name) + "\" href=\"" + escapeAttr(siteURL) + "/feed.xml\">\n")
	b.WriteString("  <meta name=\"naver-site-verification\" content=\"f73475deafb4e1d4078595eb2f85688ef17ca83c\">\n")
	b.WriteString("  <meta name=\"msvalidate.01\" content=\"F886743B6BEC1975804AFAF0B7D1F5A8\">\n")
	b.WriteString("  <link rel=\"icon\" href=\"/favicon.ico\">\n")
	b.WriteString("</head>\n<body bgcolor=\"" + groundColor + "\" text=\"" + inkColor + "\" link=\"" + link + "\" vlink=\"" + link + "\">\n")
	b.WriteString(body)
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

// pageMeta loads the index.yaml next to a page. The one at the site root is the
// site configuration, so pages there have none.
func pageMeta(contentDir, mdPath string) (markdownutil.PostMeta, error) {
	dir := filepath.Dir(mdPath)
	if filepath.Clean(dir) == filepath.Clean(contentDir) {
		return markdownutil.PostMeta{}, nil
	}
	return markdownutil.LoadPostMeta(dir)
}

// copyFile copies src to dst, creating any necessary parent directories.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// seriesPostTitle reads the H1 from a series post's index.md.
// Falls back to converting the directory name to title case.
func seriesPostTitle(dirPath string) string {
	data, err := os.ReadFile(filepath.Join(dirPath, "index.md"))
	if err != nil {
		return seriesDirTitle(filepath.Base(dirPath))
	}
	h1 := markdownutil.ExtractH1(data)
	if h1 == "" {
		return seriesDirTitle(filepath.Base(dirPath))
	}
	return h1
}

// seriesDirTitle strips the 2-digit prefix and converts kebab-case to Title Case.
func seriesDirTitle(name string) string {
	if seriesPrefixRe.MatchString(name) {
		name = name[3:]
	}
	parts := strings.Split(name, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// seriesNavHTML returns prev/next navigation HTML for a series post.
// slashRel is the slash-separated relative path, e.g. "posts/series/01-title/index.md".
// Returns empty string if the file is not part of a series.
func seriesNavHTML(cfg markdownutil.SiteConfig, contentDir, slashRel string) string {
	parts := strings.Split(slashRel, "/")
	if len(parts) < 3 {
		return ""
	}

	// Parent directory name (e.g., "01-why-go")
	parentDir := parts[len(parts)-2]
	if !seriesPrefixRe.MatchString(parentDir) {
		return ""
	}

	// Grandparent directory contains all sibling series entries
	grandparentRel := strings.Join(parts[:len(parts)-2], "/")
	grandparentAbs := filepath.Join(contentDir, filepath.FromSlash(grandparentRel))

	entries, err := os.ReadDir(grandparentAbs)
	if err != nil {
		return ""
	}

	var siblings []string
	for _, e := range entries {
		if e.IsDir() && seriesPrefixRe.MatchString(e.Name()) {
			siblings = append(siblings, e.Name())
		}
	}
	sort.Strings(siblings)

	currentIdx := -1
	for i, s := range siblings {
		if s == parentDir {
			currentIdx = i
			break
		}
	}
	if currentIdx == -1 {
		return ""
	}

	var prev, next string
	if currentIdx > 0 {
		prevDir := siblings[currentIdx-1]
		prevTitle := seriesPostTitle(filepath.Join(grandparentAbs, prevDir))
		prev = `<a href="../` + prevDir + `/">` + escapeHTML(prevTitle) + `</a>`
	}
	if currentIdx < len(siblings)-1 {
		nextDir := siblings[currentIdx+1]
		nextTitle := seriesPostTitle(filepath.Join(grandparentAbs, nextDir))
		next = `<a href="../` + nextDir + `/">` + escapeHTML(nextTitle) + `</a>`
	}

	if prev == "" && next == "" {
		return ""
	}

	var b strings.Builder
	font := quietFont(cfg).Tag(2, "")
	if prev != "" {
		b.WriteString("\n<p>" + font + "&larr; " + prev + "</font></p>")
	}
	if next != "" {
		b.WriteString("\n<p>" + font + next + " &rarr;</font></p>")
	}
	return b.String()
}

type pageInfo struct {
	title       string
	description string
	url         string
	date        string
	isPost      bool
	is404       bool
	isList      bool // made from a long list; only in the sitemap
}

// Render converts contentDir into distDir with HTML pages, sitemap, feed, and llms.txt.
func Render(contentDir, distDir string) error {
	cfg := markdownutil.LoadConfig(contentDir)
	siteURL := cfg.URL
	if cfg.Description == "" {
		// Describe the site with the introduction on the home page.
		if home, err := os.ReadFile(filepath.Join(contentDir, "index.md")); err == nil {
			cfg.Description = describe(home, markdownutil.PostMeta{})
		}
	}

	// Read layout files
	headerSrc, err := os.ReadFile(filepath.Join(contentDir, "header", "index.md"))
	if err != nil {
		return fmt.Errorf("read header/index.md: %w", err)
	}
	footerSrc, err := os.ReadFile(filepath.Join(contentDir, "footer", "index.md"))
	if err != nil {
		return fmt.Errorf("read footer/index.md: %w", err)
	}

	headerHTML, err := markdownutil.MarkdownToStyledHTML(headerSrc, quietFont(cfg))
	if err != nil {
		return fmt.Errorf("convert header.md: %w", err)
	}
	footerHTML, err := markdownutil.MarkdownToStyledHTML(footerSrc, quietFont(cfg))
	if err != nil {
		return fmt.Errorf("convert footer.md: %w", err)
	}

	// Trim trailing newlines from layout HTML to keep template clean
	headerHTML = strings.TrimRight(headerHTML, "\n")
	footerHTML = strings.TrimRight(footerHTML, "\n")

	var pages []pageInfo

	// Walk contentDir
	err = filepath.WalkDir(contentDir, func(absPath string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relPath, err := filepath.Rel(contentDir, absPath)
		if err != nil {
			return err
		}

		slashRel := filepath.ToSlash(relPath)
		if sitepath.IsExcluded(contentDir, absPath) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Layout directories: skip .md files already read above, but copy assets.
		if slashRel == "header" || strings.HasPrefix(slashRel, "header/") ||
			slashRel == "footer" || strings.HasPrefix(slashRel, "footer/") {
			if d.IsDir() {
				return nil
			}
			if filepath.Ext(relPath) != ".md" {
				return copyFile(absPath, filepath.Join(distDir, relPath))
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		destPath := filepath.Join(distDir, relPath)

		if filepath.Ext(relPath) == ".md" {
			src, err := os.ReadFile(absPath)
			if err != nil {
				return fmt.Errorf("read %s: %w", absPath, err)
			}

			title := markdownutil.ExtractH1(src)
			meta, err := pageMeta(contentDir, absPath)
			if err != nil {
				return err
			}
			description := describe(src, meta)
			firstImage := markdownutil.ExtractFirstImage(src)

			bodyHTML, err := markdownutil.MarkdownToStyledHTML(src, articleFont(cfg))
			if err != nil {
				return fmt.Errorf("convert %s: %w", relPath, err)
			}

			pageURL := relPathToURL(slashRel, siteURL)

			// Resolve relative image path to absolute URL for og:image
			imageURL := ""
			if firstImage != "" && !strings.HasPrefix(firstImage, "http") {
				dir := filepath.Dir(slashRel)
				imageURL = siteURL + "/" + filepath.ToSlash(filepath.Join(dir, firstImage))
			} else {
				imageURL = firstImage
			}

			layouts, err := layoutPages(cfg, contentDir, slashRel, src, meta, headerHTML, bodyHTML, footerHTML)
			if err != nil {
				return fmt.Errorf("layout %s: %w", relPath, err)
			}

			html := pageTemplate(cfg, title, description, pageURL, siteURL, imageURL, layouts[0].link, layouts[0].body)

			// Determine output .html path
			htmlDestPath := strings.TrimSuffix(destPath, ".md") + ".html"
			if err := os.MkdirAll(filepath.Dir(htmlDestPath), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(htmlDestPath, []byte(html), 0644); err != nil {
				return fmt.Errorf("write %s: %w", htmlDestPath, err)
			}

			for _, p := range layouts[1:] {
				url := siteURL + "/" + p.path
				html := pageTemplate(cfg, p.title, "", url, siteURL, "", p.link, p.body)
				dest := filepath.Join(distDir, filepath.FromSlash(p.path), "index.html")
				if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
					return err
				}
				if err := os.WriteFile(dest, []byte(html), 0644); err != nil {
					return fmt.Errorf("write %s: %w", dest, err)
				}
				pages = append(pages, pageInfo{title: p.title, url: url, isList: true})
			}

			// Also copy the original .md file
			if err := copyFile(absPath, destPath); err != nil {
				return fmt.Errorf("copy md %s: %w", relPath, err)
			}

			// Collect page info for sitemap/feed/llms
			is404 := slashRel == "404.md"
			// Blog post = under posts/ but not posts/index.md itself (which is a listing page)
			isPost := strings.HasPrefix(slashRel, "posts/") && slashRel != "posts/index.md"
			// Check if this is a leaf post (has no subdirectories with index.md = not a series listing)
			if isPost {
				dir := filepath.Dir(filepath.Join(contentDir, slashRel))
				entries, _ := os.ReadDir(dir)
				for _, e := range entries {
					if e.IsDir() {
						// This folder has subdirectories → it's a series/category listing, not a post
						isPost = false
						break
					}
				}
			}

			pages = append(pages, pageInfo{
				title:       title,
				description: description,
				url:         pageURL,
				date:        meta.Date,
				isPost:      isPost,
				is404:       is404,
			})
		} else {
			// Copy non-md files as-is
			if err := copyFile(absPath, destPath); err != nil {
				return fmt.Errorf("copy %s: %w", relPath, err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Sort pages for deterministic output
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].url < pages[j].url
	})

	// Generate sitemap.xml
	if err := writeSitemap(distDir, pages); err != nil {
		return err
	}

	// Generate feed.xml
	if err := writeFeed(distDir, siteURL, cfg, pages); err != nil {
		return err
	}

	// Generate llms.txt
	if err := writeLLMs(distDir, cfg, pages); err != nil {
		return err
	}

	return nil
}

// RenderSingle converts a single markdown file to a full HTML page and writes it to w.
// It loads config, header, and footer from contentDir, but does not generate
// sitemap, feed, or llms.txt.
func RenderSingle(contentDir, mdPath string, w io.Writer) error {
	cfg := markdownutil.LoadConfig(contentDir)
	siteURL := cfg.URL

	headerSrc, err := os.ReadFile(filepath.Join(contentDir, "header", "index.md"))
	if err != nil {
		return fmt.Errorf("read header/index.md: %w", err)
	}
	footerSrc, err := os.ReadFile(filepath.Join(contentDir, "footer", "index.md"))
	if err != nil {
		return fmt.Errorf("read footer/index.md: %w", err)
	}

	headerHTML, err := markdownutil.MarkdownToStyledHTML(headerSrc, quietFont(cfg))
	if err != nil {
		return fmt.Errorf("convert header.md: %w", err)
	}
	footerHTML, err := markdownutil.MarkdownToStyledHTML(footerSrc, quietFont(cfg))
	if err != nil {
		return fmt.Errorf("convert footer.md: %w", err)
	}

	headerHTML = strings.TrimRight(headerHTML, "\n")
	footerHTML = strings.TrimRight(footerHTML, "\n")

	src, err := os.ReadFile(mdPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", mdPath, err)
	}

	title := markdownutil.ExtractH1(src)
	meta, err := pageMeta(contentDir, mdPath)
	if err != nil {
		return err
	}
	description := describe(src, meta)
	firstImage := markdownutil.ExtractFirstImage(src)

	bodyHTML, err := markdownutil.MarkdownToStyledHTML(src, articleFont(cfg))
	if err != nil {
		return fmt.Errorf("convert %s: %w", mdPath, err)
	}

	relPath, err := filepath.Rel(contentDir, mdPath)
	if err != nil {
		return fmt.Errorf("rel path: %w", err)
	}
	slashRel := filepath.ToSlash(relPath)
	pageURL := relPathToURL(slashRel, siteURL)

	imageURL := ""
	if firstImage != "" && !strings.HasPrefix(firstImage, "http") {
		dir := filepath.Dir(slashRel)
		imageURL = siteURL + "/" + filepath.ToSlash(filepath.Join(dir, firstImage))
	} else {
		imageURL = firstImage
	}

	layouts, err := layoutPages(cfg, contentDir, slashRel, src, meta, headerHTML, bodyHTML, footerHTML)
	if err != nil {
		return fmt.Errorf("layout %s: %w", mdPath, err)
	}

	html := pageTemplate(cfg, title, description, pageURL, siteURL, imageURL, layouts[0].link, layouts[0].body)
	_, err = io.WriteString(w, html)
	return err
}

func writeSitemap(distDir string, pages []pageInfo) error {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

	for _, p := range pages {
		if p.is404 {
			continue
		}
		sb.WriteString("  <url>\n")
		sb.WriteString(fmt.Sprintf("    <loc>%s</loc>\n", escapeHTML(p.url)))
		sb.WriteString("  </url>\n")
	}

	sb.WriteString("</urlset>\n")

	return os.WriteFile(filepath.Join(distDir, "sitemap.xml"), []byte(sb.String()), 0644)
}

func writeFeed(distDir, siteURL string, cfg markdownutil.SiteConfig, pages []pageInfo) error {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<rss version="2.0">` + "\n")
	sb.WriteString("<channel>\n")
	sb.WriteString(fmt.Sprintf("  <title>%s</title>\n", escapeHTML(cfg.Name)))
	sb.WriteString(fmt.Sprintf("  <link>%s</link>\n", escapeHTML(siteURL+"/")))
	sb.WriteString(fmt.Sprintf("  <description>%s</description>\n", escapeHTML(cfg.Description)))

	for _, p := range pages {
		if !p.isPost {
			continue
		}
		sb.WriteString("  <item>\n")
		sb.WriteString(fmt.Sprintf("    <title>%s</title>\n", escapeHTML(p.title)))
		sb.WriteString(fmt.Sprintf("    <link>%s</link>\n", escapeHTML(p.url)))
		sb.WriteString(fmt.Sprintf("    <guid>%s</guid>\n", escapeHTML(p.url)))
		sb.WriteString(fmt.Sprintf("    <description>%s</description>\n", escapeHTML(p.description)))
		if t, err := time.Parse("2006-01-02 -0700", p.date+" +0900"); err == nil {
			sb.WriteString(fmt.Sprintf("    <pubDate>%s</pubDate>\n", t.Format(time.RFC1123Z)))
		}
		sb.WriteString("  </item>\n")
	}

	sb.WriteString("</channel>\n")
	sb.WriteString("</rss>\n")

	return os.WriteFile(filepath.Join(distDir, "feed.xml"), []byte(sb.String()), 0644)
}

func writeLLMs(distDir string, cfg markdownutil.SiteConfig, pages []pageInfo) error {
	var sb strings.Builder
	sb.WriteString("# " + cfg.Name + "\n")
	sb.WriteString("> " + cfg.Description + "\n")
	sb.WriteString("## 페이지\n")

	for _, p := range pages {
		if p.is404 || p.isList {
			continue
		}
		if p.description != "" {
			sb.WriteString(fmt.Sprintf("- [%s](%s): %s\n", p.title, p.url, p.description))
		} else {
			sb.WriteString(fmt.Sprintf("- [%s](%s)\n", p.title, p.url))
		}
	}

	return os.WriteFile(filepath.Join(distDir, "llms.txt"), []byte(sb.String()), 0644)
}
