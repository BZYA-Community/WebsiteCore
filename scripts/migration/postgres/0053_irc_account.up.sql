CREATE TABLE p_account_irc (
    account_name varchar(16) PRIMARY KEY CHECK (account_name <> ''),
    user_id bigint NOT NULL UNIQUE REFERENCES p_user(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
