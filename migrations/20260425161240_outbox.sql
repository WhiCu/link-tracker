-- +goose Up
CREATE TABLE outbox_events (
    id          BIGSERIAL       PRIMARY KEY,
    topic       TEXT            NOT NULL,
    payload     BYTEA           NOT NULL,
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ    DEFAULT NULL
);

CREATE INDEX idx_outbox_events_pending
    ON outbox_events (created_at)
    WHERE processed_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS outbox_events;
