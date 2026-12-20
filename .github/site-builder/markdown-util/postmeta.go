package markdownutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PostMeta holds the optional index.yaml next to a post's index.md.
type PostMeta struct {
	Date        string // YYYY-MM-DD; lists show the newest first
	Description string // one line for lists and meta tags
	Image       string // square image for lists, relative to the post
}

// LoadPostMeta reads index.yaml from postDir. A missing file is not an error.
func LoadPostMeta(postDir string) (PostMeta, error) {
	var meta PostMeta
	path := filepath.Join(postDir, "index.yaml")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return meta, nil
	}
	if err != nil {
		return meta, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, _ := strings.Cut(line, ":")
		val = strings.TrimSpace(val)
		switch strings.TrimSpace(key) {
		case "date":
			if _, err := time.Parse(time.DateOnly, val); err != nil {
				return meta, fmt.Errorf("%s: date must be YYYY-MM-DD: %q", path, val)
			}
			meta.Date = val
		case "description":
			meta.Description = val
		case "image":
			if _, err := os.Stat(filepath.Join(postDir, filepath.FromSlash(val))); err != nil {
				return meta, fmt.Errorf("%s: image: %w", path, err)
			}
			meta.Image = val
		default:
			return meta, fmt.Errorf("%s: unknown key %q", path, key)
		}
	}
	return meta, nil
}
