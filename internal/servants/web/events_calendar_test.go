package web

import (
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
)

func TestEventCalendarFile(t *testing.T) {
	title := "星屿黑客松; 第一届, 48 小时" + strings.Repeat("长", 40)
	file := eventCalendar(&ms.Event{ID: 7, Title: title, Summary: "一行\n两行\\", Location: "线上", URL: "https://example.com/a",
		StartsOn: 1796083200, EndsOn: 1796090400, CreatedOn: 10, ModifiedOn: 15})
	for _, text := range strings.Split(strings.TrimSuffix(file, "\r\n"), "\r\n") {
		if len(text) > 75 || strings.Contains(text, "\n") {
			t.Errorf("line of %d octets: %q", len(text), text)
		}
	}
	whole := strings.ReplaceAll(file, "\r\n ", "")
	for _, want := range []string{"UID:event-7@starisle", "SEQUENCE:5", "DTSTART:20261201T000000Z", "DTEND:20261201T020000Z",
		`SUMMARY:星屿黑客松\; 第一届\, 48 小时` + strings.Repeat("长", 40), `DESCRIPTION:一行\n两行\\`, "STATUS:CONFIRMED"} {
		if !strings.Contains(whole, want+"\r\n") {
			t.Errorf("missing %s in\n%s", want, whole)
		}
	}
	if cancelled := eventCalendar(&ms.Event{ID: 7, Title: "x", Cancelled: true}); !strings.Contains(cancelled, "STATUS:CANCELLED") {
		t.Error("a cancelled event looks confirmed")
	}
}

func TestCheckedEvent(t *testing.T) {
	valid := web.SaveEventReq{Kind: ms.EventTalk, Title: " Talk ", StartsOn: 1796083200, EndsOn: 1796090400, URL: "https://example.com"}
	if event, err := checkedEvent(&valid); err != nil || event.Title != "Talk" {
		t.Fatalf("valid event: %+v %v", event, err)
	}
	for name, change := range map[string]func(*web.SaveEventReq){
		"blank title":       func(r *web.SaveEventReq) { r.Title = "\u200b" },
		"long title":        func(r *web.SaveEventReq) { r.Title = strings.Repeat("长", 81) },
		"ends first":        func(r *web.SaveEventReq) { r.EndsOn = r.StartsOn - 1 },
		"milliseconds":      func(r *web.SaveEventReq) { r.StartsOn *= 1000; r.EndsOn *= 1000 },
		"script link":       func(r *web.SaveEventReq) { r.URL = "javascript:alert(1)" },
		"link with secrets": func(r *web.SaveEventReq) { r.URL = "https://a:b@example.com" },
		"signup afterwards": func(r *web.SaveEventReq) { r.SignupUntil = r.EndsOn + 1 },
	} {
		broken := valid
		change(&broken)
		if _, err := checkedEvent(&broken); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestLastWeek(t *testing.T) {
	zone := time.FixedZone("CST", 8*3600)
	for _, day := range []int{14, 16, 20} { // Monday, Wednesday, Sunday
		if got := time.Unix(lastWeek(time.Date(2026, 12, day, 0, 30, 0, 0, zone)), 0).In(zone); got != time.Date(2026, 12, 7, 0, 0, 0, 0, zone) {
			t.Errorf("December %d: last week began %s", day, got)
		}
	}
}
