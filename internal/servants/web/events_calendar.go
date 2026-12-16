package web

import (
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type eventsSrv struct {
	api.UnimplementedEventsServant
	*base.DaoServant
	oss core.ObjectStorageService
}

func (s *eventsSrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{chain.JwtLoose(), chain.Authorize()}
}

func eventError(err error) error {
	switch {
	case errors.Is(err, core.ErrEventClosed):
		return web.ErrEventClosed
	case errors.Is(err, core.ErrEventFull):
		return web.ErrEventFull
	}
	return communityError(err)
}

func (s *eventsSrv) Events(r *web.EventsReq) (*web.EventsResp, error) {
	items, total, err := s.Ds.ListEvents(r.User, r.Past, (r.Page-1)*r.PageSize, r.PageSize)
	return &web.EventsResp{Items: items, Total: total}, eventError(err)
}

func (s *eventsSrv) Event(r *web.EventReq) (*web.EventResp, error) {
	item, err := s.Ds.GetEvent(r.User, r.ID)
	return &web.EventResp{Item: item}, eventError(err)
}

func (s *eventsSrv) SignUpEvent(r *web.SignUpEventReq) (*web.EventResp, error) {
	if err := s.Ds.SignUpEvent(r.User, r.ID, r.Join); err != nil {
		return nil, eventError(err)
	}
	return s.Event(&web.EventReq{BaseInfo: r.BaseInfo, ID: r.ID})
}

// checkedEvent validates what was submitted; storage is touched only afterwards.
func checkedEvent(r *web.SaveEventReq) (*ms.Event, error) {
	event := &ms.Event{
		ID: r.ID, Kind: r.Kind, Title: strings.TrimSpace(r.Title), Summary: strings.TrimSpace(r.Summary), Body: strings.TrimSpace(r.Body), Cover: r.Cover,
		Location: strings.TrimSpace(r.Location), URL: strings.TrimSpace(r.URL), StartsOn: r.StartsOn, EndsOn: r.EndsOn, SignupUntil: r.SignupUntil, Capacity: r.Capacity,
	}
	if err := requireVisibleName(event.Title); err != nil {
		return nil, err
	}
	if err := validateTextFormatting(event.Summary, event.Body, event.Location); err != nil {
		return nil, err
	}
	for _, limit := range []struct {
		text string
		most int
	}{{event.Title, 80}, {event.Summary, 200}, {event.Location, 120}, {event.Body, 20000}, {event.URL, 500}} {
		if utf8.RuneCountInString(limit.text) > limit.most {
			return nil, web.ErrEventInvalid
		}
	}
	// Nothing lasts longer than a year, and dates in milliseconds are a mistake.
	if event.EndsOn < event.StartsOn || event.EndsOn-event.StartsOn > 366*86400 || event.StartsOn > 1<<33 || (event.SignupUntil > 0 && event.SignupUntil > event.EndsOn) {
		return nil, web.ErrEventInvalid
	}
	if event.URL != "" {
		link, err := url.Parse(event.URL)
		if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Hostname() == "" || link.User != nil {
			return nil, web.ErrEventInvalid
		}
	}
	return event, nil
}

func (s *eventsSrv) SaveEvent(r *web.SaveEventReq) (*web.EventResp, error) {
	event, err := checkedEvent(r)
	if err != nil {
		return nil, err
	}
	if event.Cover != "" {
		cover := &web.PostContentItem{Content: event.Cover, Type: ms.ContentTypeImage}
		if err := cover.Check(s.Ds); err != nil {
			return nil, web.ErrEventInvalid
		}
		if err := persistMediaContents(s.oss, []*web.PostContentItem{cover}); err != nil {
			return nil, xerror.ServerError
		}
		event.Cover = cover.Content
	}
	if _, err := s.Ds.SaveEvent(r.User, event); err != nil {
		return nil, eventError(err)
	}
	return s.Event(&web.EventReq{BaseInfo: r.BaseInfo, ID: event.ID})
}

func (s *eventsSrv) EventAction(r *web.EventActionReq) error {
	return eventError(s.Ds.EventAction(r.User, r.ID, r.Action))
}

// registerEventCalendar answers with a file rather than JSON, so that phones
// offer to add the event to their calendar.
func registerEventCalendar(e *gin.Engine, ds core.EventService) {
	e.GET("/v1/event/calendar", chain.JwtLoose(), chain.Authorize(), func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil || id <= 0 {
			c.Status(400)
			return
		}
		event, err := ds.GetEvent(nil, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.Status(404)
			} else {
				c.Status(500)
			}
			return
		}
		c.Header("Content-Disposition", `attachment; filename="event-`+strconv.FormatInt(id, 10)+`.ics"`)
		c.Header("Cache-Control", "no-cache")
		c.Data(200, "text/calendar; charset=utf-8", []byte(eventCalendar(event)))
	})
}

func eventCalendar(event *ms.Event) string {
	var out strings.Builder
	line := func(name, value string) {
		// Lines are folded at 75 octets without splitting a character.
		text := name + ":" + value
		for limit := 75; len(text) > limit; limit = 74 {
			cut := limit
			for !utf8.RuneStart(text[cut]) {
				cut--
			}
			out.WriteString(text[:cut] + "\r\n ")
			text = text[cut:]
		}
		out.WriteString(text + "\r\n")
	}
	escape := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\r\n", `\n`, "\n", `\n`, "\r", "").Replace
	stamp := func(on int64) string { return time.Unix(on, 0).UTC().Format("20060102T150405Z") }
	status := "CONFIRMED"
	if event.Cancelled {
		status = "CANCELLED"
	}
	line("BEGIN", "VCALENDAR")
	line("VERSION", "2.0")
	line("PRODID", "-//Starisle//Events//ZH")
	line("BEGIN", "VEVENT")
	line("UID", "event-"+strconv.FormatInt(event.ID, 10)+"@starisle")
	line("SEQUENCE", strconv.FormatInt(event.ModifiedOn-event.CreatedOn, 10))
	line("DTSTAMP", stamp(event.ModifiedOn))
	line("DTSTART", stamp(event.StartsOn))
	line("DTEND", stamp(event.EndsOn))
	line("SUMMARY", escape(event.Title))
	if event.Summary != "" {
		line("DESCRIPTION", escape(event.Summary))
	}
	if event.Location != "" {
		line("LOCATION", escape(event.Location))
	}
	if event.URL != "" {
		line("URL", event.URL)
	}
	line("STATUS", status)
	line("BEGIN", "VALARM")
	line("ACTION", "DISPLAY")
	line("DESCRIPTION", escape(event.Title))
	line("TRIGGER", "-PT1H")
	line("END", "VALARM")
	line("END", "VEVENT")
	line("END", "VCALENDAR")
	return out.String()
}

/* ---------- 每周精选 ---------- */

func (s *eventsSrv) editor(user *ms.User) bool { return user.HasPermission(authz.ContentManage) }

func (s *eventsSrv) Digests(r *web.DigestsReq) (*web.DigestsResp, error) {
	items, total, err := s.Ds.ListDigests(s.editor(r.User), (r.Page-1)*r.PageSize, r.PageSize)
	return &web.DigestsResp{Items: items, Total: total}, eventError(err)
}

func (s *eventsSrv) Digest(r *web.DigestReq) (*web.DigestResp, error) {
	digest, items, err := s.Ds.GetDigest(r.ID, s.editor(r.User))
	if err != nil {
		return nil, eventError(err)
	}
	items, err = s.fillDigest(r.User, items)
	return &web.DigestResp{Digest: digest, Items: items}, eventError(err)
}

// fillDigest loads what the items point to under the reader's own rights: work
// that was hidden or deleted after publication disappears from old issues too.
func (s *eventsSrv) fillDigest(viewer *ms.User, items []*ms.DigestItem) ([]*ms.DigestItem, error) {
	var posts []int64
	for _, item := range items {
		if item.Kind == ms.DigestPost {
			posts = append(posts, item.TargetID)
		}
	}
	formatted := map[int64]*ms.PostFormated{}
	if len(posts) > 0 {
		rows, err := s.Ds.GetPosts(ms.ConditionsT{"id IN ?": posts}, 0, len(posts))
		if err != nil {
			return nil, err
		}
		merged, err := s.Ds.MergePosts(rows)
		if err != nil {
			return nil, err
		}
		for _, post := range merged {
			if s.CanViewTweet(viewer, post) {
				formatted[post.ID] = post
			}
		}
	}
	return slices.DeleteFunc(items, func(item *ms.DigestItem) bool {
		switch item.Kind {
		case ms.DigestPost:
			item.Post = formatted[item.TargetID]
			return item.Post == nil
		case ms.DigestProject:
			if !conf.ProjectsEnabled() {
				return true
			}
			project, err := s.Ds.GetProject(viewer, item.TargetID)
			item.Project = project
			return err != nil
		default:
			column, err := s.Ds.GetColumn(viewer, item.TargetID, false)
			if err != nil {
				return true
			}
			column.Body, column.Attachments = "", nil
			item.Column = column
			return false
		}
	}), nil
}

func (s *eventsSrv) SaveDigest(r *web.SaveDigestReq) (*web.DigestResp, error) {
	title, intro := strings.TrimSpace(r.Title), strings.TrimSpace(r.Intro)
	if title != "" {
		if err := requireVisibleName(title); err != nil {
			return nil, err
		}
	}
	if err := validateTextFormatting(intro); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(title) > 80 || utf8.RuneCountInString(intro) > 1000 || (r.Publish && len(r.Items) == 0) {
		return nil, web.ErrDigestInvalid
	}
	seen := map[web.DigestItemInput]bool{}
	items := make([]*ms.DigestItem, 0, len(r.Items))
	for _, input := range r.Items {
		note := strings.TrimSpace(input.Note)
		key := web.DigestItemInput{Kind: input.Kind, TargetID: input.TargetID}
		if seen[key] || utf8.RuneCountInString(note) > 200 {
			return nil, web.ErrDigestInvalid
		}
		if err := validateTextFormatting(note); err != nil {
			return nil, err
		}
		seen[key] = true
		items = append(items, &ms.DigestItem{Kind: input.Kind, TargetID: input.TargetID, Note: note})
	}
	if err := s.Ds.SaveDigest(r.User, &ms.Digest{ID: r.ID, Title: title, Intro: intro}, items, r.Publish); err != nil {
		return nil, eventError(err)
	}
	return s.Digest(&web.DigestReq{BaseInfo: r.BaseInfo, ID: r.ID})
}

func (s *eventsSrv) DraftDigest(r *web.DraftDigestReq) (*web.DigestResp, error) {
	id, err := s.Ds.DraftDigest(lastWeek(time.Now()))
	if err != nil {
		return nil, eventError(err)
	}
	if id == 0 {
		return nil, web.ErrDigestEmpty
	}
	return s.Digest(&web.DigestReq{BaseInfo: r.BaseInfo, ID: id})
}

// lastWeek is the Monday that started the last complete week, in server time.
func lastWeek(now time.Time) int64 {
	monday := (int(now.Weekday()) + 6) % 7
	return time.Date(now.Year(), now.Month(), now.Day()-monday-7, 0, 0, 0, 0, now.Location()).Unix()
}
