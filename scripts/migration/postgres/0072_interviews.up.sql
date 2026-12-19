-- A tag, not an exclusive article category. Keep a site's existing choice.
INSERT INTO p_managed_label (scope,code,name,english,sort)
VALUES ('article_tag','interview','个人专访','Interviews',10)
ON CONFLICT DO NOTHING;
