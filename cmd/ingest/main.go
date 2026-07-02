// cmd/ingest/main.go
package main

import (
	"flag"
	"log"

	"github.com/khadidev/weread.sh/internal/content"
	"github.com/khadidev/weread.sh/internal/ingest"
)

func main() {
	path := flag.String("file", "", "path to markdown story file")
	flag.Parse()

	if *path == "" {
		log.Fatal("missing -file argument")
	}

	story, err := ingest.ParseFile(*path)
	if err != nil {
		log.Fatalf("parse error: %v", err)
	}

	if err := content.Append(story); err != nil {
		log.Fatalf("save error: %v", err)
	}

	log.Printf("added story: %s [%s]", story.Title, story.ID)
}