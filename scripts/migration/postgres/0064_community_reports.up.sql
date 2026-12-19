-- User reports are independent of pre-publication review and never enter the AI worker.
CREATE TABLE p_community_report (
 id bigserial PRIMARY KEY, kind varchar(32) NOT NULL, target_id bigint NOT NULL CHECK(target_id>0),
 author_id bigint NOT NULL, reporter_id bigint NOT NULL, category varchar(32) NOT NULL,
 details varchar(800) NOT NULL DEFAULT '', excerpt varchar(600) NOT NULL,
 fingerprint char(64) NOT NULL, created_on bigint NOT NULL,
 state varchar(16) NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','removed','dismissed','handled','stale')),
 resolution varchar(240) NOT NULL DEFAULT '', reviewer_id bigint NOT NULL DEFAULT 0, resolved_on bigint NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX idx_open_report ON p_community_report(kind,target_id,reporter_id) WHERE state='pending';
CREATE INDEX idx_report_inbox ON p_community_report(state,created_on,id);
CREATE INDEX idx_report_user ON p_community_report(reporter_id,created_on);
