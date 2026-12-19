ALTER TABLE users
ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE user_invitations (
    token TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    expiry TIMESTAMPTZ NOT NULL,

    CONSTRAINT fk_user_invitations_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);