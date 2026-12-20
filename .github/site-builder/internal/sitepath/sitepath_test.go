package sitepath

import "testing"

func TestIsExcluded(t *testing.T) {
	for path, want := range map[string]bool{
		"/site/CLAUDE.md":        true,
		"/site/.github/x":        true,
		"/site/index.md":         false,
		"/site/posts/p/index.md": false,
	} {
		if got := IsExcluded("/site", path); got != want {
			t.Errorf("IsExcluded(%q) = %v, want %v", path, got, want)
		}
	}
}
