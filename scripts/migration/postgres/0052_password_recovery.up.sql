ALTER TABLE p_contact_verification
    DROP CONSTRAINT p_contact_verification_purpose_check,
    ADD CONSTRAINT p_contact_verification_purpose_check
        CHECK (purpose IN ('bind', 'initial_password', 'recovery')),
    ADD COLUMN reset_ticket_hash VARCHAR(64);

CREATE UNIQUE INDEX idx_contact_verification_reset_ticket
    ON p_contact_verification (reset_ticket_hash)
    WHERE reset_ticket_hash IS NOT NULL;
