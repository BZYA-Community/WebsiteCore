DELETE FROM p_contact_verification WHERE purpose = 'initial_password';
ALTER TABLE p_contact_verification DROP COLUMN purpose;
