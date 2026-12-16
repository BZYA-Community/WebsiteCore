CREATE TABLE p_event (
    id bigserial PRIMARY KEY,
    creator_id bigint NOT NULL,
    kind varchar(16) NOT NULL CHECK (kind IN ('hackathon', 'contest', 'talk', 'meetup')),
    title varchar(80) NOT NULL,
    summary varchar(200) NOT NULL DEFAULT '',
    body text NOT NULL DEFAULT '',
    cover text NOT NULL DEFAULT '',
    location varchar(120) NOT NULL DEFAULT '',
    url varchar(500) NOT NULL DEFAULT '',
    starts_on bigint NOT NULL,
    ends_on bigint NOT NULL CHECK (ends_on >= starts_on),
    signup_until bigint NOT NULL DEFAULT 0,
    capacity integer NOT NULL DEFAULT 0 CHECK (capacity >= 0),
    cancelled boolean NOT NULL DEFAULT false,
    created_on bigint NOT NULL,
    modified_on bigint NOT NULL,
    is_del smallint NOT NULL DEFAULT 0
);
CREATE INDEX idx_event_time ON p_event (starts_on, id) WHERE is_del = 0;

CREATE TABLE p_event_signup (
    event_id bigint NOT NULL REFERENCES p_event (id) ON DELETE CASCADE,
    user_id bigint NOT NULL,
    created_on bigint NOT NULL,
    reminded_on bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id, user_id)
);
CREATE INDEX idx_event_signup_reminder ON p_event_signup (event_id) WHERE reminded_on = 0;
