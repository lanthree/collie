package collie

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CLI quota screens print reset wall-clock times ("resets 7:23 AM") in the CLI
// process's own local zone with no zone label. The CLI runs on the Hub host and
// inherits its environment, so the Hub's local zone is the only correct way to
// interpret an unlabeled clock. The Hub resolves it to an absolute UTC instant
// at detection time; the browser then renders that instant in the user's
// display zone (see localizeResetInstants in web/js/00-core-api-pickers.js).
var (
	quotaResetNow      = time.Now
	quotaResetLocation = func() *time.Location { return time.Local }
)

// quotaResetClockGrace tolerates a screen that is read shortly after the
// printed reset minute without rolling the reset over to tomorrow.
const quotaResetClockGrace = 5 * time.Minute

var quotaResetClockRe = regexp.MustCompile(`(?i)^(\d{1,2})(?::(\d{2}))?\s*(am|pm)?(?:\s+([a-z]{2,5}))?$`)

// resolveQuotaResetClock converts a CLI wall-clock reset hint into the next
// matching absolute instant (UTC). Unlabeled clocks use the Hub's local zone;
// "UTC"/"GMT" labels use UTC; a label equal to the Hub zone's abbreviation is
// accepted. Anything else (unknown abbreviations, trailing words) is left
// unresolved rather than guessed.
func resolveQuotaResetClock(text string, now time.Time, local *time.Location) (time.Time, bool) {
	m := quotaResetClockRe.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return time.Time{}, false
	}
	if local == nil {
		local = time.UTC
	}
	h, err := strconv.Atoi(m[1])
	if err != nil {
		return time.Time{}, false
	}
	minute := 0
	if m[2] != "" {
		if minute, err = strconv.Atoi(m[2]); err != nil || minute > 59 {
			return time.Time{}, false
		}
	} else if m[3] == "" {
		// A bare number ("resets 5") is not a clock.
		return time.Time{}, false
	}
	switch strings.ToLower(m[3]) {
	case "am", "pm":
		if h < 1 || h > 12 {
			return time.Time{}, false
		}
		h %= 12
		if strings.EqualFold(m[3], "pm") {
			h += 12
		}
	default:
		if h > 23 {
			return time.Time{}, false
		}
	}
	loc := local
	if z := strings.ToUpper(m[4]); z != "" {
		switch z {
		case "UTC", "GMT":
			loc = time.UTC
		default:
			if abbr, _ := now.In(local).Zone(); abbr != z {
				return time.Time{}, false
			}
		}
	}
	n := now.In(loc)
	at := time.Date(n.Year(), n.Month(), n.Day(), h, minute, 0, 0, loc)
	if at.Before(n.Add(-quotaResetClockGrace)) {
		at = time.Date(n.Year(), n.Month(), n.Day()+1, h, minute, 0, 0, loc)
	}
	return at.UTC(), true
}

func newQuotaResetClockHint(text string) quotaResetHint {
	hint := quotaResetHint{Text: text, IsClock: true}
	if at, ok := resolveQuotaResetClock(text, quotaResetNow(), quotaResetLocation()); ok {
		hint.At = at
	}
	return hint
}

// Label is the reset text to embed in persisted errors/triggers: an RFC3339
// UTC instant when the clock was resolved (unambiguous for the Router and
// localized by the browser), otherwise the CLI's original text.
func (h quotaResetHint) Label() string {
	if !h.At.IsZero() {
		return h.At.UTC().Format(time.RFC3339)
	}
	return h.Text
}

// annotateQuotaResetText replaces the CLI's own unlabeled clock inside msg with
// the resolved instant so raw provider lines stored as last_error stop showing
// Hub-local wall-clock times to users in other zones.
func annotateQuotaResetText(msg string, h quotaResetHint) string {
	if h.At.IsZero() || h.Text == "" {
		return msg
	}
	i := strings.Index(strings.ToLower(msg), strings.ToLower(h.Text))
	if i < 0 {
		return msg
	}
	return msg[:i] + h.Label() + msg[i+len(h.Text):]
}
