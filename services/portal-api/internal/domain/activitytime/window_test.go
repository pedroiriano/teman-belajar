package activitytime

import (
	"testing"
	"time"
)

func TestWindowBoundariesAndStoredCancellation(t *testing.T) {
	start := time.Date(2026, 9, 19, 17, 31, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	for _, c := range []struct {
		name, status string
		at           time.Time
		want         string
	}{
		{"before", "upcoming", start.Add(-time.Nanosecond), "upcoming"}, {"exact start", "upcoming", start, "live"}, {"exact end", "live", end, "ended"}, {"past stale upcoming", "upcoming", end.Add(time.Hour), "ended"}, {"cancel wins", "cancelled", start, "cancelled"}, {"explicit completed", "completed", start.Add(-time.Hour), "ended"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := State(c.status, &start, &end, c.at); got != c.want {
				t.Fatalf("%s != %s", got, c.want)
			}
		})
	}
	if State("scheduled", &start, nil, end) != "started" || State("scheduled", nil, nil, end) != "unknown" {
		t.Fatal("missing period misrepresented")
	}
	if Label("ended") != "Periode Selesai" {
		t.Fatal("activity end is not learner completion")
	}
}
