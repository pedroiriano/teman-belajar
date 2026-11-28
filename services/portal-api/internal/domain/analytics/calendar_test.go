package analytics

import (
	"testing"
	"time"
)

func TestReportingWindowIncludesJakartaTodayAtUTCBoundary(t *testing.T) {
	now := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	start, end := ReportingWindow(now, 7)
	if start != "2026-10-08" || end != "2026-10-14" {
		t.Fatalf("wrong Jakarta window %s/%s", start, end)
	}
	start, end = ReportingWindow(now, 1)
	if start != end || end != "2026-10-14" {
		t.Fatal("today excluded")
	}
}
