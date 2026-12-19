package jinzhu

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	communityProgram core.Program
	programMember    struct {
		ProgramID   int64 `gorm:"primaryKey"`
		UserID      int64 `gorm:"primaryKey"`
		JoinedOn    int64
		AttendedOn  int64
		ConfirmedBy *int64
	}
)

// Read the grants associated with the current account, including the guest
// policy, instead of interpreting an avatar label as an authorization rule.
func communityViewer(db *gorm.DB, actor *ms.User, grant string) (int64, error) {
	if actor != nil && actor.Model != nil && actor.ID > 0 {
		fresh, err := authorStub(actor.ID).Get(db)
		if err != nil {
			return 0, err
		}
		if !fresh.HasPermission(grant) {
			return 0, authz.ErrDenied
		}
		return fresh.ID, nil
	}
	guest := &ms.User{Status: ms.UserStatusNormal}
	if err := dbr.LoadUserIdentities(db, guest); err != nil {
		return 0, err
	}
	if !guest.HasPermission(grant) {
		return 0, authz.ErrDenied
	}
	return 0, nil
}

func (s *communitySrv) Programs(ctx context.Context, actor *ms.User, q core.ProgramRequest) (*core.ProgramList, error) {
	db := s.db.WithContext(ctx)
	uid, err := communityViewer(db, actor, authz.PostView)
	if err != nil {
		return nil, err
	}
	if q.ID < 0 || q.Offset < 0 || q.Offset > 10000 {
		return nil, authz.ErrInvalid
	}
	if q.Mine && uid == 0 {
		return nil, authz.ErrDenied
	}
	// Active and future events are chronological. Past events follow in reverse
	// time order. A join is always viewer-specific, including for administrators.
	const query = `SELECT p.*, (SELECT count(*) FROM $.program_member r WHERE r.program_id=p.id) AS participants, m.joined_on IS NOT NULL AS joined,COALESCE(m.attended_on>0,false) AS attended
 FROM $.community_program p LEFT JOIN $.program_member m ON m.program_id=p.id AND m.user_id=@uid
 WHERE (@id = 0 OR p.id = @id) AND (NOT @mine OR m.joined_on IS NOT NULL)
 ORDER BY (p.ends_on>@now) DESC, CASE WHEN p.ends_on>@now THEN p.starts_on ELSE -p.starts_on END, p.id
 OFFSET @offset LIMIT 61`
	list := &core.ProgramList{Items: []*core.Program{}}
	if err := db.Raw(communitySQL(db, query), map[string]any{"id": q.ID, "uid": uid, "now": time.Now().Unix(), "mine": q.Mine, "offset": q.Offset}).Scan(&list.Items).Error; err != nil {
		return nil, err
	}
	if len(list.Items) > 60 {
		list.Items = list.Items[:60]
		list.HasMore = true
	}
	for _, item := range list.Items {
		item.Cover = dbr.ObjectURL(item.Cover)
		for i := range item.Images {
			item.Images[i].URL = dbr.ObjectURL(item.Images[i].URL)
		}
	}
	return list, nil
}

func programDetails(p *core.Program) error {
	p.Summary = strings.TrimSpace(p.Summary)
	p.Organizer = strings.TrimSpace(p.Organizer)
	p.Audience = strings.TrimSpace(p.Audience)
	p.MoreURL = strings.TrimSpace(p.MoreURL)
	if p.Mode != "" && p.Mode != "online" && p.Mode != "onsite" && p.Mode != "hybrid" {
		return authz.ErrInvalid
	}
	if p.Capacity < 0 || p.Capacity > 100000 || p.OpensOn < 0 || p.ClosesOn < 0 || p.OpensOn >= p.EndsOn || (p.ClosesOn > 0 && (p.ClosesOn <= p.OpensOn || p.ClosesOn > p.EndsOn)) {
		return authz.ErrInvalid
	}
	if utf8.RuneCountInString(p.Summary) > 240 || utf8.RuneCountInString(p.Organizer) > 120 || utf8.RuneCountInString(p.Audience) > 200 || len(p.MoreURL) > 1024 || len(p.Cover) > 255 || len(p.Images) > core.MaxProgramImages || len(p.Agenda) > 40 {
		return authz.ErrInvalid
	}
	if p.MoreURL != "" {
		u, err := url.ParseRequestURI(p.MoreURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(p.MoreURL, "\\ \t\r\n") {
			return authz.ErrInvalid
		}
	}
	if p.Images == nil {
		p.Images = []core.ProgramImage{}
	}
	if p.Agenda == nil {
		p.Agenda = []core.ProgramSession{}
	}
	slots := map[int]bool{}
	for _, image := range p.Images {
		if image.Slot < 1 || image.Slot > 99999 || slots[image.Slot] || image.URL == "" || len(image.URL) > 255 {
			return authz.ErrInvalid
		}
		slots[image.Slot] = true
	}
	for i := range p.Agenda {
		v := &p.Agenda[i]
		v.Time = strings.TrimSpace(v.Time)
		v.Title = strings.TrimSpace(v.Title)
		v.Speaker = strings.TrimSpace(v.Speaker)
		v.Detail = strings.TrimSpace(v.Detail)
		if v.Title == "" || utf8.RuneCountInString(v.Title) > 120 || utf8.RuneCountInString(v.Time) > 48 || utf8.RuneCountInString(v.Speaker) > 100 || utf8.RuneCountInString(v.Detail) > 480 {
			return authz.ErrInvalid
		}
	}
	p.Participants = 0
	return nil
}

func (s *communitySrv) SaveProgram(ctx context.Context, actor *ms.User, in core.Program) (*core.Program, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Category = strings.TrimSpace(in.Category)
	in.Location = strings.TrimSpace(in.Location)
	in.Description = strings.TrimSpace(in.Description)
	if in.ID < 0 || in.Revision < 0 || in.Points < 0 || in.Points > 150 || in.Title == "" || in.Category == "" || in.Location == "" || in.StartsOn <= 0 || in.EndsOn <= in.StartsOn || in.EndsOn > 253402300799 ||
		utf8.RuneCountInString(in.Title) > 120 || utf8.RuneCountInString(in.Category) > 40 || utf8.RuneCountInString(in.Location) > 160 || utf8.RuneCountInString(in.Description) > 32000 {
		return nil, authz.ErrInvalid
	}
	if err := programDetails(&in); err != nil {
		return nil, err
	}
	in.Joined, in.Attended = false, false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockIdentityPolicy(tx, actor, authz.ContentManage)
		if err != nil {
			return err
		}
		in.ManagerID = user.ID
		p := (*communityProgram)(&in)
		if in.ID == 0 {
			if err := checkLabel(tx, "program", in.Category); err != nil {
				return err
			}
			if in.Revision != 0 {
				return authz.ErrInvalid
			}
			in.Revision = 1
			if err := tx.Create(p).Error; err != nil {
				return err
			}
			return dbr.AppendOperationLog(tx, user.ID, "create", "program", in.ID, nil, p)
		}
		var prior communityProgram
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&prior, in.ID).Error; err != nil {
			return err
		}
		if in.Category != prior.Category {
			if err := checkLabel(tx, "program", in.Category); err != nil {
				return err
			}
		}
		if in.Revision != prior.Revision {
			return authz.ErrInvalid
		}
		if prior.StartsOn <= time.Now().Unix() && (prior.Points != in.Points || prior.StartsOn != in.StartsOn || prior.EndsOn != in.EndsOn) {
			return authz.ErrDenied
		}
		if err := tx.Model(&programMember{}).Where("program_id=?", in.ID).Count(&in.Participants).Error; err != nil {
			return err
		}
		if in.Capacity > 0 && in.Participants > int64(in.Capacity) {
			return authz.ErrInvalid
		}
		in.Revision++
		if err := tx.Select("mode", "summary", "organizer", "audience", "cover", "images", "agenda", "more_url", "capacity", "opens_on", "closes_on", "title", "category", "location", "description", "starts_on", "ends_on", "points", "revision", "manager_id").Updates(p).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "update", "program", in.ID, &prior, p)
	})
	return &in, err
}

func (s *communitySrv) ChangeParticipation(ctx context.Context, actor *ms.User, in core.Participation) (*core.Program, error) {
	return s.participateAt(ctx, actor, in, time.Now().Unix())
}

func (s *communitySrv) participateAt(ctx context.Context, actor *ms.User, in core.Participation, now int64) (*core.Program, error) {
	if in.ProgramID <= 0 {
		return nil, authz.ErrInvalid
	}
	var p communityProgram
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		grant := authz.CommunityInteract
		if in.Action == "confirm" {
			grant = authz.ContentManage
		}
		user, err := lockCommunityActor(tx, actor, grant)
		if err != nil {
			return err
		}
		uid := user.ID
		if in.Action == "confirm" {
			if in.UserID <= 0 || in.UserID == user.ID {
				return authz.ErrDenied
			}
			target, err := authorStub(in.UserID).Get(tx)
			if err != nil || !target.HasPermission(authz.PostView) {
				return authz.ErrDenied
			}
			uid = in.UserID
		} else if in.UserID != 0 || !user.HasPermission(authz.PostView) {
			return authz.ErrDenied
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, in.ProgramID).Error; err != nil {
			return err
		}
		var m programMember
		row := tx.Where("program_id=? AND user_id=?", p.ID, uid).Limit(1).Find(&m)
		if row.Error != nil {
			return row.Error
		}
		p.Joined, p.Attended = row.RowsAffected > 0, m.AttendedOn > 0
		// All registrations and capacity edits serialize under the same program lock.
		if err := tx.Model(&programMember{}).Where("program_id=?", p.ID).Count(&p.Participants).Error; err != nil {
			return err
		}
		switch in.Action {
		case "join":
			if p.Joined {
				return nil
			}
			if now >= p.EndsOn || now < p.OpensOn || (p.ClosesOn != 0 && now >= p.ClosesOn) || (p.Capacity != 0 && p.Participants >= int64(p.Capacity)) {
				return authz.ErrDenied
			}
			p.Joined = true
			p.Participants++
			return tx.Create(&programMember{ProgramID: p.ID, UserID: uid, JoinedOn: now}).Error
		case "leave":
			if p.Attended || now >= p.EndsOn {
				return authz.ErrDenied
			}
			if !p.Joined {
				return nil
			}
			p.Joined = false
			p.Participants--
			return tx.Delete(&m).Error
		case "confirm":
			if !p.Joined || now < p.StartsOn {
				return authz.ErrDenied
			}
			if p.Attended {
				return nil
			}
			if err := tx.Model(&m).Updates(map[string]any{"attended_on": now, "confirmed_by": user.ID}).Error; err != nil {
				return err
			}
			p.Attended = true
			if p.Points > 0 {
				if err := awardOnce(tx, communityReward{UserID: uid, Reason: "program", SourceID: p.ID, Amount: int64(p.Points), Title: p.Title, CreatedOn: now}); err != nil {
					return err
				}
			}
			return dbr.AppendOperationLog(tx, user.ID, "confirm", "program", p.ID, nil, map[string]any{"user_id": uid, "points": p.Points})
		default:
			return authz.ErrInvalid
		}
	})
	return (*core.Program)(&p), err
}

func (s *communitySrv) ProgramRoster(ctx context.Context, actor *ms.User, id int64, offset int) (*core.ProgramRoster, error) {
	if id <= 0 || offset < 0 || offset > 10000 {
		return nil, authz.ErrInvalid
	}
	db := s.db.WithContext(ctx)
	if uid, err := communityViewer(db, actor, authz.ContentManage); err != nil || uid == 0 {
		return nil, authz.ErrDenied
	}
	const query = `SELECT m.user_id,COALESCE(NULLIF(u.nickname,''),u.username) AS nickname, m.attended_on
 FROM $.program_member m JOIN $.user u ON u.id=m.user_id AND u.is_del=0 AND u.status=1
 WHERE m.program_id=? ORDER BY m.joined_on,m.user_id OFFSET ? LIMIT 61`
	list := &core.ProgramRoster{Items: []core.Attendance{}}
	if err := db.Raw(communitySQL(db, query), id, offset).Scan(&list.Items).Error; err != nil {
		return nil, err
	}
	if len(list.Items) > 60 {
		list.Items = list.Items[:60]
		list.HasMore = true
	}
	return list, nil
}
