package jinzhu

import (
	"database/sql"
	"os"
	"testing"
)

func TestCourseMediaInventory(t *testing.T) {
	conn, _ := newReviewTestDatabase(t)
	execReviewTestSQL(t, conn, `
INSERT INTO p_course(id,title,video_url) VALUES(1,'One','attachment/course/existing'),(2,'Two','');
INSERT INTO p_course_lesson(id,course_id,title,sort) VALUES(11,2,'Video',1),(12,2,'Files',0);
INSERT INTO p_attachment(id,file_size,content,purpose,mime_type,verified) VALUES
(1,500,'attachment/course/a','course_resource','video/webm',true),
(2,800,'attachment/course/b','course_attachment','text/csv',true),
(3,100,'attachment/course/c','course_attachment','text/csv',false),
(4,800,'attachment/course/d','course_attachment','application/pdf',true),
(5,900,'attachment/course/staging/d','course_resource','video/mp4',true);
INSERT INTO p_course_lesson_attachment(lesson_id,attachment_id,name,kind)
VALUES(11,1,'Video','resource'),(12,2,'CSV','attachment'),(12,3,'Pending','attachment')`)
	query, err := os.ReadFile("../../../scripts/course_media_inventory.sql")
	requireReviewTest(t, err)
	tx, err := conn.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
	requireReviewTest(t, err)
	defer tx.Rollback()
	rows, err := tx.QueryContext(t.Context(), string(query))
	requireReviewTest(t, err)
	defer rows.Close()
	want := []struct {
		scope                          string
		course                         int64
		whole                          bool
		lesson, videos, files, invalid int64
	}{
		{"course", 1, true, 0, 0, 0, 0},
		{"course", 2, false, 12, 0, 1, 1},
		{"course", 2, false, 11, 1, 0, 0},
		{"unlinked", 0, false, 0, 0, 1, 0},
	}
	for i, w := range want {
		if !rows.Next() {
			t.Fatalf("missing inventory row %d: %v", i, rows.Err())
		}
		var scope string
		var course, lesson, sort sql.NullInt64
		var whole sql.NullBool
		var videos, files, invalid int64
		requireReviewTest(t, rows.Scan(&scope, &course, &whole, &lesson, &sort, &videos, &files, &invalid))
		if scope != w.scope || course.Int64 != w.course || whole.Bool != w.whole || lesson.Int64 != w.lesson || videos != w.videos || files != w.files || invalid != w.invalid {
			t.Fatalf("inventory mismatch at row %d: %v %v %v %v %v %v %v", i, scope, course, whole, lesson, videos, files, invalid)
		}
	}
	if rows.Next() {
		t.Fatal("extra inventory rows")
	}
	requireReviewTest(t, rows.Err())
}
