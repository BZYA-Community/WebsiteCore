-- A post may carry one panel: a poll, a question, a call for teammates or a project
-- update. What it says is part of the post content (type 10) and reviewed with it;
-- these tables hold only what changes afterwards.
CREATE TABLE p_post_panel (
    post_id bigint PRIMARY KEY,
    kind varchar(16) NOT NULL CHECK (kind IN ('poll', 'question', 'team', 'update')),
    closes_on bigint NOT NULL DEFAULT 0,
    closed_on bigint NOT NULL DEFAULT 0,
    answer_id bigint NOT NULL DEFAULT 0,
    project_id bigint NOT NULL DEFAULT 0,
    notified_on bigint NOT NULL DEFAULT 0,
    created_on bigint NOT NULL
);
CREATE INDEX idx_post_panel_kind ON p_post_panel (kind, post_id DESC);
CREATE INDEX idx_post_panel_project ON p_post_panel (project_id, post_id DESC) WHERE project_id > 0;
CREATE INDEX idx_post_panel_unannounced ON p_post_panel (post_id) WHERE kind = 'update' AND notified_on = 0;

CREATE TABLE p_post_vote (
    post_id bigint NOT NULL REFERENCES p_post_panel (post_id) ON DELETE CASCADE,
    user_id bigint NOT NULL,
    option smallint NOT NULL,
    created_on bigint NOT NULL,
    PRIMARY KEY (post_id, user_id, option)
);

CREATE TABLE p_team_application (
    id bigserial PRIMARY KEY,
    post_id bigint NOT NULL REFERENCES p_post_panel (post_id) ON DELETE CASCADE,
    user_id bigint NOT NULL,
    role smallint NOT NULL,
    note varchar(300) NOT NULL DEFAULT '',
    status smallint NOT NULL DEFAULT 0 CHECK (status BETWEEN 0 AND 3),
    created_on bigint NOT NULL,
    modified_on bigint NOT NULL,
    UNIQUE (post_id, user_id)
);

-- Releases published on the repository of a project, for its timeline.
CREATE TABLE p_project_release (
    project_id bigint NOT NULL,
    tag varchar(64) NOT NULL,
    url varchar(500) NOT NULL,
    published_on bigint NOT NULL,
    PRIMARY KEY (project_id, tag)
);
CREATE TABLE p_project_sync (
    project_id bigint PRIMARY KEY,
    checked_on bigint NOT NULL
);

-- Where a system notice leads, as a path inside the site.
ALTER TABLE p_message ADD COLUMN link varchar(255) NOT NULL DEFAULT '';
