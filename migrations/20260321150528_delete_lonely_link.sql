-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION delete_lonely_link()
RETURNS TRIGGER AS $$
BEGIN
    DELETE FROM links
    WHERE id = OLD.link_id
        AND NOT EXISTS (
            SELECT 1 FROM chat_links WHERE link_id = OLD.link_id
        );
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_delete_lonely_link
AFTER DELETE ON chat_links
FOR EACH ROW EXECUTE FUNCTION delete_lonely_link();

-- +goose Down
DROP TRIGGER IF EXISTS trg_delete_lonely_link ON chat_links;
DROP FUNCTION IF EXISTS delete_lonely_link();