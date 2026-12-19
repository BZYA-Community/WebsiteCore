-- Source of truth for post likes / collections stays p_post_star / p_post_collection.
-- A project is addressed by its project id. Its post has no second feed identity.
CREATE TABLE p_reader_feedback (
    user_id BIGINT NOT NULL REFERENCES p_user(id),
    kind VARCHAR(12) NOT NULL CHECK (kind IN ('article','project','paper','post')),
    target_id BIGINT NOT NULL CHECK (target_id > 0),
    preference SMALLINT NOT NULL DEFAULT 0 CHECK (preference IN (-1,0,1)),
    saved BOOLEAN NOT NULL DEFAULT FALSE,
    shared_on BIGINT NOT NULL DEFAULT 0,
    modified_on BIGINT NOT NULL,
    PRIMARY KEY (user_id, kind, target_id),
    CHECK (kind = 'article' OR (preference <> 1 AND NOT saved))
);
CREATE INDEX idx_feedback_target ON p_reader_feedback(kind, target_id);
CREATE INDEX idx_feedback_history ON p_reader_feedback(user_id, modified_on DESC);
CREATE INDEX idx_discover_post ON p_post(created_on DESC, id DESC)
    WHERE is_del = 0 AND audit_status = 1 AND visibility = 90;

-- Approval and verified participation are immutable once-only awards. Live
-- like/share amounts are computed from distinct active actors on public works.
CREATE TABLE p_community_reward (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES p_user(id),
    reason VARCHAR(16) NOT NULL CHECK (reason IN ('project','paper','article','program','lesson','quiz','course','streak','freeze')),
    source_id BIGINT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    amount INT NOT NULL,
    fingerprint TEXT NOT NULL DEFAULT '',
    repository TEXT NOT NULL DEFAULT '',
    created_on BIGINT NOT NULL,
    UNIQUE(user_id,reason,source_id),
    CHECK (amount BETWEEN 0 AND 350 OR (reason = 'freeze' AND amount = -30))
);
CREATE UNIQUE INDEX idx_community_work ON p_community_reward(user_id,fingerprint) WHERE fingerprint <> '';
CREATE UNIQUE INDEX idx_community_repo ON p_community_reward(user_id,repository) WHERE repository <> '';
CREATE INDEX idx_community_day ON p_community_reward(user_id,created_on DESC);
CREATE TABLE p_reader_state (
    user_id BIGINT PRIMARY KEY REFERENCES p_user(id),
    highest_points BIGINT NOT NULL DEFAULT 0 CHECK (highest_points >= 0),
    freezes SMALLINT NOT NULL DEFAULT 0 CHECK (freezes BETWEEN 0 AND 2),
    personalized BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE TABLE p_daily_checkin (
    user_id BIGINT NOT NULL REFERENCES p_user(id),
    day_no INT NOT NULL,
    frozen BOOLEAN NOT NULL,
    streak INT NOT NULL CHECK (streak > 0),
    PRIMARY KEY(user_id,day_no)
);
