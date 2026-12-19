-- Only the server's selected model IDs. No request bodies or provider output.
ALTER TABLE p_review_task ADD COLUMN ai_model varchar(160) NOT NULL DEFAULT '';
