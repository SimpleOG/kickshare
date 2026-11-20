-- +goose Up
CREATE TABLE users (
                       id             uuid        PRIMARY KEY,
                       email          citext      NOT NULL UNIQUE,
                       password_hash  text        NOT NULL,
                       roles          text[]      NOT NULL DEFAULT '{rider}',
                       status         text        NOT NULL DEFAULT 'active'
                           CHECK (status IN ('active', 'blocked')),
                       blocked_reason text,
                       version        int         NOT NULL DEFAULT 0,
                       created_at     timestamptz NOT NULL DEFAULT now(),
                       updated_at     timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;