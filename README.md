# weread.sh

SSH-native TUI newsletter for developers. Connect via terminal, no browser required.

## Sections

- AI coding tools/agents
- CLI/terminal tooling
- Open source / repo trends
- Language-specific digests

## Requirements

Go 1.21+

## Setup

```bash
git clone <repo-url>
cd weread.sh
go mod tidy
mkdir -p .ssh
ssh-keygen -t ed25519 -f .ssh/weread_ed25519 -N ""
mkdir -p data
echo '[]' > data/stories.json
```

## Build

```bash
go build -o bin/weread ./cmd/server
go build -o bin/ingest ./cmd/ingest
```

## Run

```bash
./bin/weread
```

Server starts on 0.0.0.0:23234.

## Connect

```bash
ssh -p 23234 localhost
```

Up/down or j/k navigates. Enter selects a section or opens a story. Esc returns. q quits.

## Adding Content

Stories are ingested from markdown files with YAML frontmatter.

```markdown
---
title: Story Title
section: ai_tools
url: https://example.com
published_at: 2026-07-03
---

Story summary body.
```

section values: ai_tools, cli_tools, oss_trends, lang_digest.

```bash
./bin/ingest -file story.md
```

Story appears immediately, no restart required.

## License

See LICENSE.