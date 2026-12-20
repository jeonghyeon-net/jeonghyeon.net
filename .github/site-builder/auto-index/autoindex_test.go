package autoindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate_BasicIndex(t *testing.T) {
	generated, err := Generate("testdata/basic")
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	content, ok := generated["blog/index.md"]
	if !ok {
		t.Fatalf("expected blog/index.md to be generated, got keys: %v", keys(generated))
	}

	if !strings.Contains(content, "[Post A](post-a/)") {
		t.Errorf("expected link to post-a, got:\n%s", content)
	}
	if !strings.Contains(content, "[Post B](post-b/)") {
		t.Errorf("expected link to post-b, got:\n%s", content)
	}
	// unordered list
	if !strings.Contains(content, "- [") {
		t.Errorf("expected unordered list, got:\n%s", content)
	}
}

func TestGenerate_SeriesIndex(t *testing.T) {
	generated, err := Generate("testdata/series")
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	content, ok := generated["blog/my-series/index.md"]
	if !ok {
		t.Fatalf("expected blog/my-series/index.md to be generated, got keys: %v", keys(generated))
	}

	// ordered list
	if !strings.Contains(content, "1. [") {
		t.Errorf("expected ordered list, got:\n%s", content)
	}
	if !strings.Contains(content, "[Introduction](01-intro/)") {
		t.Errorf("expected link to 01-intro with title Introduction, got:\n%s", content)
	}
	if !strings.Contains(content, "[Details](02-details/)") {
		t.Errorf("expected link to 02-details with title Details, got:\n%s", content)
	}
}

func TestGenerate_SkipsExistingIndex(t *testing.T) {
	generated, err := Generate("testdata/has-index")
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	if _, ok := generated["blog/index.md"]; ok {
		t.Error("expected blog/index.md to be skipped (already exists)")
	}
}

func TestGenerate_EmptyDir(t *testing.T) {
	generated, err := Generate("testdata/empty-dir")
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	if len(generated) != 0 {
		t.Errorf("expected no generation for empty dir, got: %v", generated)
	}
}

func TestGenerate_SkipsLayoutDirs(t *testing.T) {
	generated, err := Generate("testdata/layout-dirs")
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	for _, path := range []string{"header/index.md", "footer/index.md"} {
		if _, ok := generated[path]; ok {
			t.Errorf("expected layout file %s to be skipped", path)
		}
	}
}

func TestGenerate_SkipsRepositoryDirectories(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{
		".git/objects/aa",
		".github/site-builder/testdata/case",
		"dist/cache",
		"posts/my-post",
	} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}

	generated, err := Generate(root)
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	for path := range generated {
		if strings.HasPrefix(path, ".git/") || strings.HasPrefix(path, ".github/") || strings.HasPrefix(path, "dist/") {
			t.Errorf("expected repository directory to be skipped, generated %s", path)
		}
	}
	if _, ok := generated["posts/index.md"]; !ok {
		t.Errorf("expected site directory to remain discoverable, got keys: %v", keys(generated))
	}
}

func keys(m map[string]string) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}

func TestGenerate_NewestFirst(t *testing.T) {
	root := t.TempDir()
	for name, date := range map[string]string{"a": "2026-01-01", "b": "2026-03-01", "c": ""} {
		dir := filepath.Join(root, "posts", name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte("# "+name+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if date != "" {
			if err := os.WriteFile(filepath.Join(dir, "index.yaml"), []byte("date: "+date+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	generated, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := generated["posts/index.md"], "# Posts\n\n- [b](b/)\n- [a](a/)\n- [c](c/)\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
