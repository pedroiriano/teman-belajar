package analytics

import "time"

// ReportingWindow matches the worker and Moodle plugin's Jakarta calendar dates.
func ReportingWindow(now time.Time, days int) (string, string) {
	current := now.In(time.FixedZone("Asia/Jakarta", 7*60*60))
	return current.AddDate(0, 0, -(days - 1)).Format("2006-01-02"), current.Format("2006-01-02")
}
