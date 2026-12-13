DELETE FROM p_contact_verification WHERE purpose = 'recovery';
DROP INDEX idx_contact_verification_reset_ticket;

ALTER TABLE p_contact_verification
    DROP COLUMN reset_ticket_hash,
    DROP CONSTRAINT p_contact_verification_purpose_check,
    ADD CONSTRAINT p_contact_verification_purpose_check
        CHECK (purpose IN ('bind', 'initial_password'));
