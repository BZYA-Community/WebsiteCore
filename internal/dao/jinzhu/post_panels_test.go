package jinzhu

import (
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// communityFixture is a migrated schema reached the way the application does:
// plain p_ table names, here resolved through search_path.
type communityFixture struct {
	*testing.T
	db     *gorm.DB
	panels *postPanelSrv
}

func newCommunityFixture(t *testing.T) *communityFixture {
	runner, _, migrated := newPostgresMigrationTest(t)
	if err := runner.Up(); err != nil {
		t.Fatal(err)
	}
	name, _, _ := strings.Cut(migrated.NamingStrategy.TableName("user"), ".")
	db, err := gorm.Open(postgres.Open(os.Getenv("TEST_POSTGRES_DSN")+" search_path="+name), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "p_", SingularTable: true}, Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	return &communityFixture{T: t, db: db, panels: &postPanelSrv{db: db}}
}

func (f *communityFixture) must(err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}

func (f *communityFixture) want(target, err error) {
	f.Helper()
	if !errors.Is(err, target) {
		f.Fatalf("got %v, want %v", err, target)
	}
}

// user has a verified address and so belongs to the members.
func (f *communityFixture) user(name string, groups ...string) *ms.User {
	f.Helper()
	user := &ms.User{Model: &ms.Model{}, Username: name, Nickname: name, Email: name + "@fixture.invalid", Status: ms.UserStatusNormal}
	f.must(f.db.Create(user).Error)
	for _, key := range groups {
		var group dbr.IdentityGroup
		f.must(f.db.Where("key = ?", key).First(&group).Error)
		f.must(f.db.Create(&dbr.UserIdentityGroup{UserID: user.ID, GroupID: group.ID}).Error)
	}
	f.must(dbr.LoadUserIdentities(f.db, user))
	return user
}

func (f *communityFixture) post(author *ms.User, spec *ms.PanelSpec, visibility ms.PostVisibleT) *ms.Post {
	f.Helper()
	contents := []*ms.PostContent{{Content: "text", Type: ms.ContentTypeText, Sort: 1}}
	if spec != nil {
		f.must(spec.Normalize(time.Now().Unix()))
		contents = append(contents, &ms.PostContent{Content: spec.String(), Type: ms.ContentTypePanel, Sort: 1000})
	}
	post, err := (&reviewSrv{db: f.db}).CreatePostWithContents(&ms.Post{UserID: author.ID, Visibility: visibility}, contents)
	f.must(err)
	return post
}

func (f *communityFixture) state(viewer *ms.User, post *ms.Post) *core.PanelState {
	f.Helper()
	states, err := f.panels.PanelStates(viewer, []int64{post.ID})
	f.must(err)
	if len(states) == 0 {
		return nil
	}
	return states[0]
}

func (f *communityFixture) notices(user *ms.User) []string {
	f.Helper()
	var briefs []string
	f.must(f.db.Model(&dbr.Message{}).Where("receiver_user_id = ?", user.ID).Order("id").Pluck("brief", &briefs).Error)
	return briefs
}

func TestPanelSpec(t *testing.T) {
	now := time.Now().Unix()
	for _, test := range []struct {
		name, raw string
		valid     bool
	}{
		{"poll", `{"kind":"poll","options":["a"," b "],"closes_on":0}`, true},
		{"one option", `{"kind":"poll","options":["a"]}`, false},
		{"same option twice", `{"kind":"poll","options":["a","a "]}`, false},
		{"blank option", `{"kind":"poll","options":["a","​"]}`, false},
		{"direction override", `{"kind":"poll","options":["a","b‮"]}`, false},
		{"long option", `{"kind":"poll","options":["a","` + strings.Repeat("中", 41) + `"]}`, false},
		{"already over", `{"kind":"poll","options":["a","b"],"closes_on":10}`, false},
		{"team", `{"kind":"team","roles":[{"name":"前端","seats":2}]}`, true},
		{"team without seats", `{"kind":"team","roles":[{"name":"前端","seats":0}]}`, false},
		{"question", `{"kind":"question"}`, true},
		{"update", `{"kind":"update","project_id":3,"version":"v1.2.0"}`, true},
		{"update without project", `{"kind":"update"}`, false},
		{"markup in version", `{"kind":"update","project_id":3,"version":"<b>"}`, false},
		{"unknown kind", `{"kind":"quiz"}`, false},
		{"unknown field", `{"kind":"question","html":"<b>"}`, false},
		{"two documents", `{"kind":"question"}{}`, false},
	} {
		spec, err := ms.ParsePanel(test.raw)
		if err == nil {
			err = spec.Normalize(now)
		}
		if (err == nil) != test.valid {
			t.Errorf("%s: %v", test.name, err)
		}
	}
	spec := &ms.PanelSpec{Kind: ms.PanelQuestion, Options: []string{"kept out"}, ProjectID: 4}
	if err := spec.Normalize(now); err != nil || spec.String() != `{"kind":"question"}` {
		t.Errorf("fields of another kind were stored: %s", spec)
	}
}

func TestPolls(t *testing.T) {
	f := newCommunityFixture(t)
	owner, ann, bob := f.user("owner"), f.user("ann"), f.user("bob")
	post := f.post(owner, &ms.PanelSpec{Kind: ms.PanelPoll, Options: []string{"a", "b", "c"}}, ms.PostVisitPublic)
	for _, bad := range [][]int{{}, {3}, {-1}, {0, 1}, {0, 0}} {
		f.want(authz.ErrInvalid, f.panels.VotePanel(ann, post.ID, bad))
	}
	f.must(f.panels.VotePanel(ann, post.ID, []int{1}))
	f.want(core.ErrPanelAnswered, f.panels.VotePanel(ann, post.ID, []int{2}))
	if state := f.state(ann, post); state.Voters != 1 || !slices.Equal(state.Counts, []int64{0, 1, 0}) || !slices.Equal(state.Voted, []int{1}) {
		t.Fatalf("voter sees %+v", state)
	}
	if state := f.state(bob, post); state.Voters != 1 || state.Counts != nil || state.Voted != nil {
		t.Fatalf("the result is out before voting: %+v", state)
	}
	if state := f.state(nil, post); state == nil || state.Counts != nil {
		t.Fatalf("guest sees %+v", state)
	}
	f.want(authz.ErrDenied, f.panels.ClosePanel(ann, post.ID, true))
	f.must(f.panels.ClosePanel(owner, post.ID, true))
	f.want(core.ErrPanelClosed, f.panels.VotePanel(bob, post.ID, []int{0}))
	f.want(core.ErrPanelClosed, f.panels.ClosePanel(owner, post.ID, false))
	if state := f.state(bob, post); !state.Closed || len(state.Counts) != 3 {
		t.Fatalf("a closed poll keeps its result back: %+v", state)
	}

	several := f.post(owner, &ms.PanelSpec{Kind: ms.PanelPoll, Options: []string{"a", "b", "c"}, Multiple: true}, ms.PostVisitPublic)
	f.must(f.panels.VotePanel(ann, several.ID, []int{2, 0}))
	if state := f.state(ann, several); state.Voters != 1 || !slices.Equal(state.Counts, []int64{1, 0, 1}) {
		t.Fatalf("several choices count as %+v", state)
	}

	private := f.post(owner, &ms.PanelSpec{Kind: ms.PanelPoll, Options: []string{"a", "b"}}, ms.PostVisitPrivate)
	f.want(authz.ErrDenied, f.panels.VotePanel(ann, private.ID, []int{0}))
	if f.state(ann, private) != nil || f.state(nil, private) != nil {
		t.Fatal("a private poll is visible to others")
	}
	waiting := f.post(owner, &ms.PanelSpec{Kind: ms.PanelPoll, Options: []string{"a", "b"}}, ms.PostVisitPublic)
	f.must(f.db.Model(&ms.Post{}).Where("id = ?", waiting.ID).Update("audit_status", ms.PostAuditPending).Error)
	f.want(authz.ErrDenied, f.panels.VotePanel(owner, waiting.ID, []int{0}))

	same := f.post(owner, &ms.PanelSpec{Kind: ms.PanelPoll, Options: []string{"a", "b"}}, ms.PostVisitPublic)
	var accepted int
	var lock sync.Mutex
	var group sync.WaitGroup
	for range 6 {
		group.Go(func() {
			if f.panels.VotePanel(ann, same.ID, []int{0}) == nil {
				lock.Lock()
				accepted++
				lock.Unlock()
			}
		})
	}
	group.Wait()
	if accepted != 1 {
		t.Fatalf("%d simultaneous votes were accepted", accepted)
	}
}

func TestQuestions(t *testing.T) {
	f := newCommunityFixture(t)
	asker, helper, other := f.user("asker"), f.user("helper"), f.user("other")
	post := f.post(asker, &ms.PanelSpec{Kind: ms.PanelQuestion}, ms.PostVisitPublic)
	elsewhere := f.post(asker, nil, ms.PostVisitPublic)
	reply := func(on *ms.Post) *ms.Comment {
		comment, err := (&reviewSrv{db: f.db}).CreateCommentWithContents(&ms.Comment{PostID: on.ID, UserID: helper.ID}, nil)
		f.must(err)
		return comment
	}
	answer, stray := reply(post), reply(elsewhere)
	f.want(authz.ErrDenied, f.panels.AcceptAnswer(other, post.ID, answer.ID))
	f.want(gorm.ErrRecordNotFound, f.panels.AcceptAnswer(asker, post.ID, stray.ID))
	f.must(f.panels.AcceptAnswer(asker, post.ID, answer.ID))
	f.must(f.panels.AcceptAnswer(asker, post.ID, answer.ID))
	if state := f.state(nil, post); !state.Closed || state.AnswerID != answer.ID {
		t.Fatalf("solved question reads %+v", state)
	}
	if got := f.notices(helper); !slices.Equal(got, []string{"采纳了你的回答"}) {
		t.Fatalf("helper was told %q", got)
	}
	count := func(state string) int64 {
		_, total, err := f.panels.ListPanelPosts(other, core.PanelQuery{Kind: ms.PanelQuestion, State: state, Limit: 10})
		f.must(err)
		return total
	}
	if count("closed") != 1 || count("open") != 0 || count("") != 1 {
		t.Fatal("solved question is listed wrongly")
	}
	// Removing the accepted comment reopens the question.
	f.must(f.db.Delete(&dbr.Comment{}, answer.ID).Error)
	if state := f.state(nil, post); state.Closed || state.AnswerID != 0 || count("open") != 1 {
		t.Fatalf("question without its answer reads %+v", state)
	}
}

func TestTeams(t *testing.T) {
	f := newCommunityFixture(t)
	owner, ann, bob, eve := f.user("owner"), f.user("ann"), f.user("bob"), f.user("eve")
	post := f.post(owner, &ms.PanelSpec{Kind: ms.PanelTeam, Roles: []ms.TeamRole{{Name: "前端", Seats: 1}, {Name: "设计", Seats: 1}}}, ms.PostVisitPublic)
	f.want(authz.ErrInvalid, f.panels.ApplyTeam(owner, post.ID, 0, ""))
	f.want(authz.ErrInvalid, f.panels.ApplyTeam(ann, post.ID, 2, ""))
	f.want(authz.ErrInvalid, f.panels.ApplyTeam(ann, post.ID, 0, strings.Repeat("长", 301)))
	for _, person := range []*ms.User{ann, bob} {
		f.must(f.panels.ApplyTeam(person, post.ID, 0, "secret of "+person.Username))
	}
	f.must(f.panels.ApplyTeam(eve, post.ID, 1, ""))
	f.want(core.ErrPanelAnswered, f.panels.ApplyTeam(ann, post.ID, 1, ""))
	if got := f.notices(owner); len(got) != 3 || got[0] != "想加入你的队伍，担任「前端」" {
		t.Fatalf("owner was told %q", got)
	}
	_, err := f.panels.TeamApplications(ann, post.ID)
	f.want(authz.ErrDenied, err)
	rows, err := f.panels.TeamApplications(owner, post.ID)
	f.must(err)
	if len(rows) != 3 || rows[0].User.Username != "ann" || f.state(owner, post).Waiting != 3 || f.state(ann, post).Waiting != 0 {
		t.Fatalf("applications: %+v", rows)
	}
	f.want(authz.ErrDenied, f.panels.DecideTeam(ann, rows[0].ID, true))

	// Two decisions race for the one seat.
	var group sync.WaitGroup
	results := make([]error, 2)
	for i := range results {
		group.Go(func() { results[i] = f.panels.DecideTeam(owner, rows[i].ID, true) })
	}
	group.Wait()
	if (results[0] == nil) == (results[1] == nil) || !errors.Is(errors.Join(results...), core.ErrTeamRoleFull) {
		t.Fatalf("one seat, two decisions: %v", results)
	}
	state := f.state(eve, post)
	if len(state.Members) != 1 || state.Members[0].Note != "" || state.Mine == nil || state.Closed {
		t.Fatalf("an applicant sees %+v", state)
	}
	f.must(f.panels.DecideTeam(owner, rows[2].ID, true))
	if state := f.state(nil, post); !state.Closed || len(state.Members) != 2 || state.Mine != nil {
		t.Fatalf("a full team reads %+v", state)
	}
	f.want(core.ErrPanelClosed, f.panels.ApplyTeam(f.user("late"), post.ID, 1, ""))

	// The finished team starts a project together.
	project, _, err := (&projectSrv{db: f.db}).CreateProject(owner, &core.ProjectCreateInput{
		Project: &ms.Project{CreatorID: owner.ID, Title: "Together", URL: "https://github.com/o/r"},
		Post:    &ms.Post{UserID: owner.ID, Visibility: ms.PostVisitPublic}, TeamPostID: post.ID,
	})
	f.must(err)
	var members int64
	f.must(f.db.Model(&dbr.ProjectMember{}).Where("project_id = ?", project.ID).Count(&members).Error)
	if state := f.state(nil, post); members != 3 || state.ProjectID != project.ID || state.ProjectTitle != "Together" {
		t.Fatalf("%d members, %+v", members, state)
	}
	_, _, err = (&projectSrv{db: f.db}).CreateProject(owner, &core.ProjectCreateInput{
		Project: &ms.Project{CreatorID: owner.ID, Title: "Twice", URL: "https://github.com/o/r"},
		Post:    &ms.Post{UserID: owner.ID, Visibility: ms.PostVisitPublic}, TeamPostID: post.ID,
	})
	f.want(core.ErrPanelAnswered, err)

	turned := f.post(owner, &ms.PanelSpec{Kind: ms.PanelTeam, Roles: []ms.TeamRole{{Name: "后端", Seats: 1}}}, ms.PostVisitPublic)
	f.must(f.panels.ApplyTeam(ann, turned.ID, 0, ""))
	f.must(f.panels.WithdrawTeam(ann, turned.ID))
	f.must(f.panels.ApplyTeam(ann, turned.ID, 0, "again"))
	rows, err = f.panels.TeamApplications(owner, turned.ID)
	f.must(err)
	f.must(f.panels.DecideTeam(owner, rows[0].ID, false))
	f.want(authz.ErrInvalid, f.panels.WithdrawTeam(ann, turned.ID))
	f.want(core.ErrPanelAnswered, f.panels.ApplyTeam(ann, turned.ID, 0, "please"))
}

func TestProjectUpdates(t *testing.T) {
	f := newCommunityFixture(t)
	owner, fan, stranger := f.user("owner"), f.user("fan"), f.user("stranger")
	project, _, err := (&projectSrv{db: f.db}).CreateProject(owner, &core.ProjectCreateInput{
		Project: &ms.Project{CreatorID: owner.ID, Title: "Garden", URL: "https://github.com/o/r"},
		Post:    &ms.Post{UserID: owner.ID, Visibility: ms.PostVisitPublic},
	})
	f.must(err)
	for _, user := range []*ms.User{owner, fan} {
		_, _, err := (&projectSrv{db: f.db}).SetProjectFollow(project.ID, user.ID, true)
		f.must(err)
	}
	spec := func() *ms.PanelSpec {
		return &ms.PanelSpec{Kind: ms.PanelUpdate, ProjectID: project.ID, Version: "v1.0"}
	}
	_, err = (&reviewSrv{db: f.db}).CreatePostWithContents(&ms.Post{UserID: stranger.ID, Visibility: ms.PostVisitPublic},
		[]*ms.PostContent{{Content: spec().String(), Type: ms.ContentTypePanel}})
	f.want(authz.ErrDenied, err)

	update := f.post(owner, spec(), ms.PostVisitPublic)
	f.must(f.db.Model(&ms.Post{}).Where("id = ?", update.ID).Update("audit_status", ms.PostAuditPending).Error)
	f.must(f.panels.AnnounceProjectUpdates())
	if got := f.notices(fan); len(got) != 0 {
		t.Fatalf("followers heard of an update under review: %q", got)
	}
	f.must(f.db.Model(&ms.Post{}).Where("id = ?", update.ID).Update("audit_status", ms.PostAuditApproved).Error)
	f.must(f.panels.AnnounceProjectUpdates())
	f.must(f.panels.AnnounceProjectUpdates())
	if got := f.notices(fan); !slices.Equal(got, []string{"你关注的项目「Garden」有新进展"}) || len(f.notices(owner)) != 0 {
		t.Fatalf("follower was told %q", got)
	}
	posts, total, err := f.panels.ListPanelPosts(nil, core.PanelQuery{Kind: ms.PanelUpdate, ProjectID: project.ID, Limit: 10})
	f.must(err)
	if total != 1 || posts[0].ID != update.ID {
		t.Fatalf("timeline has %d entries", total)
	}

	due, err := f.panels.NextProjectsToSync(time.Now().Unix()-3600, 5)
	f.must(err)
	again, err := f.panels.NextProjectsToSync(time.Now().Unix()-3600, 5)
	f.must(err)
	if len(due) != 1 || len(again) != 0 {
		t.Fatalf("claimed %d, then %d", len(due), len(again))
	}
	f.must(f.panels.SaveProjectReleases(project.ID, []*ms.ProjectRelease{{Tag: "v1", URL: "u", PublishedOn: 1}, {Tag: "v2", URL: "u", PublishedOn: 2}}))
	f.must(f.panels.SaveProjectReleases(project.ID, []*ms.ProjectRelease{{Tag: "v2", URL: "u", PublishedOn: 2}}))
	if releases, err := f.panels.ListProjectReleases(project.ID); err != nil || len(releases) != 1 || releases[0].Tag != "v2" {
		t.Fatalf("releases %+v %v", releases, err)
	}
}
