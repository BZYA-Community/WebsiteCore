DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM p_account_irc) THEN
        RAISE EXCEPTION 'cannot remove IRC authentication while links exist';
    END IF;
END $$;
DROP TABLE p_account_irc;
