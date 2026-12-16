-- +goose Up
-- One PIN per customer (app spec §6.2). `hash` is argon2id over the KMS HMAC of the PIN, so a copy
-- of this table cannot be brute-forced without the KMS key. `params` and `pepper_key_id` are kept
-- per row so both can change later without breaking older hashes.

CREATE TABLE pins (
    sub           TEXT        PRIMARY KEY,
    hash          BYTEA       NOT NULL,
    salt          BYTEA       NOT NULL,
    params        TEXT        NOT NULL,
    pepper_key_id TEXT        NOT NULL,
    failed_count  INT         NOT NULL DEFAULT 0 CHECK (failed_count >= 0),
    locked_until  TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE pins;
