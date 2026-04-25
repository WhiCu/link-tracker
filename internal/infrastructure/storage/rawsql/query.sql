-- =======================
-- CHATS
-- =======================

-- name: CreateChat :execresult
INSERT INTO chats (id)
VALUES ($1)
ON CONFLICT (id) DO UPDATE
    SET deleted_at = NULL
    WHERE chats.deleted_at IS NOT NULL;

-- name: DeleteChat :execresult
UPDATE chats
SET deleted_at = NOW()
WHERE id = $1
    AND deleted_at IS NULL;

-- name: ChatExists :one
SELECT EXISTS (
    SELECT 1 FROM chats
    WHERE id = $1
        AND deleted_at IS NULL
);

-- =======================
-- LINKS
-- =======================

-- name: GetLinkByURL :one
SELECT id, url, last_checked_at
FROM links
WHERE url = $1;

-- name: GetLinksByChat :many
SELECT
    l.id,
    l.url,
    l.last_checked_at,
    COALESCE(array_agg(DISTINCT lt.tag) FILTER (WHERE lt.tag IS NOT NULL), '{}')::text[] AS tags,
    COALESCE(array_agg(DISTINCT lf.filter) FILTER (WHERE lf.filter IS NOT NULL), '{}')::text[] AS filters
FROM links l
JOIN chat_links cl ON cl.link_id = l.id
LEFT JOIN link_tags lt ON lt.link_id = l.id AND lt.chat_id = cl.chat_id
LEFT JOIN link_filters lf ON lf.link_id = l.id AND lf.chat_id = cl.chat_id
WHERE cl.chat_id = $1
GROUP BY l.id, l.url, l.last_checked_at
ORDER BY l.id ASC;

-- name: GetChatLinksPage :many
SELECT
    cl.chat_id,
    l.id,
    l.url,
    l.last_checked_at,
    COALESCE(array_agg(DISTINCT lt.tag) FILTER (WHERE lt.tag IS NOT NULL), '{}')::text[] AS tags,
    COALESCE(array_agg(DISTINCT lf.filter) FILTER (WHERE lf.filter IS NOT NULL), '{}')::text[] AS filters
FROM links l
JOIN chat_links cl ON cl.link_id = l.id
JOIN chats c ON c.id = cl.chat_id
LEFT JOIN link_tags lt ON lt.link_id = l.id AND lt.chat_id = cl.chat_id
LEFT JOIN link_filters lf ON lf.link_id = l.id AND lf.chat_id = cl.chat_id
WHERE c.deleted_at IS NULL
    AND (cl.chat_id, l.id) > ($2, $3)
GROUP BY cl.chat_id, l.id, l.url, l.last_checked_at
ORDER BY cl.chat_id ASC, l.id ASC
LIMIT $1;

-- name: UpsertLink :one
INSERT INTO links (url, last_checked_at)
VALUES ($1, NOW())
ON CONFLICT (url) DO UPDATE
    SET url = EXCLUDED.url
RETURNING id, url, last_checked_at;

-- name: UpdateLinkLastChecked :execresult
UPDATE links l
SET last_checked_at = NOW()
WHERE l.url = $1
    AND EXISTS (
        SELECT 1
        FROM chat_links cl
        JOIN chats c ON c.id = cl.chat_id
        WHERE cl.link_id = l.id
            AND c.deleted_at IS NULL
    );

-- =======================
-- CHAT LINKS
-- =======================

-- name: CreateChatLink :exec
INSERT INTO chat_links (chat_id, link_id)
VALUES ($1, $2);

-- name: DeleteChatLink :exec
DELETE FROM chat_links
WHERE chat_id = $1
    AND link_id = $2;

-- name: ChatLinkExists :one
SELECT EXISTS (
    SELECT 1 FROM chat_links
    WHERE chat_id = $1
        AND link_id = $2
);

-- =======================
-- LINK TAGS
-- =======================

-- name: GetTagsByChatLink :many
SELECT chat_id, link_id, tag
FROM link_tags
WHERE chat_id = $1
    AND link_id = $2;

-- name: CreateLinkTag :exec
INSERT INTO link_tags (chat_id, link_id, tag)
VALUES ($1, $2, $3);

-- name: DeleteLinkTag :execresult
DELETE FROM link_tags
WHERE chat_id = $1
    AND link_id = $2
    AND tag = $3;

-- =======================
-- LINK FILTERS
-- =======================

-- name: GetFiltersByChatLink :many
SELECT chat_id, link_id, filter
FROM link_filters
WHERE chat_id = $1
    AND link_id = $2;

-- name: CreateLinkFilter :exec
INSERT INTO link_filters (chat_id, link_id, filter)
VALUES ($1, $2, $3);

-- name: DeleteLinkFilter :exec
DELETE FROM link_filters
WHERE chat_id = $1
    AND link_id = $2
    AND filter = $3;

-- =======================
-- OUTBOX
-- =======================

-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events (topic, payload)
VALUES ($1, $2);

-- name: FetchPendingOutboxEvents :many
SELECT id, topic, payload, created_at
FROM outbox_events
WHERE processed_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxEventsProcessed :exec
UPDATE outbox_events
SET processed_at = NOW()
WHERE id = ANY($1::bigint[]);