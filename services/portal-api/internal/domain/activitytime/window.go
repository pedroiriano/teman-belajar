package activitytime

import "time"

// State is a read-only time projection, never learner completion or stored workflow state.
func State(status string, start, end *time.Time, now time.Time) string {
	if status == "cancelled" {
		return "cancelled"
	}
	if status == "completed" {
		return "ended"
	}
	if start == nil || start.IsZero() || (end != nil && !end.After(*start)) {
		return "unknown"
	}
	if end != nil && !now.Before(*end) {
		return "ended"
	}
	if now.Before(*start) {
		return "upcoming"
	}
	if end == nil {
		return "started"
	}
	return "live"
}
func Label(state string) string {
	switch state {
	case "cancelled":
		return "Dibatalkan"
	case "ended":
		return "Periode Selesai"
	case "upcoming":
		return "Akan Datang"
	case "live":
		return "Sedang Berlangsung"
	case "started":
		return "Sudah Dimulai"
	default:
		return "Jadwal Belum Lengkap"
	}
}
