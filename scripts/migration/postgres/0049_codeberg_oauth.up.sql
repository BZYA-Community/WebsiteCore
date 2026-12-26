CREATE TABLE p_account_codeberg (
    codeberg_user_id bigint PRIMARY KEY CHECK (codeberg_user_id > 0),
    user_id bigint NOT NULL UNIQUE REFERENCES p_user(id) ON DELETE CASCADE,
    codeberg_login varchar(100) NOT NULL CHECK (codeberg_login <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
