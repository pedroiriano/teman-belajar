package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type adminReportCourseRow struct {
	ID        int    `json:"id"`
	ShortName string `json:"short_name"`
	FullName  string `json:"full_name"`
	Category  string `json:"category"`
	Visible   bool   `json:"visible"`
}

type adminReportEnrollmentRow struct {
	ID           string
	UserName     string
	ProgramTitle string
	CohortLabel  string
	Status       string
	StatusText   string
	UpdatedAt    string
}

type adminReportsData struct {
	Days              int
	GeneratedAt       string
	DashSummary       *adminDashData
	Analytics         *adminAnalyticsView
	Courses           []adminReportCourseRow
	Enrollments       []adminReportEnrollmentRow
	EnrConfirmed      int
	EnrPending        int
	EnrRejected       int
	EnrCompleted      int
	AuditRows         []adminAuditRow
	CertVerifyCount   int
	SearchSuccessRate int
	Error             string
}

type adminMoodleEventsPageData struct {
	Summary         adminMoodleInboxView
	FilterStatus    string
	FilterEventType string
	Limit           int
	Offset          int
	Total           int
	PrevURL         string
	NextURL         string
	Error           string
}

func (s *site) adminReportsPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	days, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("days")))
	switch days {
	case 7, 30, 90, 365:
	default:
		days = 30
	}

	rd := &adminReportsData{
		Days:              days,
		GeneratedAt:       time.Now().In(jakartaLoc()).Format("02 Jan 2006, 15.04 WIB"),
		Analytics:         &adminAnalyticsView{Days: days},
		SearchSuccessRate: 100,
	}

	if s.api == "" || sess == nil {
		rd.DashSummary = s.loadAdminDashboard(r, sess)
		rd.DashSummary.Breakdown = []adminBreakdownRow{
			{Module: "Pusat Pengetahuan", Href: "/admin/knowledge", Draft: 2, InReview: 1, Published: 9},
			{Module: "Berita", Href: "/admin/news", Draft: 1, InReview: 1, Published: 6},
			{Module: "Pelatihan Penuh", Href: "/admin/training-programs", Draft: 0, InReview: 1, Published: 4},
		}
		rd.Analytics.TotalPageViews = 1420
		rd.Analytics.UniqueVisitors = 385
		rd.Analytics.SearchTotal = 210
		rd.Analytics.SearchZero = 14
		rd.Analytics.BookmarksTotal = 96
		rd.Analytics.RatingsTotal = 42
		rd.Analytics.EnrolledTotal = 128
		rd.Analytics.CompletedTotal = 74
		rd.SearchSuccessRate = 93
		rd.Courses = []adminReportCourseRow{
			{ID: 2, ShortName: "SPBE-101", FullName: "Tata Kelola SPBE & Manajemen Pengetahuan", Category: "SPBE", Visible: true},
		}
		rd.Enrollments = []adminReportEnrollmentRow{
			{ID: "enr-demo-1", UserName: "Peserta Contoh", ProgramTitle: "Pelatihan Manajemen Pengetahuan ASN", CohortLabel: "Gelombang 1", Status: "confirmed", StatusText: "Terkonfirmasi", UpdatedAt: "2026-11-24T08:00:00Z"},
		}
		rd.EnrConfirmed = 1
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 4500*time.Millisecond)
		defer cancel()

		var wg sync.WaitGroup
		var mu sync.Mutex

		wg.Add(5)
		go func() {
			defer wg.Done()
			dash := s.loadAdminDashboard(r, sess)
			mu.Lock()
			rd.DashSummary = dash
			mu.Unlock()
		}()

		go func() {
			defer wg.Done()
			var statRaw map[string]any
			if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/analytics/statistics?days=%d", days), nil, &statRaw); err == nil {
				mu.Lock()
				if pv, ok := statRaw["page_views"].(map[string]any); ok {
					rd.Analytics.TotalPageViews = firstPositive(intField(pv, "total"), intField(pv, "portal_views")+intField(pv, "admin_views"))
				}
				if uv, ok := statRaw["period_unique_visitors"].(map[string]any); ok {
					rd.Analytics.UniqueVisitors = intField(uv, "value")
				}
				if sr, ok := statRaw["search"].(map[string]any); ok {
					rd.Analytics.SearchTotal = firstPositive(intField(sr, "total_searches"), intField(sr, "executed"))
					rd.Analytics.SearchZero = firstPositive(intField(sr, "zero_results"), intField(sr, "zero_result_count"))
				}
				if eng, ok := statRaw["engagement"].(map[string]any); ok {
					rd.Analytics.BookmarksTotal = firstPositive(intField(eng, "bookmarks"), intField(eng, "total_bookmarks"))
					rd.Analytics.RatingsTotal = firstPositive(intField(eng, "ratings"), intField(eng, "total_ratings"))
				}
				if lrn, ok := statRaw["learning"].(map[string]any); ok {
					rd.Analytics.EnrolledTotal = firstPositive(intField(lrn, "enrollments"), intField(lrn, "total_enrollments"))
					rd.Analytics.CompletedTotal = firstPositive(intField(lrn, "completions"), intField(lrn, "total_completions"))
				}
				if rd.Analytics.SearchTotal > 0 {
					hits := rd.Analytics.SearchTotal - rd.Analytics.SearchZero
					if hits < 0 {
						hits = 0
					}
					rd.SearchSuccessRate = (hits * 100) / rd.Analytics.SearchTotal
				}
				mu.Unlock()
			}
		}()

		go func() {
			defer wg.Done()
			var cRes struct {
				Data []adminReportCourseRow `json:"data"`
			}
			if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/learning/courses", nil, &cRes); err == nil {
				var filtered []adminReportCourseRow
				for _, c := range cRes.Data {
					if c.ID > 1 {
						filtered = append(filtered, c)
					}
				}
				mu.Lock()
				rd.Courses = filtered
				mu.Unlock()
			}
		}()

		go func() {
			defer wg.Done()
			var eRes struct {
				Data []map[string]any `json:"data"`
			}
			if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/admin/enrollments?page=1&page_size=100", nil, &eRes); err == nil {
				var rows []adminReportEnrollmentRow
				var cConf, cPend, cRej, cComp int
				for _, m := range eRes.Data {
					st := strings.ToLower(strings.TrimSpace(strField(m, "status")))
					switch st {
					case "confirmed", "enrolled":
						cConf++
					case "completed":
						cComp++
					case "rejected", "cancelled":
						cRej++
					default:
						cPend++
					}
					rows = append(rows, adminReportEnrollmentRow{
						ID:           idString(m["id"]),
						UserName:     firstNonEmpty(strField(m, "user_name"), strField(m, "learner_name"), strField(m, "user_id"), "Peserta"),
						ProgramTitle: firstNonEmpty(strField(m, "program_title"), strField(m, "title"), strField(m, "program_id"), "Pelatihan"),
						CohortLabel:  firstNonEmpty(strField(m, "cohort_label"), strField(m, "cohort_id"), "—"),
						Status:       st,
						StatusText:   adminStatusLabel(st),
						UpdatedAt:    firstNonEmpty(strField(m, "updated_at"), strField(m, "created_at")),
					})
				}
				mu.Lock()
				rd.Enrollments = rows
				rd.EnrConfirmed = cConf
				rd.EnrPending = cPend
				rd.EnrRejected = cRej
				rd.EnrCompleted = cComp
				mu.Unlock()
			}
		}()

		go func() {
			defer wg.Done()
			var aRes struct {
				Items []adminAuditRow `json:"items"`
				Data  []adminAuditRow `json:"data"`
			}
			if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/admin/audit-events?limit=50", nil, &aRes); err == nil {
				rows := aRes.Items
				if len(rows) == 0 {
					rows = aRes.Data
				}
				certCnt := 0
				for i := range rows {
					if rows[i].Action == "" && rows[i].Event != "" {
						rows[i].Action = rows[i].Event
					}
					rows[i].Result = strings.ToUpper(strings.TrimSpace(rows[i].Result))
					if rows[i].Result == "" {
						rows[i].Result = "UNKNOWN"
					}
					rows[i].ResultTone = auditResultTone(rows[i].Result)
					if strings.Contains(strings.ToUpper(rows[i].Action), "CERTIFICATE") || strings.EqualFold(rows[i].Module, "certificate") {
						certCnt++
					}
				}
				mu.Lock()
				rd.AuditRows = rows
				rd.CertVerifyCount = certCnt
				mu.Unlock()
			}
		}()

		wg.Wait()
		if rd.DashSummary == nil {
			rd.DashSummary = &adminDashData{SLACompliance: 100}
		}
	}

	s.render(w, http.StatusOK, "admin_reports", page{
		Title:        "Pusat Pelaporan & Ekspor Eksekutif",
		Description:  "Laporan komprehensif berbasis data langsung untuk pimpinan: publikasi lintas modul, kursus Moodle, pendaftaran peserta, trafik portal, serta jejak audit.",
		Active:       "reports",
		IsAdmin:      true,
		Example:      s.api == "",
		AdminReports: rd,
	})
}

func (s *site) adminMoodleEventsPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	q := r.URL.Query()
	status := strings.TrimSpace(q.Get("status"))
	switch status {
	case "", "pending", "processing", "processed", "dead_letter":
	default:
		status = ""
	}
	eventType := strings.TrimSpace(q.Get("event_type"))
	limit, _ := strconv.Atoi(strings.TrimSpace(q.Get("limit")))
	if limit != 25 && limit != 50 && limit != 100 {
		limit = 25
	}
	offset, _ := strconv.Atoi(strings.TrimSpace(q.Get("offset")))
	if offset < 0 {
		offset = 0
	}

	data := &adminMoodleEventsPageData{
		FilterStatus:    status,
		FilterEventType: eventType,
		Limit:           limit,
		Offset:          offset,
	}

	if s.api == "" || sess == nil {
		data.Summary = adminMoodleInboxView{
			Pending: 1, Processed: 12, DeadLetter: 1, Total: 14,
			Events: []adminMoodleEventRow{
				{ID: "101", EventID: "evt-demo-101", EventType: "course_completed", Status: "processed", StatusText: "Selesai", SubjectID: "usr-001", Attempts: 1, OccurredAt: "2026-11-25T08:00:00Z"},
				{ID: "102", EventID: "evt-demo-102", EventType: "user_enrolled", Status: "dead_letter", StatusText: "Dead-Letter (Gagal)", SubjectID: "usr-002", Attempts: 5, LastError: "moodle_timeout", OccurredAt: "2026-11-24T14:30:00Z"},
			},
		}
		data.Total = len(data.Summary.Events)
	} else {
		var inboxSum struct {
			Pending    int `json:"pending"`
			Processing int `json:"processing"`
			Processed  int `json:"processed"`
			DeadLetter int `json:"dead_letter"`
			Total      int `json:"total"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/moodle/events/summary", nil, &inboxSum); err == nil {
			data.Summary.Pending = inboxSum.Pending
			data.Summary.Processing = inboxSum.Processing
			data.Summary.Processed = inboxSum.Processed
			data.Summary.DeadLetter = inboxSum.DeadLetter
			data.Summary.Total = inboxSum.Total
		}

		params := url.Values{
			"limit":  {strconv.Itoa(limit)},
			"offset": {strconv.Itoa(offset)},
		}
		if status != "" {
			params.Set("status", status)
		}
		if eventType != "" {
			params.Set("event_type", eventType)
		}
		var evRes struct {
			Items []adminMoodleEventRow `json:"items"`
			Data  []adminMoodleEventRow `json:"data"`
			Total int                   `json:"total"`
		}
		code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/moodle/events?"+params.Encode(), nil, &evRes)
		if err != nil {
			if code == http.StatusForbidden {
				data.Error = "Inspektor Antrean Peristiwa Moodle memerlukan peran Portal Administrator atau LMS Administrator."
			} else {
				data.Error = fallbackMsg(msg, "Daftar peristiwa Moodle belum dapat dimuat dari Portal API.")
			}
		} else {
			rows := evRes.Items
			if len(rows) == 0 {
				rows = evRes.Data
			}
			for _, ev := range rows {
				ev.normalize()
				data.Summary.Events = append(data.Summary.Events, ev)
			}
			data.Total = evRes.Total
			if data.Total == 0 {
				data.Total = len(data.Summary.Events)
			}
			buildPageURL := func(newOffset int) string {
				v := url.Values{"limit": {strconv.Itoa(limit)}}
				if newOffset > 0 {
					v.Set("offset", strconv.Itoa(newOffset))
				}
				if status != "" {
					v.Set("status", status)
				}
				if eventType != "" {
					v.Set("event_type", eventType)
				}
				return "/admin/moodle-events?" + v.Encode()
			}
			if offset > 0 {
				prev := offset - limit
				if prev < 0 {
					prev = 0
				}
				data.PrevURL = buildPageURL(prev)
			}
			if offset+len(data.Summary.Events) < data.Total {
				data.NextURL = buildPageURL(offset + limit)
			}
		}
	}

	s.render(w, http.StatusOK, "admin_moodle_events", page{
		Title:             "Inspektor & Antrean Peristiwa Moodle",
		Description:       "Pantau kotak masuk sinkronisasi webhook Moodle LMS, inspeksi payload JSON peristiwa, dan pulihkan antrean dead-letter.",
		Active:            "moodle-events",
		IsAdmin:           true,
		Example:           s.api == "",
		AdminMoodleEvents: data,
	})
}

func (ev *adminMoodleEventRow) normalize() {
	if ev.ID == "" && ev.IDRaw != "" {
		ev.ID = ev.IDRaw.String()
	}
	if ev.LastError == "" && ev.ErrorCategory != "" {
		ev.LastError = ev.ErrorCategory
	}
	switch strings.ToLower(strings.TrimSpace(ev.Status)) {
	case "dead_letter":
		ev.StatusText = "Dead-Letter (Gagal)"
	case "processing":
		ev.StatusText = "Sedang Diproses"
	case "processed":
		ev.StatusText = "Selesai Diproses"
	case "pending":
		ev.StatusText = "Menunggu"
	default:
		ev.StatusText = adminStatusLabel(ev.Status)
	}
}

func enrollmentDonutJSON(r *adminReportsData) string {
	if r == nil {
		return "{}"
	}
	total := r.EnrConfirmed + r.EnrCompleted + r.EnrPending + r.EnrRejected
	conf := r.EnrConfirmed + r.EnrCompleted
	if total == 0 {
		conf = 1
	}
	items := []map[string]any{
		{"label": "Terkonfirmasi / Selesai", "value": conf, "tone": "primary", "href": "/admin/enrollments"},
		{"label": "Menunggu Verifikasi", "value": r.EnrPending, "tone": "warn", "href": "/admin/enrollments"},
		{"label": "Ditolak / Batal", "value": r.EnrRejected, "tone": "danger", "href": "/admin/enrollments"},
	}
	b, _ := json.Marshal(map[string]any{
		"type":        "donut",
		"title":       "Status Pendaftaran Peserta",
		"centerLabel": strconv.Itoa(len(r.Enrollments)),
		"centerSub":   "Pendaftaran",
		"items":       items,
	})
	return string(b)
}
