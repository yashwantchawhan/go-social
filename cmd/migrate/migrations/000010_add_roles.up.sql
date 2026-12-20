CREATE TABLE roles (
    id SMALLINT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    level SMALLINT NOT NULL UNIQUE
        CHECK (level > 0)
);

INSERT INTO roles (id, name, level)
VALUES
    (1, 'user', 10),
    (2, 'moderator', 20),
    (3, 'admin', 30);

ALTER TABLE users
ADD COLUMN role_id SMALLINT NOT NULL DEFAULT 1
REFERENCES roles(id);