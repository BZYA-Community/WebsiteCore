CREATE TABLE p_account_github (
    github_user_id bigint PRIMARY KEY CHECK (github_user_id > 0),
    user_id bigint NOT NULL UNIQUE REFERENCES p_user(id) ON DELETE CASCADE,
    github_login varchar(100) NOT NULL CHECK (github_login <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
