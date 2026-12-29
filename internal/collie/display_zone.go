package collie

import (
	"net/http"
	"time"
	_ "time/tzdata" // The same named zones are available on minimal Hub installations.
)

// Only read models opt in. Omitting the header retains the original Hub-local API contract.
func displayLocation(w http.ResponseWriter, r *http.Request, fallback *time.Location) (*time.Location, bool) {
	const header = "X-Collie-Display-Zone"
	w.Header().Add("Vary", header)
	loc, err := parseHumanInputStatsLocation(r.Header.Get(header), fallback)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid display timezone"})
		return nil, false
	}
	return loc, true
}

func nextDisplayDay(start time.Time) time.Time {
	y, m, d := start.Date()
	return localDayStart(y, m, d+1, start.Location())
}
