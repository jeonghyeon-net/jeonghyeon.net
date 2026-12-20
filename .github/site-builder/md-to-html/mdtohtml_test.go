package mdtohtml

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runRender(t *testing.T) string {
	t.Helper()
	distDir := t.TempDir()
	err := Render("testdata/basic", distDir)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	return distDir
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestRender_BasicPage(t *testing.T) {
	distDir := runRender(t)

	html := readFile(t, filepath.Join(distDir, "index.html"))

	checks := []struct {
		label   string
		snippet string
	}{
		{"title tag", "<title>Home</title>"},
		{"h1", ">Home</font></h1>"},
		{"intro", ">Welcome to my site.</font></p>"},
		{"doctype", "DTD HTML 4.01 Transitional"},
		{"meta description", `name="description" content="Welcome to my site."`},
		{"viewport meta", `name="viewport"`},
		{"html lang ko", `lang="ko"`},
	}

	for _, c := range checks {
		if !strings.Contains(html, c.snippet) {
			t.Errorf("%s: expected %q in output:\n%s", c.label, c.snippet, html)
		}
	}
}

func TestRender_MarkdownOriginalCopied(t *testing.T) {
	distDir := runRender(t)

	mdPath := filepath.Join(distDir, "index.md")
	if _, err := os.Stat(mdPath); os.IsNotExist(err) {
		t.Errorf("expected index.md to be copied to dist, but not found")
	}
}

func TestRender_404Page(t *testing.T) {
	distDir := runRender(t)

	path := filepath.Join(distDir, "404.html")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("expected 404.html to exist in dist")
	}
}

func TestRender_LayoutMarkdownNotInOutput(t *testing.T) {
	distDir := runRender(t)

	for _, path := range []string{"header/index.md", "footer/index.md"} {
		if _, err := os.Stat(filepath.Join(distDir, path)); !os.IsNotExist(err) {
			t.Errorf("expected layout markdown %s to NOT be in dist output", path)
		}
	}
}

func TestRenderSingle_UsesFlatLayout(t *testing.T) {
	var output strings.Builder
	err := RenderSingle("testdata/basic", "testdata/basic/index.md", &output)
	if err != nil {
		t.Fatalf("RenderSingle error: %v", err)
	}
	if !strings.Contains(output.String(), "Copyright 2026") {
		t.Errorf("expected flat footer layout in output:\n%s", output.String())
	}
}

func TestRender_RobotsTxtCopied(t *testing.T) {
	distDir := runRender(t)

	path := filepath.Join(distDir, "robots.txt")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("expected robots.txt to be copied to dist")
	}
}

func TestRender_SitemapExcludes404(t *testing.T) {
	distDir := runRender(t)

	path := filepath.Join(distDir, "sitemap.xml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected sitemap.xml to exist in dist")
	}

	content := readFile(t, path)
	if !strings.Contains(content, "<urlset") {
		t.Errorf("sitemap.xml missing <urlset>")
	}
	if strings.Contains(content, "404") {
		t.Errorf("sitemap.xml must not contain 404 pages, got:\n%s", content)
	}
}

func TestRender_FeedHasGuid(t *testing.T) {
	distDir := runRender(t)

	path := filepath.Join(distDir, "feed.xml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected feed.xml to exist in dist")
	}

	content := readFile(t, path)
	if !strings.Contains(content, "<guid>") {
		t.Errorf("feed.xml missing <guid> element, got:\n%s", content)
	}
}

func TestRender_LLMsTxt(t *testing.T) {
	distDir := runRender(t)

	path := filepath.Join(distDir, "llms.txt")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected llms.txt to exist in dist")
	}

	content := readFile(t, path)
	if !strings.Contains(content, "test") {
		t.Errorf("llms.txt missing site name, got:\n%s", content)
	}
}

func TestRender_SkipsRepositoryFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"index.md":             "# Home\n\nWelcome.\n",
		"index.yaml":           "name: test\nurl: https://example.com\n",
		"header/index.md":      "Header\n",
		"footer/index.md":      "Footer\n",
		".github/internal.txt": "private\n",
		".gitignore":           "dist/\n",
		"README.md":            "repository documentation\n",
		"dist/stale.txt":       "stale\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	distDir := filepath.Join(root, "dist")
	if err := Render(root, distDir); err != nil {
		t.Fatalf("Render error: %v", err)
	}
	for _, name := range []string{".github/internal.txt", ".gitignore", "README.md", "dist/stale.txt"} {
		if _, err := os.Stat(filepath.Join(distDir, name)); !os.IsNotExist(err) {
			t.Errorf("expected repository file %s to be skipped", name)
		}
	}
	if _, err := os.Stat(filepath.Join(distDir, "index.html")); err != nil {
		t.Errorf("expected site page to be rendered: %v", err)
	}
}

func writeSite(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRender_HomeAndLists(t *testing.T) {
	logo, err := os.ReadFile("../../../logo.webp")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"index.yaml":         "site:\n  name: n\n  url: https://x.example\n  font: f\n  width: 600\n",
		"index.md":           "# Home\n\nHi.\n\n## Apps\n\n- ![](a.webp) [A](https://a.example) ([iOS](https://i.example))\n    - About A\n",
		"logo.webp":          string(logo),
		"header/index.md":    "[![Logo](/logo.webp)](/)\n",
		"footer/index.md":    "[X](https://x.example) | [Y](https://y.example)\n",
		"posts/p/index.md":   "# P\n\nBody text.\n",
		"posts/p/index.yaml": "date: 2026-01-02\ndescription: About P\nimage: p.webp\n",
		"posts/p/p.webp":     "",
	}
	list := "# Posts\n\n- [P](p/)\n"
	for _, name := range []string{"q1", "q2", "q3", "q4", "q5"} {
		files["posts/"+name+"/index.md"] = "# " + name + "\n\nFirst paragraph.\n"
		list += "- [" + name + "](" + name + "/)\n"
	}
	files["posts/index.md"] = list
	src, dist := writeSite(t, files), t.TempDir()
	if err := Render(src, dist); err != nil {
		t.Fatal(err)
	}
	for page, want := range map[string][]string{
		"index.html": {
			`<h1 align="center"><img src="/logo.webp" alt="Logo" width="72"`,
			`<a href="/posts/p/"><img src="/posts/p/p.webp" alt="" width="60"`,
			`<a href="/posts/p/"><font color="#2c2520">P</font></a>`,
			">About P<br>2026년 1월 2일</font>", ">First paragraph.</font>", ">전체 보기</font></a>",
			`<a href="https://a.example"><img src="/a.webp"`,
			`(<a href="https://i.example"><font color="#857767">iOS</font></a>)`, ">About A</font>",
		},
		"posts/index.html": {`width="48"`, `<img src="/posts/p/p.webp"`, "2026년 1월 2일", ">q5</font></a>"},
		"posts/p/index.html": {
			"<small>P</small></font></h1>", "Body text.", ">2026년 1월 2일</font></p>", `name="description" content="About P"`,
		},
	} {
		html := readFile(t, filepath.Join(dist, page))
		for _, w := range want {
			if !strings.Contains(html, w) {
				t.Errorf("%s: missing %q", page, w)
			}
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(dist, "feed.xml")), "<pubDate>Fri, 02 Jan 2026 00:00:00 +0900</pubDate>") {
		t.Error("feed.xml: missing the date of the post")
	}
	for _, name := range []string{"feed.xml", "llms.txt"} {
		for _, want := range []string{"Hi.", "About P"} {
			if !strings.Contains(readFile(t, filepath.Join(dist, name)), want) {
				t.Errorf("%s: missing %q", name, want)
			}
		}
	}
	if strings.Contains(readFile(t, filepath.Join(dist, "index.html")), ">q5<") {
		t.Error("home page must show only the recent posts")
	}
}

func TestRender_Pagination(t *testing.T) {
	site := func(posts, apps int) map[string]string {
		files := map[string]string{
			"index.yaml":      "site:\n  url: https://x.example\n  width: 600\n\ntitles:\n  posts: Posts\n  apps: Apps\n",
			"header/index.md": "", "footer/index.md": "",
		}
		home, list := "# Home\n\nHi.\n\n## Apps\n\n", "# Posts\n\n"
		for i := 1; i <= apps; i++ {
			home += fmt.Sprintf("- ![](a.webp) [app%d](https://a.example/%d)\n    - About\n", i, i)
		}
		for i := 1; i <= posts; i++ {
			list += fmt.Sprintf("- [post%d](p%d/)\n", i, i)
			files[fmt.Sprintf("posts/p%d/index.md", i)] = fmt.Sprintf("# post%d\n\nText.\n", i)
		}
		files["index.md"], files["posts/index.md"] = home, list
		return files
	}
	exists := func(dist, name string) bool {
		_, err := os.Stat(filepath.Join(dist, name))
		return err == nil
	}

	dist := t.TempDir()
	if err := Render(writeSite(t, site(21, 11)), dist); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]struct{ has, not []string }{
		"index.html":              {[]string{">post5<", ">app5<", `<a href="/posts/">`, `<a href="/apps/">`}, []string{">post6<", ">app6<"}},
		"posts/index.html":        {[]string{">post10<", "1 / 3", `<a href="/posts/page/2/">`}, []string{">post11<", "이전"}},
		"posts/page/2/index.html": {[]string{">post11<", ">post20<", "2 / 3", `<a href="/posts/">`, `<a href="/posts/page/3/">`, `href="/posts/p11/"`, "<title>Posts (2쪽)</title>"}, []string{">post10<", ">post21<"}},
		"posts/page/3/index.html": {[]string{">post21<", "3 / 3"}, []string{"다음"}},
		"apps/index.html":         {[]string{">app10<", `src="/a.webp"`, `<a href="/apps/page/2/">`, "<title>Apps</title>"}, []string{">app11<"}},
		"apps/page/2/index.html":  {[]string{">app11<", `<a href="/apps/">`}, []string{">app10<"}},
		"sitemap.xml":             {[]string{"https://x.example/posts/page/3/", "https://x.example/apps/"}, nil},
		"llms.txt":                {[]string{"/posts/p21/"}, []string{"/page/"}},
	} {
		html := readFile(t, filepath.Join(dist, name))
		for _, w := range want.has {
			if !strings.Contains(html, w) {
				t.Errorf("%s: missing %q", name, w)
			}
		}
		for _, w := range want.not {
			if strings.Contains(html, w) {
				t.Errorf("%s: unexpected %q", name, w)
			}
		}
	}

	dist = t.TempDir()
	if err := Render(writeSite(t, site(10, 5)), dist); err != nil {
		t.Fatal(err)
	}
	if exists(dist, "posts/page") || exists(dist, "apps") {
		t.Error("short lists must not be split")
	}

	files := site(11, 0)
	files["posts/page/2/index.md"] = "# Clash\n"
	if err := Render(writeSite(t, files), t.TempDir()); err == nil {
		t.Error("expected an error when a page of a list would replace a post")
	}
}

func TestRender_InvalidPostMeta(t *testing.T) {
	for _, meta := range []string{"date: yesterday\n", "image: missing.webp\n", "descripton: typo\n"} {
		src := writeSite(t, map[string]string{
			"header/index.md": "", "footer/index.md": "", "index.md": "# Home\n",
			"posts/p/index.md": "# P\n", "posts/p/index.yaml": meta,
		})
		if err := Render(src, t.TempDir()); err == nil {
			t.Errorf("expected an error for %q", meta)
		}
	}
}
