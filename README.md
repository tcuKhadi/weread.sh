# weread.sh

SSH-native TUI newsletter for developers. Connect via terminal, no browser required.

## Sections

- AI coding tools/agents
- CLI/terminal tooling
- Open source / repo trends
- Language-specific digests

## Requirements

- Go 1.21+

## Setup

Clone repository:

```bash
git clone https://github.com/khadidev/weread.sh.git
cd weread.sh
```

Install dependencies:

```bash
go mod tidy
```

Generate SSH host key:

```bash
mkdir -p .ssh
ssh-keygen -t ed25519 -f .ssh/weread_ed25519 -N ""
```

## Run

```bash
go build -o bin/weread ./cmd/server
./bin/weread
```

Server starts on `0.0.0.0:23234`.

## Connect

```bash
ssh -p 23234 localhost
```

## Project Structure

cmd/server        entry point
internal/ssh      SSH server, middleware
internal/tui      TUI model, update, view, sections
internal/db       Postgres access
internal/cache    Redis access
internal/auth     SSH key fingerprint handling
internal/ingest   content ingestion pipeline
config            app configuration
deploy            systemd unit, docker-compose