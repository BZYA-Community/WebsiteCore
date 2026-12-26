CREATE FUNCTION websitecore_notify_message_stream() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.is_read = OLD.is_read AND NEW.is_del = OLD.is_del THEN
            RETURN NEW;
        END IF;
    END IF;

    -- Identical notices are folded by PostgreSQL within a transaction.
    -- Never include message contents or credentials in a notification.
    PERFORM pg_notify('websitecore_message_stream', NEW.receiver_user_id::text);
    IF NEW.type = 4 AND NEW.sender_user_id <> NEW.receiver_user_id THEN
        PERFORM pg_notify('websitecore_message_stream', NEW.sender_user_id::text);
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER websitecore_message_stream
AFTER INSERT OR UPDATE OF is_read, is_del ON p_message
FOR EACH ROW EXECUTE FUNCTION websitecore_notify_message_stream();
