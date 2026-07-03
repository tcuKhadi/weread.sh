CREATE TABLE subscribers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pubkey_fingerprint TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE stories (
    id TEXT PRIMARY KEY,
    section TEXT NOT NULL,
    title TEXT NOT NULL,
    url TEXT,
    summary TEXT NOT NULL,
    published_at DATE NOT NULL
);

CREATE TABLE read_state (
    subscriber_id UUID NOT NULL REFERENCES subscribers(id),
    story_id TEXT NOT NULL REFERENCES stories(id),
    read_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (subscriber_id, story_id)
);

CREATE INDEX idx_stories_section ON stories(section);
