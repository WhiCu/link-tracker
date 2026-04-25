CREATE TABLE chats (
    id         BIGINT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE links (
    id              BIGSERIAL PRIMARY KEY,
    url             TEXT NOT NULL,
    last_checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT links_url_unique UNIQUE (url)
);

CREATE TABLE chat_links (
    chat_id    BIGINT NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    link_id    BIGINT NOT NULL REFERENCES links (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (chat_id, link_id)
);

CREATE TABLE link_tags (
    chat_id BIGINT NOT NULL,
    link_id BIGINT NOT NULL,
    tag     TEXT NOT NULL,
    PRIMARY KEY (chat_id, link_id, tag),
    FOREIGN KEY (chat_id, link_id) REFERENCES chat_links (chat_id, link_id) ON DELETE CASCADE
);

CREATE TABLE link_filters (
    chat_id BIGINT NOT NULL,
    link_id BIGINT NOT NULL,
    filter  TEXT NOT NULL,
    PRIMARY KEY (chat_id, link_id, filter),
    FOREIGN KEY (chat_id, link_id) REFERENCES chat_links (chat_id, link_id) ON DELETE CASCADE
);

CREATE TABLE outbox_events (
    id          BIGSERIAL       PRIMARY KEY,
    topic       TEXT            NOT NULL,
    payload     BYTEA           NOT NULL,
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ    DEFAULT NULL
);
