-- +goose Up
CREATE TABLE IF NOT EXISTS chats (
    id         BIGINT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE IF NOT EXISTS links (
    id              BIGSERIAL PRIMARY KEY,
    url             TEXT NOT NULL,
    last_checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT links_url_unique UNIQUE (url)
);

CREATE TABLE IF NOT EXISTS chat_links (
    chat_id    BIGINT NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    link_id    BIGINT NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chat_id, link_id)
);

CREATE TABLE IF NOT EXISTS link_tags (
    chat_id BIGINT NOT NULL,
    link_id BIGINT NOT NULL,
    tag     TEXT NOT NULL,
    PRIMARY KEY (chat_id, link_id, tag),
    FOREIGN KEY (chat_id, link_id) REFERENCES chat_links (chat_id, link_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS link_filters (
    chat_id BIGINT NOT NULL,
    link_id BIGINT NOT NULL,
    filter  TEXT NOT NULL,
    PRIMARY KEY (chat_id, link_id, filter),
    FOREIGN KEY (chat_id, link_id) REFERENCES chat_links (chat_id, link_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS chats_active_idx ON chats (id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS chat_links_chat_id_idx ON chat_links (chat_id);
CREATE INDEX IF NOT EXISTS chat_links_link_id_idx ON chat_links (link_id);
CREATE INDEX IF NOT EXISTS links_last_checked_at_idx ON links (last_checked_at);

-- +goose Down
DROP INDEX IF EXISTS links_last_checked_at_idx;
DROP INDEX IF EXISTS chat_links_link_id_idx;
DROP INDEX IF EXISTS chat_links_chat_id_idx;
DROP INDEX IF EXISTS chats_active_idx;
DROP TABLE IF EXISTS link_filters;
DROP TABLE IF EXISTS link_tags;
DROP TABLE IF EXISTS chat_links;
DROP TABLE IF EXISTS links;
DROP TABLE IF EXISTS chats;
