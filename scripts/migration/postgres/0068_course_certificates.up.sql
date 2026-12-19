-- Ungraded courses may issue a certificate once every current lesson is complete.
-- A configured final assessment always takes precedence over this setting.
ALTER TABLE p_course ADD COLUMN completion_certificate varchar(120) NOT NULL DEFAULT '';
