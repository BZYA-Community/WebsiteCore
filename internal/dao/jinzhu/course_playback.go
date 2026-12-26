package jinzhu

import (
	"context"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"gorm.io/gorm"
)

// Reuse the existing video-open record for signed handout downloads.
// Reopening on another device preserves the first authorization time.
func (s *communitySrv) RecordVideoOpen(ctx context.Context, uid, ref, upload int64) error {
	if uid <= 0 || ref <= 0 || upload <= 0 {
		return authz.ErrInvalid
	}
	return s.db.WithContext(ctx).Exec(communitySQL(s.db, `
		INSERT INTO $.course_video_open AS old(reference_id,user_id,attachment_id,opened_ms)
		SELECT id, ?, attachment_id, ? FROM $.course_lesson_attachment WHERE id=? AND attachment_id=?
		ON CONFLICT(reference_id,user_id) DO UPDATE SET
			opened_ms=excluded.opened_ms, attachment_id=excluded.attachment_id
		WHERE old.attachment_id <> excluded.attachment_id`), uid, time.Now().UnixMilli(), ref, upload).Error
}

// The signed open and elapsed wall time are server facts. The played interval
// is a player report, not proof of attention or a substitute for assessment.
// The upper rate allows accelerated playback up to 16x. The 80ms tolerance
// accounts for media timestamp rounding at the beginning and end of a clip.
func coversVideo(v core.WatchedVideo, elapsedMS int64) bool {
	const tolerance = 80
	return elapsedMS >= 0 && v.Ended && v.FromMS >= 0 && v.FromMS <= tolerance &&
		v.DurationMS > 0 && v.DurationMS <= elapsedMS*16+tolerance &&
		v.ToMS > v.FromMS && v.ToMS >= v.DurationMS-tolerance && v.ToMS <= v.DurationMS+tolerance
}

func requirePlayback(tx *gorm.DB, uid, lessonID int64, videos []core.WatchedVideo) error {
	var refs []struct{ ID, AttachmentID, OpenedMS int64 }
	err := tx.Raw(communitySQL(tx, `
		SELECT r.id,r.attachment_id,COALESCE(o.opened_ms,0) AS opened_ms
		FROM $.course_lesson_attachment r
		JOIN $.attachment a ON a.id=r.attachment_id
		LEFT JOIN $.course_video_open o ON o.reference_id=r.id AND o.attachment_id=r.attachment_id AND o.user_id=?
		WHERE r.lesson_id=? AND a.mime_type LIKE 'video/%'`), uid, lessonID).Scan(&refs).Error
	if err != nil {
		return err
	}
	if len(refs) != len(videos) {
		return authz.ErrDenied
	}
	if len(refs) == 0 {
		return nil
	}
	reported := make(map[int64]core.WatchedVideo, len(videos))
	for _, v := range videos {
		reported[v.ReferenceID] = v
	}
	now := time.Now().UnixMilli()
	for _, r := range refs {
		v, ok := reported[r.ID]
		if !ok || r.OpenedMS <= 0 || v.UploadID != r.AttachmentID || !coversVideo(v, now-r.OpenedMS) {
			return authz.ErrDenied
		}
	}
	return nil
}
