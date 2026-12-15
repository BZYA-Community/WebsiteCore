-- Intentionally not automatically reversible: dropping factors would bypass 2FA.
DO $$ BEGIN
    RAISE EXCEPTION 'account-security migration requires an explicit rollback plan';
END $$;
