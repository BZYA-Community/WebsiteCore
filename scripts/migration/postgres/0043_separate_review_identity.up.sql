-- The administrator group retains audit oversight while reviewer groups receive tasks.
DELETE FROM p_identity_group_permission AS permissions
USING p_identity_group AS groups
WHERE permissions.group_id = groups.id AND groups.key = 'admin' AND permissions.permission = 'content.review';
