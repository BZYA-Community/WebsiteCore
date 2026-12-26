-- Login codes are not interchangeable with binding or recovery codes.
ALTER TABLE p_contact_verification
    DROP CONSTRAINT p_contact_verification_purpose_check,
    ADD CONSTRAINT p_contact_verification_purpose_check
        CHECK (purpose IN ('bind', 'initial_password', 'recovery', 'sms_login'));
