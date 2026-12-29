package collie

import (
	"strings"
	"testing"
	"time"
)

func TestResolveQuotaResetClock(t *testing.T) {
	t.Parallel()
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	// Screenshot case: Hub host on UTC, 06:41Z, agy prints "resets 7:23 AM".
	now := time.Date(2026, 12, 29, 6, 41, 47, 0, time.UTC)
	for _, tc := range []struct {
		name, text string
		local      *time.Location
		now        time.Time
		want       string // RFC3339, "" = unresolved
	}{
		{"agy 12h clock on UTC host", "7:23 AM", time.UTC, now, "2026-12-29T07:23:00Z"},
		{"lowercase pm", "3pm", time.UTC, now, "2026-12-29T15:00:00Z"},
		{"12 am is midnight -> tomorrow", "12 AM", time.UTC, now, "2026-12-30T00:00:00Z"},
		{"12 pm is noon", "12:00 PM", time.UTC, now, "2026-12-29T12:00:00Z"},
		{"24h clock", "18:00", time.UTC, now, "2026-12-29T18:00:00Z"},
		{"past clock rolls to tomorrow", "5am", time.UTC, now, "2026-12-30T05:00:00Z"},
		{"within grace stays today", "6:40", time.UTC, now, "2026-12-29T06:40:00Z"},
		{"unlabeled clock uses Hub zone", "7:23 AM", shanghai, time.Date(2026, 12, 29, 6, 41, 0, 0, time.UTC), "2026-12-29T23:23:00Z"},
		{"explicit UTC label beats Hub zone", "14:00 UTC", shanghai, now, "2026-12-29T14:00:00Z"},
		{"explicit GMT label", "3pm GMT", shanghai, now, "2026-12-29T15:00:00Z"},
		{"Hub-zone abbreviation accepted", "9:00 CST", shanghai, now, "2026-12-30T01:00:00Z"},
		{"unknown abbreviation left alone", "9:00 PST", time.UTC, now, ""},
		{"trailing word not guessed", "14:00 today", time.UTC, now, ""},
		{"bare number is not a clock", "5", time.UTC, now, ""},
		{"invalid minute", "7:75 AM", time.UTC, now, ""},
		{"invalid 12h hour", "13 PM", time.UTC, now, ""},
		{"invalid 24h hour", "25:00", time.UTC, now, ""},
	} {
		at, ok := resolveQuotaResetClock(tc.text, tc.now, tc.local)
		got := ""
		if ok {
			got = at.Format(time.RFC3339)
		}
		if got != tc.want {
			t.Errorf("%s: resolveQuotaResetClock(%q) = %q, want %q", tc.name, tc.text, got, tc.want)
		}
	}
}

func TestQuotaResetHintLabelAndFormatting(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 29, 7, 23, 0, 0, time.UTC)
	clock := quotaResetHint{Text: "7:23 AM", IsClock: true, At: at}
	if got := clock.Label(); got != "2026-12-29T07:23:00Z" {
		t.Fatalf("Label() = %q", got)
	}
	if got := (quotaResetHint{Text: "7:23 PST", IsClock: true}).Label(); got != "7:23 PST" {
		t.Fatalf("unresolved Label() must keep CLI text, got %q", got)
	}

	// Screenshot regression: reason without the clock gets a UTC instant appended,
	// never the Hub-local "7:23 AM".
	got := formatQuotaDialogLastError(quotaExhaustedDialog{Reason: "Antigravity CLI  quota limit reached", ResetHint: clock})
	if got != "Antigravity CLI  quota limit reached (resets 2026-12-29T07:23:00Z)" {
		t.Fatalf("formatQuotaDialogLastError = %q", got)
	}
	// Reason already carrying the clock gets it replaced in place (no duplicate).
	got = formatQuotaDialogLastError(quotaExhaustedDialog{Reason: "You've hit your limit · resets 7:23 am", ResetHint: clock})
	if got != "You've hit your limit · resets 2026-12-29T07:23:00Z" {
		t.Fatalf("in-place annotate = %q", got)
	}
	// Relative durations are timezone-free and unchanged.
	rel := quotaResetHint{Text: "3h 42m"}
	if got := formatQuotaDialogLastError(quotaExhaustedDialog{Reason: "Quota limit reached", ResetHint: rel}); got != "Quota limit reached (resets in 3h 42m)" {
		t.Fatalf("relative = %q", got)
	}

	trig := formatWorkerQuotaDialogTrigger("w1", "antigravity", quotaExhaustedDialog{Reason: "Quota limit reached", ResetHint: clock})
	if !strings.Contains(trig, "(resets 2026-12-29T07:23:00Z)") || strings.Contains(trig, "7:23 AM") {
		t.Fatalf("trigger must carry UTC instant: %q", trig)
	}
	if got := formatResetPhraseZh(clock); got != "（预计 2026-12-29T07:23:00Z 重置）" {
		t.Fatalf("formatResetPhraseZh = %q", got)
	}
	meta := workerQuotaTriggerMeta(&Worker{Name: "w1"}, "antigravity", "x", clock, "turn")
	if meta["reset_hint"] != "7:23 AM" || meta["reset_at"] != "2026-12-29T07:23:00Z" {
		t.Fatalf("meta = %v", meta)
	}
	e := &WorkerQuotaExhaustedError{Kind: "claude", Reason: "You've hit your limit · resets 7:23 AM", ResetHint: clock, Phase: "init"}
	if s := e.Error(); strings.Contains(s, "7:23 AM") || !strings.Contains(s, "2026-12-29T07:23:00Z") {
		t.Fatalf("WorkerQuotaExhaustedError.Error() = %q", s)
	}
}

func TestExtractQuotaResetHintResolvesClockToInstant(t *testing.T) {
	t.Parallel()
	before := time.Now()
	for _, msg := range []string{
		"Antigravity CLI quota limit reached (resets 7:23 AM)",
		"You've hit your usage limit · resets 5am",
		"API Error: 429 You've hit your usage limit (resets 18:00 UTC)",
	} {
		h := extractQuotaResetHint(msg)
		if !h.IsClock || h.Text == "" {
			t.Fatalf("%q: expected clock hint, got %+v", msg, h)
		}
		if h.At.IsZero() {
			t.Fatalf("%q: clock hint must resolve to an instant, got %+v", msg, h)
		}
		if h.At.Before(before.Add(-quotaResetClockGrace-time.Minute)) || h.At.After(before.Add(25*time.Hour)) {
			t.Fatalf("%q: resolved instant %s outside next-occurrence window from %s", msg, h.At, before)
		}
	}
	if h := extractQuotaResetHint("Quota limit reached, resets in 4h 12m"); h.IsClock || !h.At.IsZero() || h.Text != "4h 12m" {
		t.Fatalf("relative hint must stay relative: %+v", h)
	}
}
