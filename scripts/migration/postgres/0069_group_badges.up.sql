-- Presentation only. Operators are accounts, never an assignable group.
ALTER TABLE p_identity_group
    ADD COLUMN badge_style jsonb,
    ADD COLUMN operator_badge jsonb,
    ADD CONSTRAINT operator_badge_scope CHECK (operator_badge IS NULL OR key='admin');
UPDATE p_identity_group SET operator_badge='{"label":"运维","color":"#6242A0","priority":100}' WHERE key='admin';
UPDATE p_identity_group SET badge_style='{"label":"审核员","color":"#167766","priority":70}' WHERE key='reviewer';
