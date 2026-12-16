package jinzhu

import (
	"errors"
	"fmt"
	"slices"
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

type postPanelSrv struct{ db *gorm.DB }

// createPostPanel records the state row for the panel inside a post, in the
// transaction that creates the post.
func createPostPanel(tx *gorm.DB, post *ms.Post, contents []*ms.PostContent) error {
	for _, content := range contents {
		if content.Type != ms.ContentTypePanel {
			continue
		}
		spec, err := ms.ParsePanel(content.Content)
		if err != nil {
			return err
		}
		if spec.Kind == ms.PanelUpdate {
			var member int64
			if err := tx.Model(&dbr.ProjectMember{}).
				Joins("JOIN "+projectTablePrefix()+"project AS project ON project.id = project_id AND project.is_del = 0").
				Where("project_id = ? AND user_id = ?", spec.ProjectID, post.UserID).Count(&member).Error; err != nil {
				return err
			}
			if member == 0 {
				return authz.ErrDenied
			}
		}
		return tx.Create(&dbr.PostPanel{PostID: post.ID, Kind: spec.Kind, ClosesOn: spec.ClosesOn,
			ProjectID: spec.ProjectID, CreatedOn: time.Now().Unix()}).Error
	}
	return nil
}

// panelVisible limits a query on p_post AS post to what a listing may show.
func panelVisible(db *gorm.DB, viewer *ms.User) *gorm.DB {
	db = db.Where("post.is_del = 0")
	if viewer != nil {
		return db.Where("(post.audit_status = ? AND post.visibility = ?) OR post.user_id = ?", ms.PostAuditApproved, ms.PostVisitPublic, viewer.ID)
	}
	return db.Where("post.audit_status = ? AND post.visibility = ?", ms.PostAuditApproved, ms.PostVisitPublic)
}

func (s *postPanelSrv) spec(tx *gorm.DB, postID int64) (*ms.PanelSpec, error) {
	var content dbr.PostContent
	if err := tx.Where("post_id = ? AND type = ? AND is_del = 0", postID, ms.ContentTypePanel).First(&content).Error; err != nil {
		return nil, err
	}
	return ms.ParsePanel(content.Content)
}

// lockPanel takes the panel for a change after checking that the actor may see
// the post. A post still under review takes no part in anything.
func (s *postPanelSrv) lockPanel(tx *gorm.DB, actor *ms.User, postID int64, kinds ...string) (*ms.Post, *dbr.PostPanel, error) {
	if actor == nil || actor.Model == nil {
		return nil, nil, authz.ErrDenied
	}
	var post ms.Post
	if err := tx.Where("id = ? AND is_del = 0", postID).First(&post).Error; err != nil {
		return nil, nil, err
	}
	if err := requirePostAccessTx(tx, actor, &post); err != nil {
		return nil, nil, err
	}
	if post.AuditStatus != ms.PostAuditApproved {
		return nil, nil, authz.ErrDenied
	}
	var panel dbr.PostPanel
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("post_id = ?", postID).First(&panel).Error; err != nil {
		return nil, nil, err
	}
	if !slices.Contains(kinds, panel.Kind) {
		return nil, nil, authz.ErrInvalid
	}
	return &post, &panel, nil
}

func (s *postPanelSrv) VotePanel(actor *ms.User, postID int64, options []int) error {
	now := time.Now().Unix()
	return s.db.Transaction(func(tx *gorm.DB) error {
		_, panel, err := s.lockPanel(tx, actor, postID, ms.PanelPoll)
		if err != nil {
			return err
		}
		if panel.Closed(now) {
			return core.ErrPanelClosed
		}
		spec, err := s.spec(tx, postID)
		if err != nil {
			return err
		}
		picked := slices.Clone(options)
		slices.Sort(picked)
		picked = slices.Compact(picked)
		if len(picked) == 0 || len(picked) != len(options) || (!spec.Multiple && len(picked) > 1) ||
			picked[0] < 0 || picked[len(picked)-1] >= len(spec.Options) {
			return authz.ErrInvalid
		}
		var before int64
		if err := tx.Model(&dbr.PostVote{}).Where("post_id = ? AND user_id = ?", postID, actor.ID).Count(&before).Error; err != nil {
			return err
		}
		if before > 0 {
			return core.ErrPanelAnswered
		}
		votes := make([]*dbr.PostVote, 0, len(picked))
		for _, option := range picked {
			votes = append(votes, &dbr.PostVote{PostID: postID, UserID: actor.ID, Option: option, CreatedOn: now})
		}
		return tx.Create(&votes).Error
	})
}

func (s *postPanelSrv) AcceptAnswer(actor *ms.User, postID, commentID int64) error {
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		post, panel, err := s.lockPanel(tx, actor, postID, ms.PanelQuestion)
		if err != nil {
			return err
		}
		if post.UserID != actor.ID && !actor.HasPermission(authz.ContentManage) {
			return authz.ErrDenied
		}
		if commentID == panel.AnswerID {
			return nil
		}
		now := time.Now().Unix()
		if commentID == 0 {
			return tx.Model(panel).Updates(map[string]any{"answer_id": 0, "closed_on": 0}).Error
		}
		var comment ms.Comment
		if err := tx.Where("id = ? AND post_id = ? AND is_del = 0 AND audit_status = ?", commentID, postID, ms.PostAuditApproved).First(&comment).Error; err != nil {
			return err
		}
		if err := tx.Model(panel).Updates(map[string]any{"answer_id": commentID, "closed_on": now}).Error; err != nil {
			return err
		}
		if comment.UserID == actor.ID {
			return nil
		}
		return notify(tx, &ms.Message{SenderUserID: actor.ID, ReceiverUserID: comment.UserID, Type: ms.MsgTypeSystem,
			Brief: "采纳了你的回答", PostID: postID, CommentID: commentID})
	})
}

func (s *postPanelSrv) ClosePanel(actor *ms.User, postID int64, closed bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		post, panel, err := s.lockPanel(tx, actor, postID, ms.PanelPoll, ms.PanelTeam)
		if err != nil {
			return err
		}
		if post.UserID != actor.ID && !actor.HasPermission(authz.ContentManage) {
			return authz.ErrDenied
		}
		now := time.Now().Unix()
		if closed {
			if panel.Closed(now) {
				return nil
			}
			return tx.Model(panel).Update("closed_on", now).Error
		}
		// Results have been shown once a poll is closed, so it stays closed.
		if panel.Kind == ms.PanelPoll || (panel.ClosesOn > 0 && panel.ClosesOn <= now) {
			return core.ErrPanelClosed
		}
		return tx.Model(panel).Update("closed_on", 0).Error
	})
}

func (s *postPanelSrv) ApplyTeam(actor *ms.User, postID int64, role int, note string) error {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > 300 {
		return authz.ErrInvalid
	}
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		post, panel, err := s.lockPanel(tx, actor, postID, ms.PanelTeam)
		if err != nil {
			return err
		}
		now := time.Now().Unix()
		if panel.Closed(now) {
			return core.ErrPanelClosed
		}
		if post.UserID == actor.ID {
			return authz.ErrInvalid
		}
		spec, err := s.spec(tx, postID)
		if err != nil {
			return err
		}
		if role < 0 || role >= len(spec.Roles) {
			return authz.ErrInvalid
		}
		if full, err := teamRoleFull(tx, postID, role, spec); err != nil {
			return err
		} else if full {
			return core.ErrTeamRoleFull
		}
		var previous dbr.TeamApplication
		err = tx.Where("post_id = ? AND user_id = ?", postID, actor.ID).First(&previous).Error
		switch {
		case err == nil && previous.Status != ms.TeamWithdrawn:
			return core.ErrPanelAnswered
		case err == nil:
			err = tx.Model(&previous).Updates(map[string]any{"role": role, "note": note, "status": ms.TeamPending, "modified_on": now}).Error
		case errors.Is(err, gorm.ErrRecordNotFound):
			err = tx.Create(&dbr.TeamApplication{PostID: postID, UserID: actor.ID, Role: role, Note: note, CreatedOn: now, ModifiedOn: now}).Error
		}
		if err != nil {
			return err
		}
		return notify(tx, &ms.Message{SenderUserID: actor.ID, ReceiverUserID: post.UserID, Type: ms.MsgTypeSystem,
			Brief: fmt.Sprintf("想加入你的队伍，担任「%s」", spec.Roles[role].Name), Content: note, PostID: postID})
	})
}

func teamRoleFull(tx *gorm.DB, postID int64, role int, spec *ms.PanelSpec) (bool, error) {
	var taken int64
	err := tx.Model(&dbr.TeamApplication{}).Where("post_id = ? AND role = ? AND status = ?", postID, role, ms.TeamAccepted).Count(&taken).Error
	return taken >= int64(spec.Roles[role].Seats), err
}

func (s *postPanelSrv) WithdrawTeam(actor *ms.User, postID int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if _, _, err := s.lockPanel(tx, actor, postID, ms.PanelTeam); err != nil {
			return err
		}
		// Someone already turned down cannot use this to apply again.
		result := tx.Model(&dbr.TeamApplication{}).
			Where("post_id = ? AND user_id = ? AND status IN ?", postID, actor.ID, []int{ms.TeamPending, ms.TeamAccepted}).
			Updates(map[string]any{"status": ms.TeamWithdrawn, "modified_on": time.Now().Unix()})
		if result.Error == nil && result.RowsAffected == 0 {
			return authz.ErrInvalid
		}
		return result.Error
	})
}

func (s *postPanelSrv) DecideTeam(actor *ms.User, applicationID int64, accept bool) error {
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		var application dbr.TeamApplication
		if err := tx.First(&application, applicationID).Error; err != nil {
			return err
		}
		post, panel, err := s.lockPanel(tx, actor, application.PostID, ms.PanelTeam)
		if err != nil {
			return err
		}
		if post.UserID != actor.ID {
			return authz.ErrDenied
		}
		// The panel lock orders decisions; read again what it protects.
		if err := tx.First(&application, applicationID).Error; err != nil {
			return err
		}
		spec, err := s.spec(tx, post.ID)
		if err != nil {
			return err
		}
		now := time.Now().Unix()
		status, brief := ms.TeamDeclined, "这次没有选你加入队伍"
		if accept {
			status, brief = ms.TeamAccepted, fmt.Sprintf("欢迎你加入队伍，担任「%s」", spec.Roles[application.Role].Name)
		}
		if application.Status == status {
			return nil
		}
		if application.Status == ms.TeamWithdrawn || (accept && application.Status != ms.TeamPending) {
			return authz.ErrInvalid
		}
		if accept {
			if full, err := teamRoleFull(tx, post.ID, application.Role, spec); err != nil {
				return err
			} else if full {
				return core.ErrTeamRoleFull
			}
		}
		if err := tx.Model(&application).Updates(map[string]any{"status": status, "modified_on": now}).Error; err != nil {
			return err
		}
		if accept && panel.ClosedOn == 0 {
			seats := 0
			for _, role := range spec.Roles {
				seats += role.Seats
			}
			var taken int64
			if err := tx.Model(&dbr.TeamApplication{}).Where("post_id = ? AND status = ?", post.ID, ms.TeamAccepted).Count(&taken).Error; err != nil {
				return err
			}
			if taken >= int64(seats) {
				if err := tx.Model(panel).Update("closed_on", now).Error; err != nil {
					return err
				}
			}
		}
		return notify(tx, &ms.Message{SenderUserID: actor.ID, ReceiverUserID: application.UserID, Type: ms.MsgTypeSystem, Brief: brief, PostID: post.ID})
	})
}

func (s *postPanelSrv) TeamApplications(actor *ms.User, postID int64) ([]*ms.TeamApplication, error) {
	var post ms.Post
	if err := s.db.Where("id = ? AND is_del = 0", postID).First(&post).Error; err != nil {
		return nil, err
	}
	if actor == nil || post.UserID != actor.ID {
		return nil, authz.ErrDenied
	}
	var rows []*ms.TeamApplication
	if err := s.db.Where("post_id = ? AND status <> ?", postID, ms.TeamWithdrawn).Order("status, id").Limit(200).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, s.attachPeople(rows)
}

func (s *postPanelSrv) attachPeople(rows []*ms.TeamApplication) error {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	users, err := getUsersByIDs(s.db, ids)
	if err != nil {
		return err
	}
	people := make(map[int64]*dbr.UserFormated, len(users))
	for _, user := range users {
		people[user.ID] = user.Format()
	}
	for _, row := range rows {
		if row.User = people[row.UserID]; row.User == nil {
			row.User = ms.GhostUserFormated
		}
	}
	return nil
}

func (s *postPanelSrv) PanelStates(viewer *ms.User, postIDs []int64) ([]*core.PanelState, error) {
	states := []*core.PanelState{}
	if len(postIDs) == 0 {
		return states, nil
	}
	var panels []*dbr.PostPanel
	if err := s.db.Where("post_id IN ?", postIDs).Find(&panels).Error; err != nil {
		return nil, err
	}
	var posts []*ms.Post
	if err := s.db.Where("id IN ? AND is_del = 0", postIDs).Find(&posts).Error; err != nil {
		return nil, err
	}
	owners := map[int64]int64{}
	reader := viewer
	if reader == nil {
		reader = &ms.User{Model: &ms.Model{ID: -1}, Status: ms.UserStatusNormal, Permissions: []string{authz.PostView}}
	}
	for _, post := range posts {
		if err := requirePostAccessTx(s.db, reader, post); err == nil {
			owners[post.ID] = post.UserID
		} else if !errors.Is(err, authz.ErrDenied) {
			return nil, err
		}
	}
	now := time.Now().Unix()
	for _, panel := range panels {
		owner, visible := owners[panel.PostID]
		if !visible {
			continue
		}
		state := &core.PanelState{PostID: panel.PostID, Kind: panel.Kind, Closed: panel.Closed(now), ClosesOn: panel.ClosesOn, ProjectID: panel.ProjectID}
		var err error
		switch panel.Kind {
		case ms.PanelPoll:
			err = s.pollState(state, reader.ID, reader.ID == owner)
		case ms.PanelQuestion:
			err = s.questionState(state, panel)
		case ms.PanelTeam:
			err = s.teamState(state, reader.ID, reader.ID == owner)
		}
		if err == nil && panel.ProjectID > 0 {
			err = s.projectState(state, viewer)
		}
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return states, nil
}

func (s *postPanelSrv) pollState(state *core.PanelState, viewerID int64, owner bool) error {
	var votes []*dbr.PostVote
	if err := s.db.Where("post_id = ? AND user_id = ?", state.PostID, viewerID).Order("option").Find(&votes).Error; err != nil {
		return err
	}
	for _, vote := range votes {
		state.Voted = append(state.Voted, vote.Option)
	}
	if err := s.db.Model(&dbr.PostVote{}).Where("post_id = ?", state.PostID).Distinct("user_id").Count(&state.Voters).Error; err != nil {
		return err
	}
	if len(votes) == 0 && !owner && !state.Closed {
		return nil
	}
	spec, err := s.spec(s.db, state.PostID)
	if err != nil {
		return err
	}
	var totals []struct {
		Option int
		Total  int64
	}
	if err := s.db.Model(&dbr.PostVote{}).Select("option, COUNT(*) AS total").Where("post_id = ?", state.PostID).Group("option").Scan(&totals).Error; err != nil {
		return err
	}
	state.Counts = make([]int64, len(spec.Options))
	for _, item := range totals {
		if item.Option < len(state.Counts) {
			state.Counts[item.Option] = item.Total
		}
	}
	return nil
}

// questionState forgets an accepted comment that has since been removed.
func (s *postPanelSrv) questionState(state *core.PanelState, panel *dbr.PostPanel) error {
	state.Closed = false
	if panel.AnswerID == 0 {
		return nil
	}
	var found int64
	if err := s.db.Model(&dbr.Comment{}).Where("id = ? AND audit_status = ?", panel.AnswerID, ms.PostAuditApproved).Count(&found).Error; err != nil {
		return err
	}
	if found > 0 {
		state.AnswerID, state.Closed = panel.AnswerID, true
	}
	return nil
}

func (s *postPanelSrv) teamState(state *core.PanelState, viewerID int64, owner bool) error {
	var rows []*ms.TeamApplication
	if err := s.db.Where("post_id = ? AND (status = ? OR user_id = ?)", state.PostID, ms.TeamAccepted, viewerID).Order("id").Find(&rows).Error; err != nil {
		return err
	}
	if err := s.attachPeople(rows); err != nil {
		return err
	}
	for _, row := range rows {
		if row.UserID == viewerID {
			state.Mine = row
		}
		if row.Status == ms.TeamAccepted {
			// Notes are between the applicant and the owner.
			member := *row
			member.Note = ""
			state.Members = append(state.Members, &member)
		}
	}
	if !owner {
		return nil
	}
	return s.db.Model(&dbr.TeamApplication{}).Where("post_id = ? AND status = ?", state.PostID, ms.TeamPending).Count(&state.Waiting).Error
}

func (s *postPanelSrv) projectState(state *core.PanelState, viewer *ms.User) error {
	var project dbr.Project
	err := projectVisibleScope(s.db, viewer).Select("project.*").Where("project.id = ?", state.ProjectID).Take(&project).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		state.ProjectID = 0
		return nil
	}
	state.ProjectTitle = project.Title
	return err
}

func (s *postPanelSrv) ListPanelPosts(viewer *ms.User, query core.PanelQuery) ([]*ms.Post, int64, error) {
	prefix, now := projectTablePrefix(), time.Now().Unix()
	db := panelVisible(s.db.Table(prefix+"post AS post").Joins("JOIN "+prefix+"post_panel AS panel ON panel.post_id = post.id"), viewer)
	if query.ProjectID > 0 {
		db = db.Where("panel.project_id = ? AND panel.kind = ?", query.ProjectID, ms.PanelUpdate)
	} else {
		db = db.Where("panel.kind = ?", query.Kind)
	}
	closed := "(panel.closed_on > 0 OR (panel.closes_on > 0 AND panel.closes_on <= ?))"
	args := []any{now}
	if query.Kind == ms.PanelQuestion {
		closed = "EXISTS (SELECT 1 FROM " + prefix + "comment c WHERE c.id = panel.answer_id AND c.is_del = 0 AND c.audit_status = ?)"
		args = []any{ms.PostAuditApproved}
	}
	switch query.State {
	case "open":
		db = db.Where("NOT "+closed, args...)
	case "closed":
		db = db.Where(closed, args...)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	posts := []*ms.Post{}
	err := db.Select("post.*").Order("post.id DESC").Offset(query.Offset).Limit(query.Limit).Find(&posts).Error
	return posts, total, err
}

// linkTeamProject hands a finished team over to the project it starts: the
// accepted people become members.
func linkTeamProject(tx *gorm.DB, actorID, postID, projectID int64) error {
	var post ms.Post
	if err := tx.Where("id = ? AND is_del = 0", postID).First(&post).Error; err != nil {
		return err
	}
	var panel dbr.PostPanel
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("post_id = ? AND kind = ?", postID, ms.PanelTeam).First(&panel).Error; err != nil {
		return err
	}
	if post.UserID != actorID {
		return authz.ErrDenied
	}
	if panel.ProjectID > 0 {
		return core.ErrPanelAnswered
	}
	var people []int64
	if err := tx.Model(&dbr.TeamApplication{}).Where("post_id = ? AND status = ? AND user_id <> ?", postID, ms.TeamAccepted, actorID).Order("id").Pluck("user_id", &people).Error; err != nil {
		return err
	}
	for _, id := range people {
		if err := tx.Create(&dbr.ProjectMember{ProjectID: projectID, UserID: id, Role: "member"}).Error; err != nil {
			return err
		}
	}
	closed := panel.ClosedOn
	if closed == 0 {
		closed = time.Now().Unix()
	}
	return tx.Model(&panel).Updates(map[string]any{"project_id": projectID, "closed_on": closed}).Error
}

func (s *postPanelSrv) AnnounceProjectUpdates() error {
	prefix, now := projectTablePrefix(), time.Now().Unix()
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		var due []struct {
			PostID, ProjectID, UserID int64
			Title                     string
		}
		if err := tx.Table(prefix+"post_panel AS panel").
			Select("panel.post_id, panel.project_id, post.user_id, project.title").
			Joins("JOIN "+prefix+"post AS post ON post.id = panel.post_id AND post.is_del = 0").
			Joins("JOIN "+prefix+"project AS project ON project.id = panel.project_id AND project.is_del = 0").
			Joins("JOIN "+prefix+"post AS home ON home.id = project.post_id AND home.is_del = 0").
			// News that waited longer than this for approval is no longer news.
			Where("panel.kind = ? AND panel.notified_on = 0 AND panel.created_on > ?", ms.PanelUpdate, now-14*86400).
			Where("post.audit_status = ? AND post.visibility = ? AND home.audit_status = ? AND home.visibility = ?",
				ms.PostAuditApproved, ms.PostVisitPublic, ms.PostAuditApproved, ms.PostVisitPublic).
			Order("panel.post_id").Limit(20).Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "panel"}, Options: "SKIP LOCKED"}).
			Scan(&due).Error; err != nil {
			return err
		}
		for _, item := range due {
			if err := tx.Model(&dbr.PostPanel{}).Where("post_id = ?", item.PostID).Update("notified_on", now).Error; err != nil {
				return err
			}
			var followers []int64
			if err := tx.Model(&dbr.ProjectFollow{}).Where("project_id = ? AND user_id <> ?", item.ProjectID, item.UserID).Pluck("user_id", &followers).Error; err != nil {
				return err
			}
			messages := make([]*ms.Message, 0, len(followers))
			for _, id := range followers {
				messages = append(messages, &ms.Message{ReceiverUserID: id, Type: ms.MsgTypeSystem, PostID: item.PostID,
					Brief: "你关注的项目「" + item.Title + "」有新进展", Link: fmt.Sprintf("/project?id=%d", item.ProjectID)})
			}
			if err := notify(tx, messages...); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *postPanelSrv) ListProjectReleases(projectID int64) ([]*ms.ProjectRelease, error) {
	releases := []*ms.ProjectRelease{}
	err := s.db.Where("project_id = ?", projectID).Order("published_on DESC").Limit(20).Find(&releases).Error
	return releases, err
}

func (s *postPanelSrv) NextProjectsToSync(olderThan int64, limit int) ([]*ms.Project, error) {
	prefix := projectTablePrefix()
	var projects []*ms.Project
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := projectVisibleScope(tx, nil).Select("project.*").
			Joins("LEFT JOIN "+prefix+"project_sync AS sync ON sync.project_id = project.id").
			Where("COALESCE(sync.checked_on, 0) < ?", olderThan).
			Order("COALESCE(sync.checked_on, 0), project.id").Limit(limit).Find(&projects).Error; err != nil {
			return err
		}
		for _, project := range projects {
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "project_id"}}, UpdateAll: true}).
				Create(&dbr.ProjectSync{ProjectID: project.ID, CheckedOn: time.Now().Unix()}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return projects, err
}

// SaveProjectReleases mirrors the repository: a release withdrawn there goes here too.
func (s *postPanelSrv) SaveProjectReleases(projectID int64, releases []*ms.ProjectRelease) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ?", projectID).Delete(&dbr.ProjectRelease{}).Error; err != nil {
			return err
		}
		if len(releases) == 0 {
			return nil
		}
		for _, release := range releases {
			release.ProjectID = projectID
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&releases).Error
	})
}

// notify stores notices with the change they report. Wrap the transaction in
// columnTransaction so that unread counters are refreshed after the commit.
func notify(tx *gorm.DB, messages ...*ms.Message) error {
	for _, message := range messages {
		if message.Model == nil {
			message.Model = &ms.Model{}
		}
		if err := storeColumnMessage(tx, message); err != nil {
			return err
		}
	}
	return nil
}
