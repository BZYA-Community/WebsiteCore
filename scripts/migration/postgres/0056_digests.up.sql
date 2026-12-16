-- One issue per week. A draft is gathered automatically; nothing is public until an editor publishes it.
CREATE TABLE p_digest (
    id bigserial PRIMARY KEY,
    week_on bigint NOT NULL UNIQUE,
    title varchar(80) NOT NULL DEFAULT '',
    intro varchar(1000) NOT NULL DEFAULT '',
    published_on bigint NOT NULL DEFAULT 0,
    editor_id bigint NOT NULL DEFAULT 0,
    created_on bigint NOT NULL,
    modified_on bigint NOT NULL
);

CREATE TABLE p_digest_item (
    digest_id bigint NOT NULL REFERENCES p_digest (id) ON DELETE CASCADE,
    position integer NOT NULL,
    kind varchar(16) NOT NULL CHECK (kind IN ('post', 'project', 'column')),
    target_id bigint NOT NULL,
    note varchar(200) NOT NULL DEFAULT '',
    PRIMARY KEY (digest_id, position),
    UNIQUE (digest_id, kind, target_id)
);
