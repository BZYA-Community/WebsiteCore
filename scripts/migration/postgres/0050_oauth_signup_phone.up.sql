ALTER TABLE p_user ADD COLUMN oauth_signup boolean NOT NULL DEFAULT false;

UPDATE p_user AS account
SET oauth_signup = true
WHERE account.password = '' AND (
    EXISTS (SELECT 1 FROM p_account_github AS link WHERE link.user_id = account.id)
    OR EXISTS (SELECT 1 FROM p_account_codeberg AS link WHERE link.user_id = account.id)
);
