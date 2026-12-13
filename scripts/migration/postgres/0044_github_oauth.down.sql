-- Removing a binding can lock out an account that uses GitHub as its only login method.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM p_account_github) THEN
        RAISE EXCEPTION 'GitHub identity migration requires an explicit rollback plan for linked accounts';
    END IF;
END $$;
DROP TABLE p_account_github;
