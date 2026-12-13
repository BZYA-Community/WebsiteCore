CREATE TABLE p_user_ui_preference (
    user_id BIGINT PRIMARY KEY REFERENCES p_user(id) ON DELETE CASCADE,
    config JSONB NOT NULL CHECK (jsonb_typeof(config) = 'object'),
    shared BOOLEAN NOT NULL DEFAULT FALSE
);
