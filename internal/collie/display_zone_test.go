package collie

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Seed only disposable state. Never run the supervisor, timer loop, or any commands.
func seedDisplayZone(t *testing.T, h *testPeerHub) {
	t.Helper()
	sp := h.sup
	now := time.Date(2026, 1, 1, 1, 30, 0, 0, time.UTC)
	sp.nowFn = func() time.Time { return now }
	sp.peers.nowFn = sp.nowFn
	for i, dt := range []time.Duration{-26 * time.Hour, -3 * time.Hour, -time.Minute} {
		id := []string{"e1", "e2", "e3"}[i]
		at := now.Add(dt)
		sp.st.Entries = append(sp.st.Entries, &Entry{ID: id, Thread: mainThread, Role: "user", Topic: "Zone-" + id, Text: "Example " + id, At: at})
		_, err := sp.db.Exec(`INSERT INTO peer_messages(msg_id,peer_id,topic_id,thread,direction,kind,status,created_at) VALUES(?,'p','a','a','in','message','done',?)`, id, at.Unix())
		if err != nil {
			t.Fatal(err)
		}
	}
	sp.st.Seq = 3
	sp.st.Timers = []*Timer{{ID: "tm10", Spec: "daily 03:00", Text: "test only", NextRun: now.Add(90 * time.Minute), Enabled: true}}
	sp.flush()
}
func TestDisplayZoneReadModels(t *testing.T) {
	h := newTestPeerHub(t, "test-zone")
	seedDisplayZone(t, h)
	s := h.srv
	read := func(f http.HandlerFunc, path, zone string, out any, want int) {
		r := httptest.NewRequest("GET", path, nil)
		if zone != "" {
			r.Header.Set("X-Collie-Display-Zone", zone)
		}
		w := httptest.NewRecorder()
		f(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", path, zone, w.Code, w.Body.String())
		}
		if out != nil {
			if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, c := range []struct {
		zone, date, clock, first string
		n                        int
	}{{"America/Los_Angeles", "2025-12-31", "19:00", "e2", 2}, {"UTC", "2026-01-01", "03:00", "e3", 1}, {"", "2026-01-01", "03:00", "e3", 1}} {
		var v todayView
		read(s.superToday, "/api/super/today", c.zone, &v, 200)
		seen := false
		for _, it := range v.Recent {
			if it.LatestID == c.first {
				seen = true
			}
		}
		if !seen || v.Date != c.date || !v.IsToday || len(v.Recent) != c.n || v.Stats.RecentCount != c.n || len(v.RemainingTimers) != 1 || v.RemainingTimers[0].Time != c.clock {
			t.Fatalf("%s: %+v", c.zone, v)
		}
		var n struct{ Date string }
		read(s.superNotebook, "/api/super/notebook", c.zone, &n, 200)
		if n.Date != c.date {
			t.Fatal(c.zone, n.Date)
		}
		loc := time.UTC
		if c.zone != "" {
			loc, _ = time.LoadLocation(c.zone)
		}
		if n := h.sup.peers.dayCountsByPeer(loc)["p"]; n != c.n {
			t.Fatal("peer count", n, c)
		}
		var suggestion map[string]string
		read(s.superTimers, "/api/super/timers?clock=am", c.zone, &suggestion, 200)
		if suggestion["at"] != "2026-01-02T09:00" || suggestion["zone"] != "UTC +00:00" {
			t.Fatal(suggestion)
		}
	}
	var prev todayView
	read(s.superToday, "/api/super/today?date=2025-12-31", "UTC", &prev, 200)
	if prev.IsToday || prev.NextDate != "2026-01-01" || prev.PrevDate != "2025-12-30" || prev.Stats.RecentCount != 1 || prev.Recent[0].Time != "22:30" {
		t.Fatalf("prev: %+v", prev)
	}
	read(s.superToday, "/api/super/today", "Not/AZone", nil, 400)
	read(s.superToday, "/api/super/today?date=2011-12-30", "Pacific/Apia", nil, 400)
	w := httptest.NewRecorder()
	s.superAddTimer(w, httptest.NewRequest("POST", "/api/super/timers", strings.NewReader(`{"spec":"at 2025-12-31 09:00","require_future":true,"text":"test only"}`)))
	if w.Code != 400 || len(h.sup.st.Timers) != 1 || h.sup.st.Timers[0].Spec != "daily 03:00" || h.sup.st.Timers[0].NextRun.Format(time.RFC3339) != "2026-01-01T03:00:00Z" {
		t.Fatal("scheduler changed", w.Code)
	}
}
func TestDisplayZoneBoundaries(t *testing.T) {
	for _, c := range []struct {
		zone, date string
		hours      int
	}{{"America/New_York", "2025-03-09", 23}, {"America/New_York", "2025-11-02", 25}, {"America/Sao_Paulo", "2018-11-04", 23}, {"Asia/Kathmandu", "2026-01-01", 24}} {
		loc, err := time.LoadLocation(c.zone)
		if err != nil {
			t.Fatal(err)
		}
		d, _ := time.Parse("2006-01-02", c.date)
		start := localDayStart(d.Year(), d.Month(), d.Day(), loc)
		end := nextDisplayDay(start)
		if start.Format("2006-01-02") != c.date || end.Sub(start) != time.Duration(c.hours)*time.Hour || end.Add(-time.Nanosecond).Format("2006-01-02") != c.date {
			t.Fatal(c, start, end)
		}
	}
}
