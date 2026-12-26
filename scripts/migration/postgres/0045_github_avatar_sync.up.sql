-- A linked GitHub avatar is an opt-in display preference. Unlinking restores the existing local avatar.
ALTER TABLE p_user ADD COLUMN github_avatar_id bigint REFERENCES p_account_github(github_user_id) ON DELETE SET NULL;
CREATE INDEX p_user_github_avatar_idx ON p_user (github_avatar_id) WHERE github_avatar_id IS NOT NULL;
