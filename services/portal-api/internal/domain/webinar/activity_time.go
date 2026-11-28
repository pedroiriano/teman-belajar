package webinar

import (
	"encoding/json"
	"teman-belajar-api/internal/domain/activitytime"
	"time"
)

// Keep the stored status intact; all API consumers receive the same period label.
func (item Session) MarshalJSON() ([]byte, error) {
	type plain Session
	state := activitytime.State(item.Status, &item.StartsAt, &item.EndsAt, time.Now())
	return json.Marshal(struct {
		plain
		ActivityState string `json:"activity_state"`
		ActivityLabel string `json:"activity_label"`
	}{plain(item), state, activitytime.Label(state)})
}
