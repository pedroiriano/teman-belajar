package training

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestActivityProjectionPreservesCohortStatus(t *testing.T) {
	start := time.Now().Add(-2 * time.Hour)
	end := start.Add(time.Hour)
	item := Cohort{Status: "scheduled", StartsAt: &start, EndsAt: &end}
	b, err := json.Marshal(item)
	if err != nil || !strings.Contains(string(b), `"activity_state":"ended"`) || !strings.Contains(string(b), `"status":"scheduled"`) || item.Status != "scheduled" {
		t.Fatalf("projection mutated or missing: %s %v", b, err)
	}
}
