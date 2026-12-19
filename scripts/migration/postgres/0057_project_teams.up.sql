-- Only accepted credit is placed into p_project_member. Pending requests are
-- separate from the public member list and confer no privileges.
CREATE TABLE p_project_invitation (
    id BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES p_project(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES p_user(id) ON DELETE CASCADE,
    role VARCHAR(16) NOT NULL CHECK(role IN ('first','second','author')),
    created_on BIGINT NOT NULL,
    UNIQUE(project_id,user_id)
);
CREATE INDEX idx_project_invited_user ON p_project_invitation(user_id,id DESC);
CREATE INDEX idx_project_teammates ON p_project_member(user_id,project_id) WHERE is_del=0;
