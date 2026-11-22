-- +goose Up
CREATE TABLE refresh_tokens (
                                id          uuid        PRIMARY KEY,
                                user_id     uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                family_id   uuid        NOT NULL,
                                token_hash  bytea       NOT NULL UNIQUE,
                                expires_at  timestamptz NOT NULL,
                                revoked_at  timestamptz,
                                replaced_by uuid,
                                created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_active_idx ON refresh_tokens (user_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE refresh_tokens;