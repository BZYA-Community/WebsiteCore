package jinzhu

import "testing"

func TestObjectKeysMigrationAfterMessageStream(t *testing.T) {
	runner, conn, _ := newPostgresMigrationTest(t)
	ctx := t.Context()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want, query string) {
		t.Helper()
		var value string
		if err := conn.QueryRowContext(ctx, query).Scan(&value); err != nil || value != want {
			t.Fatalf("%s: have %q, want %q, err=%v", query, value, want, err)
		}
	}
	if err := runner.Migrate(40); err != nil {
		t.Fatal(err)
	}
	exec(`SELECT set_config('websitecore.object_url_bases',
		'["https://bucket.example.test/","http://local.example.test/oss/site/"]', false)`)
	exec(`INSERT INTO p_user (id,username,avatar,pending_avatar) VALUES
	(901,'migration-avatar','https://third.example.test/public/image/external.png','https://bucket.example.test/public/avatar/default/a.png'),
	(902,'migration-local','http://local.example.test/oss/site/public/image/local.png',''),
	(903,'migration-review-unknown','https://bucket.example.test/other/a.png','')`)
	exec(`INSERT INTO p_review_task (kind,target_id,author_id,snapshot) VALUES
	('avatar',901,901,'https://bucket.example.test/public/avatar/default/a.png'),
	('nickname',901,901,'https://bucket.example.test/public/avatar/default/a.png')`)
	exec(`INSERT INTO p_column(id,user_id,kind,attachments) VALUES
	(901,901,'article','[{"type":3,"content":"https://bucket.example.test/public/image/a.png"},
	{"type":2,"content":"https://bucket.example.test/public/image/literal.png"},
	{"type":3,"content":"https://bucket.example.test.evil.test/public/image/c.png"}]'),
	(902,901,'article','{"type":3,"content":"https://bucket.example.test/public/image/invalid-shape.png"}')`)
	exec(`INSERT INTO p_column_submission(id,user_id,column_id,title,cover) VALUES
	(901,901,901,'A','https://bucket.example.test/public/image/submission.png')`)
	exec(`INSERT INTO p_column_comment(id,user_id,column_id,content,contents) VALUES
	(901,901,901,'text','[{"type":4,"content":"https://bucket.example.test/public/video/example.mp4"}]')`)
	for _, table := range []string{"p_comment_content", "p_course_comment_content"} {
		exec(`INSERT INTO ` + table + ` (id,type,content) VALUES
			(901,3,'https://bucket.example.test/public/image/comment.png'),
			(902,2,'https://bucket.example.test/public/image/literal.png'),
			(903,3,'https://third.example.test/public/image/external.png')`)
	}
	if err := runner.Migrate(41); err != nil {
		t.Fatal(err)
	}
	if v, dirty, err := runner.Version(); v != 41 || dirty || err != nil {
		t.Fatalf("version=%d dirty=%v err=%v", v, dirty, err)
	}
	check("public/avatar/default/a.png", "SELECT pending_avatar FROM p_user WHERE id=901")
	check("public/avatar/default/a.png", "SELECT snapshot FROM p_review_task WHERE target_id=901 AND kind='avatar'")
	check("https://bucket.example.test/public/avatar/default/a.png", "SELECT snapshot FROM p_review_task WHERE target_id=901 AND kind='nickname'")
	check("https://third.example.test/public/image/external.png", "SELECT avatar FROM p_user WHERE id=901")
	check("public/image/local.png", "SELECT avatar FROM p_user WHERE id=902")
	check("https://bucket.example.test/other/a.png", "SELECT value FROM p_objectkey_migration_unmatched WHERE table_name='p_user' AND row_id=903")
	check("public/image/a.png", "SELECT attachments->0->>'content' FROM p_column WHERE id=901")
	check("https://bucket.example.test/public/image/literal.png", "SELECT attachments->1->>'content' FROM p_column WHERE id=901")
	check("https://bucket.example.test.evil.test/public/image/c.png", "SELECT attachments->2->>'content' FROM p_column WHERE id=901")
	check("object", "SELECT jsonb_typeof(attachments) FROM p_column WHERE id=902")
	check("public/image/submission.png", "SELECT cover FROM p_column_submission WHERE id=901")
	check("public/video/example.mp4", "SELECT contents->0->>'content' FROM p_column_comment WHERE id=901")
	for _, table := range []string{"p_comment_content", "p_course_comment_content"} {
		check("public/image/comment.png", "SELECT content FROM "+table+" WHERE id=901")
		check("https://bucket.example.test/public/image/literal.png", "SELECT content FROM "+table+" WHERE id=902")
		check("https://third.example.test/public/image/external.png", "SELECT content FROM "+table+" WHERE id=903")
	}
	exec("UPDATE p_user SET avatar='public/image/replaced.png' WHERE id=902")
	if err := runner.Steps(-1); err != nil {
		t.Fatal(err)
	}
	check("https://bucket.example.test/public/avatar/default/a.png", "SELECT pending_avatar FROM p_user WHERE id=901")
	check("https://bucket.example.test/public/avatar/default/a.png", "SELECT snapshot FROM p_review_task WHERE target_id=901 AND kind='avatar'")
	check("public/image/replaced.png", "SELECT avatar FROM p_user WHERE id=902")
	check("https://bucket.example.test/public/image/submission.png", "SELECT cover FROM p_column_submission WHERE id=901")
	check("https://bucket.example.test/public/video/example.mp4", "SELECT contents->0->>'content' FROM p_column_comment WHERE id=901")
	for _, table := range []string{"p_comment_content", "p_course_comment_content"} {
		check("https://bucket.example.test/public/image/comment.png", "SELECT content FROM "+table+" WHERE id=901")
	}
	if err := runner.Migrate(41); err != nil {
		t.Fatal(err)
	}
	check("public/avatar/default/a.png", "SELECT snapshot FROM p_review_task WHERE target_id=901 AND kind='avatar'")
}
