package jinzhu

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCommunityMigrationsRoundTrip(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	var random [6]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	schema := "ut_framework_migration_" + hex.EncodeToString(random[:])
	if err := tx.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SET LOCAL search_path TO " + schema).Error; err != nil {
		t.Fatal(err)
	}
	const directory = "../../../scripts/migration/postgres/"
	run := func(path string) {
		t.Helper()
		script, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := tx.Exec(string(script)).Error; err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), err)
		}
	}
	paths, err := filepath.Glob(directory + "*.up.sql")
	if err != nil || len(paths) == 0 {
		t.Fatal("migration files missing", err)
	}
	longProjectTitle := strings.Repeat("项", 80)
	longProjectURL := "https://example.com/" + strings.Repeat("a", 3000)
	longProjectTag := strings.Repeat("标", 40)
	for _, path := range paths {
		if filepath.Base(path) == "0036_project_module.up.sql" {
			if err := tx.Exec("INSERT INTO p_post (id,user_id,tags,created_on,modified_on) VALUES (42,7,?,1,2)", "项目, legacy-tag,"+longProjectTag).Error; err != nil {
				t.Fatal(err)
			}
			if err := tx.Exec(`INSERT INTO p_post_content (post_id,user_id,content,type,sort,created_on,modified_on) VALUES
	(42,7,?,1,1,1,2),
	(42,7,?,6,2,1,2);`, longProjectTitle, longProjectURL).Error; err != nil {
				t.Fatal(err)
			}
		}
		if filepath.Base(path) == "0073_course_enrollment.up.sql" {
			verifyLegacyEnrollment(t, tx, func() { run(path) })
		}
		run(path)
	}
	var project struct{ Title, URL string }
	if err := tx.Raw("SELECT title,url FROM p_project WHERE post_id=42").Scan(&project).Error; err != nil {
		t.Fatal(err)
	}
	if project.Title != strings.Repeat("项", 30) || project.URL != longProjectURL {
		t.Fatalf("project migration changed legacy URL or title constraint: title=%q url length=%d", project.Title, len(project.URL))
	}
	assertProjectTags := func() {
		t.Helper()
		var tags []string
		if err := tx.Raw("SELECT name FROM p_project_tag WHERE project_id=(SELECT id FROM p_project WHERE post_id=42)").Scan(&tags).Error; err != nil {
			t.Fatal(err)
		}
		got := make(map[string]bool, len(tags))
		for _, tag := range tags {
			got[tag] = true
		}
		if len(tags) != 2 || !got["legacy-tag"] || !got[strings.Repeat("标", 32)] {
			t.Fatalf("project migration tags = %q", tags)
		}
	}
	assertProjectTags()
	// The newer modules extend p_project, p_review_task and p_course_lesson.
	// Follow the real reverse order before exercising those legacy rollbacks.
	modules := []string{"0051_contact_verification_purpose", "0052_password_recovery", "0054_publication_review", "0055_community", "0056_learning", "0057_project_teams", "0058_publication_categories", "0059_lesson_format", "0060_moderated_profiles", "0061_operations", "0062_lesson_completion", "0063_review_handoff", "0064_community_reports", "0065_course_studio", "0066_program_editor", "0067_review_model", "0068_course_certificates", "0069_group_badges", "0070_review_updates", "0072_interviews", "0073_course_enrollment", "0074_program_galleries", "0075_sms_login", "0076_program_image_limit"}
	for i := len(modules) - 1; i >= 0; i-- {
		run(directory + modules[i] + ".down.sql")
	}
	run(directory + "0036_project_module.down.sql")
	run(directory + "0036_project_module.up.sql")
	assertProjectTags()
	if err := tx.Exec("INSERT INTO p_user(username) VALUES ('migration-preserved-user')").Error; err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0032_course_uploads", "0031_contact_verification", "0030_review_assignment", "0026_course_lessons"} {
		run(directory + name + ".down.sql")
	}
	for _, name := range []string{"0026_course_lessons", "0030_review_assignment", "0031_contact_verification", "0032_course_uploads", "0047_ai_moderation"} {
		run(directory + name + ".up.sql")
	}
	for _, name := range modules {
		run(directory + name + ".up.sql")
	}
	assertProjectTags()
	verifyProgramImageLimit(t, tx, directory)
	var count int64
	if err := tx.Raw("SELECT count(*) FROM p_user WHERE username='migration-preserved-user'").Scan(&count).Error; err != nil || count != 1 {
		t.Fatalf("migration removed existing user: %v", err)
	}
	for _, table := range []string{"p_course_lesson", "p_review_task", "p_contact_verification", "p_operation_log", "p_course_checkpoint", "p_course_video_open", "p_course_library", "p_community_reward", "p_reader_feedback", "p_community_program"} {
		if err := tx.Exec("SELECT 1 FROM " + table + " LIMIT 0").Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Exec("SELECT email FROM p_user LIMIT 0").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SELECT purpose,verified,mime_type,name,upload_expires_on FROM p_attachment LIMIT 0").Error; err != nil {
		t.Fatal(err)
	}
}

func verifyProgramImageLimit(t *testing.T, tx *gorm.DB, directory string) {
	t.Helper()
	const insert = `INSERT INTO p_community_program
		(title, category, location, description, starts_on, ends_on, points, manager_id, cover, images)
		SELECT 'album', 'camp', 'online', '', 1, 2, 0, id, 'cover.webp',
			(SELECT jsonb_agg(jsonb_build_object('slot', n)) FROM generate_series(1,100) n)
		FROM p_user WHERE username='migration-preserved-user'`
	if result := tx.Exec(insert); result.Error != nil || result.RowsAffected != 1 {
		t.Fatalf("100 body photos and a cover: %v", result.Error)
	}
	down, err := os.ReadFile(directory + "0076_program_image_limit.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`UPDATE p_community_program SET images=images || '[{"slot":101}]'::jsonb WHERE title='album'`,
		string(down),
	} {
		if err := tx.SavePoint("album_limit").Error; err != nil {
			t.Fatal(err)
		}
		if err := tx.Exec(statement).Error; err == nil || !strings.Contains(err.Error(), "p_community_program_images_check") {
			t.Fatalf("expected album constraint to reject change: %v", err)
		}
		if err := tx.RollbackTo("album_limit").Error; err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := tx.Raw("SELECT jsonb_array_length(images) FROM p_community_program WHERE title='album'").Scan(&count).Error; err != nil || count != 100 {
		t.Fatalf("failed downgrade changed the album (%d): %v", count, err)
	}
}

// Exercise actual pre-enrollment data without changing the remaining rollback
// fixture. A previous visit is intentionally weaker evidence than a quiz try.
func verifyLegacyEnrollment(t *testing.T, tx *gorm.DB, upgrade func()) {
	t.Helper()
	if err := tx.SavePoint("legacy_enrollment").Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec(`
 INSERT INTO p_user(id,username) VALUES (8101,'visitor'),(8102,'prior-reader'),(8103,'prior-attempt');
 INSERT INTO p_course_group(id,name) VALUES (8200,'Legacy');
 INSERT INTO p_course(id,teacher_id,group_id,title,intro) VALUES (8201,8101,8200,'Title','Intro');
 INSERT INTO p_course_lesson(id,course_id,title,intro,sort) VALUES (8202,8201,'Lesson','Intro',1);
 INSERT INTO p_course_library(user_id,course_id,saved,opened_on,last_lesson_id) VALUES (8101,8201,true,12,8202),(8102,8201,true,13,8202);
 INSERT INTO p_lesson_completion(lesson_id,user_id,revision,completed_on) VALUES (8202,8102,1,21);
 INSERT INTO p_course_checkpoint(id,course_id,manager_id,question,choices,solution,points,bonus) VALUES (8203,8201,8101,'Question','["A","B"]',1,10,10);
 INSERT INTO p_checkpoint_attempt(checkpoint_id,user_id,revision,attempts,window_start) VALUES(8203,8103,1,1,33);`).Error; err != nil {
		t.Fatal(err)
	}
	upgrade()
	var valid int64
	if err := tx.Raw(`SELECT count(*) FROM p_course_library WHERE course_id=8201 AND (
 (user_id=8101 AND saved AND last_lesson_id=8202 AND opened_on=12 AND enrolled_on=0) OR
 (user_id=8102 AND saved AND last_lesson_id=8202 AND opened_on=13 AND enrolled_on=21) OR
 (user_id=8103 AND NOT saved AND enrolled_on=33))`).Scan(&valid).Error; err != nil || valid != 3 {
		t.Fatalf("backfill preserved %d/3 legacy learners: %v", valid, err)
	}
	if err := tx.RollbackTo("legacy_enrollment").Error; err != nil {
		t.Fatal(err)
	}
}

func TestCourseMigrationPreservesLegacyRecords(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; PostgreSQL course migration integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	// A transaction-local schema exercises the actual checked-in migration SQL
	// while preserving the development database and all unrelated fixtures.
	schemaName := "ut_course_migration_" + hex.EncodeToString(buf)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	if err := tx.Exec("CREATE SCHEMA " + schemaName).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("SET LOCAL search_path TO " + schemaName).Error; err != nil {
		t.Fatal(err)
	}
	runMigration := func(name string) {
		t.Helper()
		sql, err := os.ReadFile("../../../scripts/migration/postgres/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := tx.Exec(string(sql)).Error; err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	runMigration("0022_course_module.up.sql")
	if err := tx.Exec(`CREATE TABLE p_attachment (id BIGSERIAL PRIMARY KEY, content TEXT NOT NULL);
INSERT INTO p_attachment(content) VALUES ('attachment/course/existing');
INSERT INTO p_course_group(name) VALUES ('Existing category');
INSERT INTO p_course(group_id,teacher_id,title,video_url) VALUES (1,1,'Existing course','attachment/course/existing');`).Error; err != nil {
		t.Fatal(err)
	}
	runMigration("0026_course_lessons.up.sql")
	if err := tx.Exec(`INSERT INTO p_course_lesson(course_id,title) VALUES (1,'Lesson');
INSERT INTO p_course_lesson_attachment(lesson_id,attachment_id,name,kind) VALUES (1,1,'File','resource');`).Error; err != nil {
		t.Fatal(err)
	}
	runMigration("0026_course_lessons.down.sql")
	runMigration("0026_course_lessons.up.sql")
	var course struct{ Title, VideoURL string }
	if err := tx.Raw("SELECT title,video_url FROM p_course WHERE id=1").Scan(&course).Error; err != nil || course.Title != "Existing course" || course.VideoURL != "attachment/course/existing" {
		t.Fatalf("migration changed original course: %+v, %v", course, err)
	}
	var attachments int64
	if err := tx.Raw("SELECT COUNT(*) FROM p_attachment").Scan(&attachments).Error; err != nil || attachments != 1 {
		t.Fatalf("migration deleted original uploads: %d, %v", attachments, err)
	}
}
