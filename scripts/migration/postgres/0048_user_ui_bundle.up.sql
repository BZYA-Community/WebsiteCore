CREATE TABLE p_user_ui_bundle (
    user_id BIGINT PRIMARY KEY REFERENCES p_user(id) ON DELETE CASCADE,
    id TEXT COLLATE "C" NOT NULL UNIQUE CHECK (id ~ '^[A-Za-z0-9_-]{32}$'),
    bytes INTEGER NOT NULL CHECK (bytes BETWEEN 1 AND 33554432),
    files INTEGER NOT NULL CHECK (files BETWEEN 1 AND 256),
    default_home BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE p_user_ui_bundle_asset (
    bundle_id TEXT COLLATE "C" NOT NULL REFERENCES p_user_ui_bundle(id) ON DELETE CASCADE,
    path TEXT COLLATE "C" NOT NULL CHECK (octet_length(path) BETWEEN 1 AND 240),
    content BYTEA NOT NULL CHECK (octet_length(content) <= 8388608),
    PRIMARY KEY (bundle_id, path)
);
