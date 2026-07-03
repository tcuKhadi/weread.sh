// internal/content/story.go
package content

type Story struct {
	ID          string `json:"id"`
	Section     string `json:"section"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Summary     string `json:"summary"`
	PublishedAt string `json:"published_at"`
}
