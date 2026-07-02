// internal/tui/stories.go
package tui

import "github.com/khadidev/weread.sh/internal/content"

var sectionKey = map[sessionState]string{
	stateAITools:    "ai_tools",
	stateCLITools:   "cli_tools",
	stateOSSTrends:  "oss_trends",
	stateLangDigest: "lang_digest",
}

func storiesForSection(s sessionState) []content.Story {
	all, err := content.Load()
	if err != nil {
		return nil
	}
	key := sectionKey[s]
	var result []content.Story
	for _, story := range all {
		if story.Section == key {
			result = append(result, story)
		}
	}
	return result
}