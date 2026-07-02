// internal/content/store.go
package content

import (
	"encoding/json"
	"os"
)

const storePath = "data/stories.json"

func Load() ([]Story, error) {
	data, err := os.ReadFile(storePath)
	if os.IsNotExist(err) {
		return []Story{}, nil
	}
	if err != nil {
		return nil, err
	}
	var stories []Story
	if err := json.Unmarshal(data, &stories); err != nil {
		return nil, err
	}
	return stories, nil
}

func Save(stories []Story) error {
	data, err := json.MarshalIndent(stories, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storePath, data, 0644)
}

func Append(s Story) error {
	stories, err := Load()
	if err != nil {
		return err
	}
	stories = append(stories, s)
	return Save(stories)
}