package jinzhu

import (
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

var profileWork = regexp.MustCompile(`^/(columns|projects)/([1-9][0-9]{0,18})$`)

func profilePin(db *gorm.DB, uid int64, pin string) (bool, error) {
	if pin == "" {
		return true, nil
	}
	m := profileWork.FindStringSubmatch(pin)
	if len(m) != 3 {
		return false, nil
	}
	id, err := strconv.ParseInt(m[2], 10, 64)
	if err != nil {
		return false, nil
	}
	for _, kind := range []string{"article", "project", "paper"} {
		if (kind == "article") != (m[1] == "columns") {
			continue
		}
		cards, err := communityCards(db, 0, core.CommunityQuery{Kind: kind, ID: id, AuthorID: uid, View: "all"}, 1)
		if err != nil {
			return false, err
		}
		for _, c := range cards {
			if c.ID == id && c.AuthorID == uid && c.Kind == kind {
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *communitySrv) SetProfileVisibility(actor *ms.User, p core.ProfileVisibility) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		fresh, err := lockIdentityPolicy(tx, actor, authz.ProfileEdit)
		if err != nil {
			return err
		}
		ok, err := profilePin(tx, fresh.ID, p.Pin)
		if err != nil {
			return err
		}
		if !ok {
			return authz.ErrInvalid
		}
		body, err := json.Marshal(p)
		if err != nil {
			return err
		}
		return tx.Model(&ms.User{}).Where("id = ? AND is_del = 0", fresh.ID).Update("profile_visibility", string(body)).Error
	})
}
func readAbout(raw string) (core.About, error) {
	var a core.About
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &a); err != nil {
			return a, err
		}
	}
	if a.Cover != "" {
		a.Cover = dbr.ObjectURL(a.Cover)
	}
	return a, nil
}

// Load only the public projection for a visitor, including a self-preview.
// Never expose the ledger, exact streak length, private notes or unfinished courses.
func (s *communitySrv) CommunityProfile(actor *ms.User, uid int64, editing bool) (*core.CommunityProfile, error) {
	if uid <= 0 || (editing && (actor == nil || actor.Model == nil || actor.ID != uid || !actor.HasPermission(authz.ProfileEdit))) {
		return nil, authz.ErrDenied
	}
	var row ms.User
	fields := "id, profile_about, profile_visibility"
	if editing {
		fields += ", pending_about"
	}
	if err := s.db.Select(fields).Where("id=? AND is_del=0", uid).First(&row).Error; err != nil {
		return nil, err
	}
	out := &core.CommunityProfile{}
	var err error
	if out.About, err = readAbout(row.ProfileAbout); err != nil {
		return nil, err
	}
	if editing && row.PendingAbout != "" {
		pending, err := readAbout(row.PendingAbout)
		if err != nil {
			return nil, err
		}
		out.Pending = &pending
	}
	if row.ProfileVisibility != "" {
		if err := json.Unmarshal([]byte(row.ProfileVisibility), &out.Visibility); err != nil {
			return nil, err
		}
	}
	pinOK, err := profilePin(s.db, uid, out.Visibility.Pin)
	if err != nil {
		return nil, err
	}
	if !pinOK {
		out.Visibility.Pin = ""
	}
	if editing {
		return out, nil
	}
	if !out.Visibility.ShowLinks {
		out.About.GitHub, out.About.Website, out.About.Other = "", "", ""
	}
	if out.Visibility.ShowLevel {
		var record int64
		if err := s.db.Model(&readerState{}).Where("user_id=?", uid).Select("coalesce(max(highest_points),0)").Scan(&record).Error; err != nil {
			return nil, err
		}
		for _, threshold := range levelThresholds {
			if record >= threshold {
				out.Level++
			}
		}
	}
	if out.Visibility.ShowStreak {
		var best int
		if err := s.db.Model(&dailyCheckin{}).Where("user_id=?", uid).Select("COALESCE(MAX(streak),0)").Scan(&best).Error; err != nil {
			return nil, err
		}
		for _, days := range []int{3, 7, 14, 30, 100, 365} {
			if best >= days {
				out.Trophy = days
			}
		}
	}
	if out.Visibility.ShowCertificates && conf.CoursesEnabled() {
		const query = `SELECT id,title,certificate,awarded_on FROM (` + courseResume + `) awards WHERE awarded_on>0 AND certificate<>'' ORDER BY awarded_on DESC`
		if err := s.db.Raw(communitySQL(s.db, query), map[string]any{"uid": uid}).Scan(&out.Certificates).Error; err != nil {
			return nil, err
		}
	}
	return out, nil
}
