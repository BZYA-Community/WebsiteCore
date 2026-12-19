-- Both flags belong to a revision. A human decision must never satisfy a different submission.
ALTER TABLE p_review_task
 ADD COLUMN ai_discussion boolean NOT NULL DEFAULT false,
 ADD COLUMN handoff_reason varchar(240) NOT NULL DEFAULT '',
 ADD CONSTRAINT ck_review_handoff CHECK (handoff_reason='' OR NOT ai_required);
