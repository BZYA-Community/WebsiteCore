CREATE TABLE p_account_totp (
    user_id bigint PRIMARY KEY REFERENCES p_user(id) ON DELETE CASCADE,
    encrypted_seed bytea NOT NULL,
    last_step bigint NOT NULL,
    recovery_hashes jsonb NOT NULL
);

CREATE TABLE p_account_webauthn_user (
    user_id bigint PRIMARY KEY REFERENCES p_user(id) ON DELETE CASCADE,
    handle bytea UNIQUE NOT NULL
);

CREATE TABLE p_account_passkey (
    credential_id bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES p_user(id) ON DELETE CASCADE,
    label varchar(64) NOT NULL,
    credential jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);
CREATE INDEX p_account_passkey_user_idx ON p_account_passkey (user_id);
