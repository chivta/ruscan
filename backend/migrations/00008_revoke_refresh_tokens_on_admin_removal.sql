-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION revoke_refresh_tokens_on_admin_removal() RETURNS trigger AS $$
BEGIN
    DELETE FROM refresh_tokens WHERE user_id = OLD.user_id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER admins_revoke_refresh_tokens
AFTER DELETE ON admins
FOR EACH ROW EXECUTE FUNCTION revoke_refresh_tokens_on_admin_removal();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS admins_revoke_refresh_tokens ON admins;
DROP FUNCTION IF EXISTS revoke_refresh_tokens_on_admin_removal();
-- +goose StatementEnd
