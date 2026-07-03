// internal/ingest/markdown.go
package ingest

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"strings"

	"github.com/adrg/frontmatter"
	"github.com/khadidev/weread.sh/internal/content"
)

type frontMatter struct {
	Title       string `yaml:"title"`
	Section     string `yaml:"section"`
	URL         string `yaml:"url"`
	PublishedAt string `yaml:"published_at"`
}

func ParseFile(path string) (content.Story, error) {
	f, err := os.Open(path)
	if err != nil {
		return content.Story{}, err
	}
	defer f.Close()

	var fm frontMatter
	body, err := frontmatter.Parse(f, &fm)
	if err != nil {
		return content.Story{}, err
	}

	return content.Story{
		ID:          slugID(fm.Title, fm.PublishedAt),
		Section:     fm.Section,
		Title:       fm.Title,
		URL:         fm.URL,
		Summary:     strings.TrimSpace(string(body)),
		PublishedAt: fm.PublishedAt,
	}, nil
}

func slugID(title, published string) string {
	h := sha1.New()
	h.Write([]byte(title + published))
	return hex.EncodeToString(h.Sum(nil))[:10]
}