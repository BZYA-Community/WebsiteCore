package jinzhu

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type projectInvitation struct {
	ID        int64 `gorm:"primaryKey"`
	ProjectID int64
	UserID    int64
	Role      string
	CreatedOn int64
}

const maxCredits = 12

func validCredit(role string) bool {
	switch role {
	case "first", "second", "author":
		return true
	}
	return false
}

func createProjectTeam(tx *gorm.DB, author *ms.User, in *core.ProjectCreateInput) error {
	role := in.CreatorRole
	if role == "" {
		role = "owner"
	} else if !validCredit(role) {
		return authz.ErrInvalid
	}
	if len(in.Invites) >= maxCredits {
		return authz.ErrInvalid
	}
	if err := tx.Create(&dbr.ProjectMember{ProjectID: in.Project.ID, UserID: author.ID, Role: role}).Error; err != nil {
		return err
	}
	// Invite creation is atomic with publication. The invitation does not
	// appear in another account until the project has passed moderation.
	if len(in.Invites) > 0 && !author.HasPermission(authz.CommunityInteract) {
		return authz.ErrDenied
	}
	for _, invite := range in.Invites {
		if err := inviteCollaborator(tx, in.Project, invite); err != nil {
			return err
		}
	}
	return nil
}

// Called under the project row lock. Multiple contributors may share a
// byline rank. Keep one place per account, including pending invitations.
func checkCredit(tx *gorm.DB, projectID int64, userID int64) error {
	var seats struct {
		Count     int
		Duplicate bool
	}
	if err := tx.Raw(communitySQL(tx, `SELECT count(*) AS count, coalesce(bool_or(user_id=?), false) AS duplicate
       FROM (SELECT user_id FROM $.project_member WHERE project_id=? AND is_del=0
             UNION ALL SELECT user_id FROM $.project_invitation WHERE project_id=?) AS seats`), userID, projectID, projectID).Scan(&seats).Error; err != nil {
		return err
	}
	if seats.Count >= maxCredits || seats.Duplicate {
		return authz.ErrInvalid
	}
	return nil
}

func inviteCollaborator(tx *gorm.DB, p *dbr.Project, c core.WorkCredit) error {
	if c.UserID <= 0 || c.UserID == p.CreatorID {
		return authz.ErrInvalid
	}
	peer, err := authorStub(c.UserID).Get(tx)
	if err != nil || !peer.HasPermission(authz.CommunityInteract) || !peer.HasPermission(authz.PostView) || !validCredit(c.Role) {
		return authz.ErrInvalid
	}
	if err := checkCredit(tx, p.ID, c.UserID); err != nil {
		return err
	}
	return tx.Create(&projectInvitation{ProjectID: p.ID, UserID: c.UserID, Role: c.Role, CreatedOn: time.Now().Unix()}).Error
}

func (s *communitySrv) ChangeTeam(ctx context.Context, actor *ms.User, a core.TeamAction) error {
	if !conf.ProjectsEnabled() || a.ProjectID <= 0 {
		return authz.ErrInvalid
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fresh, err := lockIdentityPolicy(tx, actor, authz.CommunityInteract)
		if err != nil {
			return err
		}
		if !fresh.HasPermission(authz.PostView) {
			return authz.ErrDenied
		}
		var proj dbr.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND is_del=0", a.ProjectID).First(&proj).Error; err != nil {
			return err
		}
		owner := proj.CreatorID == fresh.ID
		// Withdrawal of one's own public credit is always allowed, even if the owner
		// has since unpublished the work. Ownership and edit permissions never move.
		if a.Action == "leave" {
			if owner {
				return authz.ErrDenied
			}
			return removeCredit(tx, proj.ID, fresh.ID)
		}
		if owner && a.Action == "withdraw" {
			return cancelInvitation(tx, a.ProjectID, a.InviteID, 0)
		}
		var visible int64
		if err := tx.Raw(communitySQL(tx, `SELECT count(*) FROM $.post t JOIN $.user u ON u.id=t.user_id
   WHERE t.id=? AND t.user_id=? AND t.is_del=0 AND t.visibility=90 AND t.audit_status=1 AND u.status=1 AND u.is_del=0`), proj.PostID, proj.CreatorID).Scan(&visible).Error; err != nil {
			return err
		}
		if visible != 1 {
			return authz.ErrDenied
		}
		switch a.Action {
		case "accept", "decline":
			var inv projectInvitation
			if a.InviteID <= 0 || tx.Where("id=? AND project_id=? AND user_id=?", a.InviteID, proj.ID, fresh.ID).First(&inv).Error != nil {
				return authz.ErrDenied
			}
			if err := cancelInvitation(tx, proj.ID, inv.ID, fresh.ID); err != nil {
				return err
			}
			if a.Action == "decline" {
				return nil
			}
			// Never accept a role or an invitee supplied by the responding client.
			if !validCredit(inv.Role) {
				return authz.ErrDenied
			}
			if err := checkCredit(tx, proj.ID, fresh.ID); err != nil {
				return err
			}
			return tx.Create(&dbr.ProjectMember{ProjectID: proj.ID, UserID: fresh.ID, Role: inv.Role}).Error
		case "remove", "invite", "role":
			if !owner || !fresh.HasPermission(authz.PostCreate) {
				return authz.ErrDenied
			}
			if a.Action == "invite" {
				return inviteCollaborator(tx, &proj, a.WorkCredit)
			}
			if a.Action == "remove" {
				if a.UserID <= 0 || a.UserID == fresh.ID {
					return authz.ErrDenied
				}
				return removeCredit(tx, proj.ID, a.UserID)
			}
			if (a.UserID != 0 && a.UserID != fresh.ID) || !validCredit(a.Role) {
				return authz.ErrDenied
			}
			res := tx.Model(&dbr.ProjectMember{}).Where("project_id=? AND user_id=? AND is_del=0", proj.ID, fresh.ID).Updates(map[string]any{"role": a.Role, "modified_on": time.Now().Unix()})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return authz.ErrInvalid
			}
			return nil
		}
		return authz.ErrInvalid
	})
}

func cancelInvitation(tx *gorm.DB, pid, id, userID int64) error {
	query := tx.Where("project_id=? AND id=?", pid, id)
	if userID != 0 {
		query = query.Where("user_id=?", userID)
	}
	res := query.Delete(&projectInvitation{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return authz.ErrDenied
	}
	return nil
}

func removeCredit(tx *gorm.DB, pid, userID int64) error {
	res := tx.Model(&dbr.ProjectMember{}).Where("project_id=? AND user_id=? AND is_del=0", pid, userID).Updates(map[string]any{"is_del": 1, "deleted_on": time.Now().Unix()})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return authz.ErrDenied
	}
	return nil
}

const approvedWorkJoin = ` JOIN $.post t ON t.id=p.post_id AND t.user_id=p.creator_id AND t.audit_status=1 AND t.visibility=90 AND t.is_del=0
 JOIN $.user owner ON owner.id=p.creator_id AND owner.status=1 AND owner.is_del=0 `

func teamViewer(db *gorm.DB, actor *ms.User) (*ms.User, error) {
	if actor == nil || actor.Model == nil || actor.ID < 1 {
		return nil, authz.ErrDenied
	}
	u, err := authorStub(actor.ID).Get(db)
	if err != nil {
		return nil, err
	}
	if !u.HasPermission(authz.PostView) || u.OAuthPhonePending() {
		return nil, authz.ErrDenied
	}
	return u, nil
}

func (s *communitySrv) TeamOverview(ctx context.Context, actor *ms.User, pid int64) (*core.TeamOverview, error) {
	db := s.db.WithContext(ctx)
	viewer, err := teamViewer(db, actor)
	if err != nil {
		return nil, err
	}
	uid := viewer.ID
	out := &core.TeamOverview{Invitations: []*core.Invitation{}}
	if pid < 0 {
		return nil, authz.ErrInvalid
	}
	ids := []int64{}
	if conf.ProjectsEnabled() {
		q := `SELECT i.id,i.project_id,p.title,p.kind,i.role,i.user_id=? AS incoming,
 CASE WHEN i.user_id=? THEN p.creator_id ELSE i.user_id END AS peer_id FROM $.project_invitation i
 JOIN $.project p ON p.id=i.project_id ` + approvedWorkJoin + ` WHERE p.is_del=0 AND (p.creator_id=? OR i.user_id=?) AND (?=0 OR p.id=?) ORDER BY i.id DESC LIMIT 100`
		if err := db.Raw(communitySQL(db, q), uid, uid, uid, uid, pid, pid).Scan(&out.Invitations).Error; err != nil {
			return nil, err
		}
		for _, row := range out.Invitations {
			ids = append(ids, row.PeerID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	people, err := getUsersByIDs(db, ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]*ms.UserFormated{}
	for _, person := range people {
		if person.Status == ms.UserStatusNormal {
			byID[person.ID] = person.Format()
		}
	}
	for _, row := range out.Invitations {
		row.Peer = byID[row.PeerID]
		if row.Peer == nil {
			row.Peer = ms.GhostUserFormated
		}
	}
	return out, nil
}

func (s *communitySrv) FindCollaborators(ctx context.Context, actor *ms.User, scope, query string) (*core.Directory, error) {
	db := s.db.WithContext(ctx)
	if actor == nil || actor.Model == nil || actor.ID <= 0 {
		return nil, authz.ErrDenied
	}
	current, err := authorStub(actor.ID).Get(db)
	if err != nil || !current.HasPermission(authz.PostView) {
		return nil, authz.ErrDenied
	}
	query = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(query), "@"))
	if utf8.RuneCountInString(query) > 64 {
		return nil, authz.ErrInvalid
	}
	result := &core.Directory{People: []*ms.UserFormated{}}
	// Public contact suggestions contain staff only. Finding a classmate for a
	// byline requires their exact account name; there is no directory of minors.
	where := "u.is_del=0 AND u.status=1 AND u.id<>?"
	args := []any{current.ID}
	switch scope {
	case "authors":
		if !conf.ProjectsEnabled() || !current.HasPermission(authz.PostCreate) || !current.HasPermission(authz.CommunityInteract) {
			return nil, authz.ErrDenied
		}
	case "contact":
		if !current.HasPermission(authz.MessageInitiate) && !current.HasPermission(authz.MessageReply) {
			return nil, authz.ErrDenied
		}
	default:
		return nil, authz.ErrInvalid
	}
	if scope == "authors" || (scope == "contact" && current.CommunityRole() != "" && query != "") {
		if query == "" {
			return result, nil
		}
		where += " AND lower(u.username)=lower(?)"
		args = append(args, query)
	} else {
		where += " AND " + staffContactSQL()
		if query != "" {
			where += " AND (strpos(lower(u.username),lower(?))>0 OR strpos(lower(u.nickname),lower(?))>0)"
			args = append(args, query, query)
		}
	}
	var ids []int64
	if err := db.Raw(communitySQL(db, "SELECT u.id FROM $.user u WHERE "+where+" ORDER BY u.id LIMIT 50"), args...).Scan(&ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return result, nil
	}
	users, err := getUsersByIDs(db, ids)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		switch scope {
		case "contact":
			if !current.CanChatWith(u) || !u.HasPermission(authz.MessageReply) {
				continue
			}
		case "authors":
			if !u.HasPermission(authz.CommunityInteract) || !u.HasPermission(authz.PostView) {
				continue
			}
		}
		result.People = append(result.People, u.Format())
	}
	return result, nil
}
