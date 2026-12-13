-- Restore the original administrator group grant.
INSERT INTO p_identity_group_permission (group_id, permission)
SELECT id, 'content.review' FROM p_identity_group WHERE key = 'admin'
ON CONFLICT DO NOTHING;
