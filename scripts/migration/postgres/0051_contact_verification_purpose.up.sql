ALTER TABLE p_contact_verification
    ADD COLUMN purpose VARCHAR(16) NOT NULL DEFAULT 'bind'
        CHECK (purpose IN ('bind', 'initial_password'));
