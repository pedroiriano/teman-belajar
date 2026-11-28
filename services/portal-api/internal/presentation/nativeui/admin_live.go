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

const editorialSLATargetHours = 48

type adminSLAStatus struct {
	State      string // "ok", "warning", "breached"
	Label      string
	AgeHours   int
	Remaining  string
}

type adminReviewRow struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Module    string `json:"module"`
	Status    string `json:"status"`
	Author    string `json:"author"`
	UpdatedAt string `json:"updated_at"`
	SLA       adminSLAStatus
}

type adminBreakdownRow struct {
	Module    string
	Href      string
	Draft     int
	InReview  int
	Approved  int
	Published int
	Archived  int
}

type adminDashData struct {
	TotalPublished  int
	TotalDraft      int
	PendingReview   int
	ActivePrograms  int
	SLABreached     int
	SLAWarning      int
	SLACompliance   int
	MoodleAvailable bool
	MoodleCourses   int
	Breakdown       []adminBreakdownRow
	ReviewQueue     []adminReviewRow
	Error           string
}

type adminHealthDep struct {
	Key            string `json:"key"`
	Name           string `json:"name"`
	Group          string `json:"group"`
	Status         string `json:"status"`
	SLATargetLabel string `json:"sla_target_label"`
	SLAStatus      string `json:"sla_status"`
	ErrorClass     string `json:"error_class"`
	CheckedAt      string `json:"checked_at"`
}

type adminAuditRow struct {
	ID            string            `json:"id"`
	OccurredAt    string            `json:"occurred_at"`
	ActorUserID   string            `json:"actor_user_id"`
	Event         string            `json:"event"`
	Action        string            `json:"action"`
	Module        string            `json:"module"`
	TargetType    string            `json:"target_type"`
	TargetID      string            `json:"target_id"`
	Result        string            `json:"result"`
	IPMasked      string            `json:"ip_masked"`
	CorrelationID string            `json:"correlation_id"`
	Metadata      map[string]string `json:"metadata"`
	ResultTone    string            `json:"-"`
}

type adminRoleRow struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type adminMoodleEventRow struct {
	IDRaw         json.Number `json:"id"`
	ID            string      `json:"-"`
	EventID       string      `json:"event_id"`
	EventType     string      `json:"event_type"`
	Source        string      `json:"source"`
	Status        string      `json:"status"`
	StatusText    string      `json:"-"`
	SubjectID     string      `json:"subject_id"`
	Attempts      int         `json:"attempts"`
	ErrorCategory string      `json:"error_category"`
	LastError     string      `json:"last_error"`
	OccurredAt    string      `json:"occurred_at"`
	ReceivedAt    string      `json:"received_at"`
	ProcessedAt   string      `json:"processed_at"`
}

type adminMoodleInboxView struct {
	Pending    int
	Processing int
	Processed  int
	DeadLetter int
	Total      int
	Events     []adminMoodleEventRow
}

type adminAnalyticsView struct {
	Days           int
	TotalPageViews int
	UniqueVisitors int
	SearchTotal    int
	SearchZero     int
	BookmarksTotal int
	RatingsTotal   int
	EnrolledTotal  int
	CompletedTotal int
}

type adminConfigVersionRow struct {
	Version     int64  `json:"version"`
	Status      string `json:"status"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
	PublishedAt string `json:"published_at"`
}

type adminOpsData struct {
	Kind                  string // "statistics", "integration_health", "audit", "settings", "roles"
	OverallStatus         string
	SLAComplianceText     string
	CriticalMet           bool
	TargetCount           int
	MetCount              int
	WarningCount          int
	BreachedCount         int
	Dependencies          []adminHealthDep
	MoodleInbox           *adminMoodleInboxView
	AuditEvents           []adminAuditRow
	AuditFilterModule     string
	AuditFilterActor      string
	AuditFilterEvent      string
	AuditFilterTargetType string
	AuditFilterTargetID   string
	AuditFilterCorrID     string
	AuditFilterResult     string
	AuditFilterFrom       string
	AuditFilterTo         string
	AuditLimit            int
	AuditCursor           string
	AuditNextCursor       string
	AuditNextURL          string
	AuditExportURL        string
	AuditSuccessCount     int
	AuditAlertCount       int
	AuditHasAdvFilter     bool
	Roles                 []adminRoleRow
	ConfigVersion         int64
	ConfigSource          string
	Tagline               string
	LogoMediaID           string
	Summary               string
	BannerEnabled         bool
	BannerTitle           string
	BannerBody            string
	BannerHref            string
	ContactHelpLabel      string
	ContactHelpHref       string
	ContactEmail          string
	SEODefaultTitle       string
	SEODefaultDescription string
	ConfigVersions        []adminConfigVersionRow
	DashSummary           *adminDashData
	Analytics             *adminAnalyticsView
	Error                 string
}

func computeEditorialSLA(updatedAt string) adminSLAStatus {
	t, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return adminSLAStatus{State: "ok", Label: "Dalam SLA", Remaining: "48 jam"}
	}
	hours := int(time.Since(t).Hours())
	if hours < 0 {
		hours = 0
	}
	if hours >= editorialSLATargetHours {
		over := hours - editorialSLATargetHours
		return adminSLAStatus{State: "breached", Label: fmt.Sprintf("Lewat SLA +%d jam", over), AgeHours: hours, Remaining: "Terlampaui"}
	}
	rem := editorialSLATargetHours - hours
	if rem <= 12 {
		return adminSLAStatus{State: "warning", Label: fmt.Sprintf("Sisa %d jam", rem), AgeHours: hours, Remaining: fmt.Sprintf("%d jam", rem)}
	}
	return adminSLAStatus{State: "ok", Label: fmt.Sprintf("Aman (%d/%d jam)", hours, editorialSLATargetHours), AgeHours: hours, Remaining: fmt.Sprintf("%d jam", rem)}
}

func isAdminRoleList(roles []string) bool {
	for _, role := range roles {
		switch role {
		case "Super Administrator", "Portal Administrator", "Content Editor", "Reviewer", "Course Manager", "LMS Administrator", "Auditor":
			return true
		}
	}
	return false
}

// adminLanding renders the dedicated Login Landing Page at "/" in AdminMode when unauthenticated,
// and forwards authenticated administrators directly to "/admin".
func (s *site) adminLanding(w http.ResponseWriter, r *http.Request) {
	if !s.auth.Enabled() {
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}
	sess := s.currentSession(r)
	if sess == nil {
		s.render(w, http.StatusOK, "admin_login", page{
			Title:           "Masuk Ruang Kerja Admin",
			Description:     "Kelola kurasi pengetahuan, antrean peninjauan SLA 48 jam, pelatihan formal Moodle, dan tata kelola platform Teman Belajar.",
			Active:          "admin-login",
			IsAdmin:         true,
			StandaloneLogin: true,
			SectionPath:     "/admin",
		})
		return
	}
	if !isAdminRoleList(sess.Roles) {
		s.render(w, http.StatusForbidden, "admin_login", page{
			Title:           "Akses Ruang Kerja Ditolak",
			Description:     "Akun Anda tidak memiliki peran pengelola (Content Editor, Reviewer, Course Manager, atau Administrator).",
			Active:          "admin-login",
			IsAdmin:         true,
			StandaloneLogin: true,
			Error:           "403 Forbidden — Akses ruang kerja Admin memerlukan peran resmi pada Keycloak RBAC.",
			SectionPath:     "/admin",
		})
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// requireAdmin enforces Keycloak OIDC + RBAC for live Admin pages when auth is enabled.
// Returns (session, handled) where handled=true means a login/403 response was already written.
func (s *site) requireAdmin(w http.ResponseWriter, r *http.Request) (*authSession, bool) {
	sess := s.currentSession(r)
	if !s.auth.Enabled() {
		return sess, false
	}
	if sess == nil {
		s.render(w, http.StatusOK, "admin_login", page{
			Title:           "Masuk Ruang Kerja Admin",
			Description:     "Gunakan akun resmi Teman Belajar dengan peran editorial atau administrator untuk mengelola konten dan pelatihan.",
			Active:          "admin-login",
			IsAdmin:         true,
			StandaloneLogin: true,
			SectionPath:     r.URL.RequestURI(),
		})
		return nil, true
	}
	if !isAdminRoleList(sess.Roles) {
		s.render(w, http.StatusForbidden, "admin_login", page{
			Title:           "Akses Ruang Kerja Ditolak",
			Description:     "Akun Anda tidak memiliki peran pengelola (Content Editor, Reviewer, Course Manager, atau Administrator).",
			Active:          "admin-login",
			IsAdmin:         true,
			StandaloneLogin: true,
			Error:           "403 Forbidden — Akses ruang kerja Admin memerlukan peran resmi pada Keycloak RBAC.",
			SectionPath:     r.URL.RequestURI(),
		})
		return nil, true
	}
	return sess, false
}

func (s *site) requireAdminMutation(w http.ResponseWriter, r *http.Request) (*authSession, bool) {
	sess := s.currentSession(r)
	if !s.auth.Enabled() {
		if !s.verifyCSRF(r, sess) {
			http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
			return nil, false
		}
		return sess, true
	}
	if sess == nil || !isAdminRoleList(sess.Roles) || !s.verifyCSRF(r, sess) {
		http.Error(w, "Akses ditolak atau token CSRF tidak valid", http.StatusForbidden)
		return nil, false
	}
	return sess, true
}

func (s *site) loadAdminDashboard(r *http.Request, sess *authSession) *adminDashData {
	out := &adminDashData{}
	if s.api == "" || sess == nil {
		out.TotalPublished = 3
		out.TotalDraft = 3
		out.PendingReview = 3
		out.ActivePrograms = 2
		out.SLACompliance = 100
		return out
	}
	var res struct {
		KPI struct {
			TotalPublished int `json:"total_published"`
			TotalDraft     int `json:"total_draft"`
			PendingReview  int `json:"pending_review"`
			ActivePrograms int `json:"active_programs"`
		} `json:"kpi"`
		ContentBreakdown struct {
			Knowledge     struct{ Draft, InReview, Approved, Published, Archived int } `json:"knowledge"`
			News          struct{ Draft, InReview, Approved, Published, Archived int } `json:"news"`
			Announcements struct{ Draft, InReview, Approved, Published, Archived int } `json:"announcements"`
			FAQs          struct{ Draft, InReview, Approved, Published, Archived int } `json:"faqs"`
			Microlearning struct{ Draft, InReview, Approved, Published, Archived int } `json:"microlearning"`
			Training      struct{ Draft, InReview, Approved, Published, Archived int } `json:"training"`
			LearningPaths struct{ Draft, InReview, Approved, Published, Archived int } `json:"learning_paths"`
		} `json:"content_breakdown"`
		ReviewQueue []adminReviewRow `json:"review_queue"`
		Moodle      struct {
			Available    bool `json:"available"`
			TotalCourses *int `json:"total_courses"`
		} `json:"moodle"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/dashboard/summary", nil, &res); err != nil {
		out.Error = fallbackMsg(msg, "Ringkasan dasbor belum dapat dimuat dari Portal API.")
		return out
	}
	out.TotalPublished = res.KPI.TotalPublished
	out.TotalDraft = res.KPI.TotalDraft
	out.PendingReview = res.KPI.PendingReview
	out.ActivePrograms = res.KPI.ActivePrograms
	out.MoodleAvailable = res.Moodle.Available
	if res.Moodle.TotalCourses != nil {
		out.MoodleCourses = *res.Moodle.TotalCourses
	}
	cb := res.ContentBreakdown
	out.Breakdown = []adminBreakdownRow{
		{Module: "Pusat Pengetahuan", Href: "/admin/knowledge", Draft: cb.Knowledge.Draft, InReview: cb.Knowledge.InReview, Approved: cb.Knowledge.Approved, Published: cb.Knowledge.Published, Archived: cb.Knowledge.Archived},
		{Module: "Berita", Href: "/admin/news", Draft: cb.News.Draft, InReview: cb.News.InReview, Approved: cb.News.Approved, Published: cb.News.Published, Archived: cb.News.Archived},
		{Module: "Pengumuman", Href: "/admin/announcements", Draft: cb.Announcements.Draft, InReview: cb.Announcements.InReview, Approved: cb.Announcements.Approved, Published: cb.Announcements.Published, Archived: cb.Announcements.Archived},
		{Module: "FAQ & Bantuan", Href: "/admin/faqs", Draft: cb.FAQs.Draft, InReview: cb.FAQs.InReview, Approved: cb.FAQs.Approved, Published: cb.FAQs.Published, Archived: cb.FAQs.Archived},
		{Module: "Pelatihan Penuh", Href: "/admin/training-programs", Draft: cb.Training.Draft, InReview: cb.Training.InReview, Approved: cb.Training.Approved, Published: cb.Training.Published, Archived: cb.Training.Archived},
		{Module: "Pembelajaran Singkat", Href: "/admin/microlearning", Draft: cb.Microlearning.Draft, InReview: cb.Microlearning.InReview, Approved: cb.Microlearning.Approved, Published: cb.Microlearning.Published, Archived: cb.Microlearning.Archived},
		{Module: "Jalur Belajar", Href: "/admin/learning-paths", Draft: cb.LearningPaths.Draft, InReview: cb.LearningPaths.InReview, Approved: cb.LearningPaths.Approved, Published: cb.LearningPaths.Published, Archived: cb.LearningPaths.Archived},
	}
	within := 0
	for _, row := range res.ReviewQueue {
		row.SLA = computeEditorialSLA(row.UpdatedAt)
		switch row.SLA.State {
		case "breached":
			out.SLABreached++
		case "warning":
			out.SLAWarning++
			within++
		default:
			within++
		}
		out.ReviewQueue = append(out.ReviewQueue, row)
	}
	if len(out.ReviewQueue) == 0 {
		out.SLACompliance = 100
	} else {
		out.SLACompliance = (within * 100) / len(out.ReviewQueue)
	}
	return out
}

func (s *site) dashboard(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	// Preserve preview mode on /admin when no live API+Auth session is active
	if s.api == "" || sess == nil {
		s.render(w, http.StatusOK, "admin", page{
			Title: "Ruang kerja editorial", Description: "Lihat antrean dan pilih pekerjaan yang perlu ditangani.",
			Active: "admin", IsAdmin: true, Example: true, Queue: queueFixtures, Trends: editorialTrends,
		})
		return
	}
	dash := s.loadAdminDashboard(r, sess)
	s.render(w, http.StatusOK, "admin_dashboard", page{
		Title: "Dasbor Eksekutif Admin", Description: "Pantau antrean peninjauan SLA 48 jam, status publikasi lintas modul, dan kesehatan layanan.",
		Active: "admin", IsAdmin: true, AdminDash: dash,
	})
}

func (s *site) adminReviewQueue(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	moduleFilter := strings.TrimSpace(r.URL.Query().Get("module"))
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	dash := &adminDashData{}
	if s.api != "" && sess != nil {
		params := url.Values{"limit": {"50"}}
		if moduleFilter != "" {
			params.Set("module", moduleFilter)
		}
		if statusFilter != "" {
			params.Set("status", statusFilter)
		}
		var wf struct {
			Data []adminReviewRow `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/workflow?"+params.Encode(), nil, &wf); err != nil {
			dash.Error = fallbackMsg(msg, "Antrean peninjauan belum dapat dimuat.")
		} else {
			within := 0
			for _, item := range wf.Data {
				item.SLA = computeEditorialSLA(item.UpdatedAt)
				if item.SLA.State == "breached" {
					dash.SLABreached++
				} else {
					if item.SLA.State == "warning" {
						dash.SLAWarning++
					}
					within++
				}
				dash.ReviewQueue = append(dash.ReviewQueue, item)
			}
			if len(dash.ReviewQueue) == 0 {
				dash.SLACompliance = 100
			} else {
				dash.SLACompliance = (within * 100) / len(dash.ReviewQueue)
			}
		}
	} else {
		dash.SLACompliance = 100
		for _, q := range queueFixtures {
			dash.ReviewQueue = append(dash.ReviewQueue, adminReviewRow{
				ID: q.ID, Title: q.Title, Module: "knowledge", Status: "in_review", UpdatedAt: q.Date + "T08:00:00Z",
				SLA: adminSLAStatus{State: "ok", Label: "Aman (12/48 jam)"},
			})
		}
	}
	s.render(w, http.StatusOK, "admin_review_queue", page{
		Title: "Antrean Peninjauan (Work Inbox & SLA)", Description: "Tindak lanjuti pengajuan lintas modul sebelum batas SLA 2×24 jam.",
		Active: "review-queue", IsAdmin: true, Example: s.api == "", Query: moduleFilter, Category: statusFilter, AdminDash: dash,
	})
}

func (s *site) adminReviewTransition(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	module := strings.TrimSpace(r.PostFormValue("module"))
	id := strings.TrimSpace(r.PostFormValue("id"))
	action := strings.TrimSpace(r.PostFormValue("action"))
	note := strings.TrimSpace(r.PostFormValue("note"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/review-queue")
	if id == "" || module == "" || action == "" {
		s.setFlash(w, "error", "Parameter transisi tidak lengkap.")
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	if note != "" {
		revID := "admin-preview"
		revName := "Peninjau Editorial"
		if sess != nil {
			if sess.Subject != "" {
				revID = sess.Subject
			}
			revName = firstNonEmpty(sess.Name, sess.Username, "Peninjau Editorial")
		}
		_, _, _ = s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/review-notes", map[string]string{
			"entity_type": module, "entity_id": id, "action": action, "notes": note, "reviewer_id": revID, "reviewer_name": revName,
		}, nil)
	}
	payload := map[string]any{
		"action": action,
		"items":  []map[string]string{{"module": module, "id": id}},
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/batch-transitions", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Transisi status belum dapat diproses."))
	} else {
		s.setFlash(w, "success", "Status item berhasil diperbarui ("+action+").")
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) adminStatistics(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	days, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("days")))
	switch days {
	case 7, 30, 90:
	default:
		days = 30
	}
	ops := &adminOpsData{Kind: "statistics", DashSummary: s.loadAdminDashboard(r, sess), Analytics: &adminAnalyticsView{Days: days}}
	if s.api != "" && sess != nil {
		var statRaw map[string]any
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/analytics/statistics?days=%d", days), nil, &statRaw); err == nil {
			if pv, ok := statRaw["page_views"].(map[string]any); ok {
				ops.Analytics.TotalPageViews = firstPositive(intField(pv, "total"), intField(pv, "portal_views")+intField(pv, "admin_views"))
			}
			if uv, ok := statRaw["period_unique_visitors"].(map[string]any); ok {
				ops.Analytics.UniqueVisitors = intField(uv, "value")
			}
			if sr, ok := statRaw["search"].(map[string]any); ok {
				ops.Analytics.SearchTotal = firstPositive(intField(sr, "total_searches"), intField(sr, "executed"))
				ops.Analytics.SearchZero = firstPositive(intField(sr, "zero_results"), intField(sr, "zero_result_count"))
			}
			if eng, ok := statRaw["engagement"].(map[string]any); ok {
				ops.Analytics.BookmarksTotal = firstPositive(intField(eng, "bookmarks"), intField(eng, "total_bookmarks"))
				ops.Analytics.RatingsTotal = firstPositive(intField(eng, "ratings"), intField(eng, "total_ratings"))
			}
			if lrn, ok := statRaw["learning"].(map[string]any); ok {
				ops.Analytics.EnrolledTotal = firstPositive(intField(lrn, "enrollments"), intField(lrn, "total_enrollments"))
				ops.Analytics.CompletedTotal = firstPositive(intField(lrn, "completions"), intField(lrn, "total_completions"))
			}
		}
	}
	s.render(w, http.StatusOK, "admin_ops", page{
		Title: "Statistik & Analitik Portal", Description: "Rekap publikasi per modul, tingkat kepatuhan SLA tinjauan 48 jam, serta analitik trafik, pencarian, dan pembelajaran.",
		Active: "statistics", IsAdmin: true, Example: s.api == "", AdminOps: ops,
	})
}

func (s *site) adminIntegrationHealth(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	ops := &adminOpsData{Kind: "integration_health", OverallStatus: "healthy", SLAComplianceText: "100%", CriticalMet: true, MoodleInbox: &adminMoodleInboxView{}}
	if s.api != "" && sess != nil {
		var snap struct {
			Status       string           `json:"status"`
			Dependencies []adminHealthDep `json:"dependencies"`
			SLASummary   *struct {
				TargetCount       int     `json:"target_count"`
				MetCount          int     `json:"met_count"`
				WarningCount      int     `json:"warning_count"`
				BreachedCount     int     `json:"breached_count"`
				CompliancePercent float64 `json:"compliance_percent"`
				CriticalMet       bool    `json:"critical_met"`
			} `json:"sla_summary"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/integration-health", nil, &snap); err != nil {
			ops.Error = fallbackMsg(msg, "Kesehatan integrasi memerlukan peran Portal Administrator atau layanan sedang sibuk.")
		} else {
			ops.OverallStatus = snap.Status
			ops.Dependencies = snap.Dependencies
			if snap.SLASummary != nil {
				ops.TargetCount = snap.SLASummary.TargetCount
				ops.MetCount = snap.SLASummary.MetCount
				ops.WarningCount = snap.SLASummary.WarningCount
				ops.BreachedCount = snap.SLASummary.BreachedCount
				ops.CriticalMet = snap.SLASummary.CriticalMet
				ops.SLAComplianceText = strconv.Itoa(int(snap.SLASummary.CompliancePercent+0.5)) + "%"
			}
		}
		var inboxSum struct {
			Pending    int `json:"pending"`
			Processing int `json:"processing"`
			Processed  int `json:"processed"`
			DeadLetter int `json:"dead_letter"`
			Total      int `json:"total"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/moodle/events/summary", nil, &inboxSum); err == nil {
			ops.MoodleInbox.Pending = inboxSum.Pending
			ops.MoodleInbox.Processing = inboxSum.Processing
			ops.MoodleInbox.Processed = inboxSum.Processed
			ops.MoodleInbox.DeadLetter = inboxSum.DeadLetter
			ops.MoodleInbox.Total = inboxSum.Total
		}
		var evRes struct {
			Items []adminMoodleEventRow `json:"items"`
			Data  []adminMoodleEventRow `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/moodle/events?limit=25", nil, &evRes); err == nil {
			rows := evRes.Items
			if len(rows) == 0 {
				rows = evRes.Data
			}
			for _, ev := range rows {
				ev.normalize()
				ops.MoodleInbox.Events = append(ops.MoodleInbox.Events, ev)
			}
		}
	}
	s.render(w, http.StatusOK, "admin_ops", page{
		Title: "Kesehatan Integrasi & Antrean Moodle", Description: "Pemantauan SLA layanan inti serta kotak masuk peristiwa sinkronisasi Moodle LMS dan pemulihan dead-letter.",
		Active: "integration-health", IsAdmin: true, Example: s.api == "", AdminOps: ops,
	})
}

func isAuditUUID(v string) bool {
	if len(v) != 36 {
		return false
	}
	for i, c := range v {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func isAuditSuccessResult(res string) bool {
	switch strings.ToUpper(strings.TrimSpace(res)) {
	case "SUCCESS", "CREATED", "OK", "ALLOWED":
		return true
	default:
		return false
	}
}

func auditResultTone(res string) string {
	if isAuditSuccessResult(res) {
		return "ok"
	}
	switch strings.ToUpper(strings.TrimSpace(res)) {
	case "DENIED", "FAILED":
		return "breached"
	default:
		return "warning"
	}
}

func normalizeAuditFilterParams(r *http.Request, forExport bool) (url.Values, string, string, string) {
	q := r.URL.Query()
	vals := url.Values{}
	qMod := strings.TrimSpace(q.Get("module"))
	qActor := strings.TrimSpace(q.Get("actor"))
	qEvent := strings.TrimSpace(q.Get("event"))
	qTType := strings.TrimSpace(q.Get("target_type"))
	qTID := strings.TrimSpace(q.Get("target_id"))
	qCorr := strings.TrimSpace(q.Get("correlation_id"))
	qRes := strings.ToUpper(strings.TrimSpace(q.Get("result")))
	qFrom := strings.TrimSpace(q.Get("from"))
	qTo := strings.TrimSpace(q.Get("to"))
	qCursor := strings.TrimSpace(q.Get("cursor"))

	if qActor != "" && !isAuditUUID(qActor) {
		return nil, qFrom, qTo, "Filter Aktor harus berformat UUID pengguna 36 karakter (contoh: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx)."
	}
	todayUTC := time.Now().UTC().Format("2006-01-02")
	if forExport && qFrom == "" && qTo == "" {
		now := time.Now().UTC()
		qFrom = now.AddDate(0, 0, -6).Format("2006-01-02")
		qTo = now.Format("2006-01-02")
	} else if qFrom != "" && qTo == "" {
		if pFrom, err := time.Parse("2006-01-02", qFrom); err == nil {
			if forExport {
				maxTo := pFrom.AddDate(0, 0, 30)
				if now := time.Now().UTC(); maxTo.After(now) {
					qTo = now.Format("2006-01-02")
				} else {
					qTo = maxTo.Format("2006-01-02")
				}
			} else if qFrom > todayUTC {
				qTo = qFrom
			} else {
				qTo = todayUTC
			}
		}
	} else if qFrom == "" && qTo != "" {
		if pTo, err := time.Parse("2006-01-02", qTo); err == nil {
			qFrom = pTo.AddDate(0, 0, -29).Format("2006-01-02")
		}
	}
	if qFrom != "" && qTo != "" {
		pFrom, err1 := time.Parse("2006-01-02", qFrom)
		pTo, err2 := time.Parse("2006-01-02", qTo)
		if err1 != nil || err2 != nil {
			return nil, qFrom, qTo, "Format tanggal harus YYYY-MM-DD."
		}
		if pFrom.After(pTo) {
			return nil, qFrom, qTo, "Tanggal mulai ('Dari Tanggal') tidak boleh melebihi tanggal akhir ('Sampai Tanggal')."
		}
		if forExport && pTo.Sub(pFrom) > 30*24*time.Hour {
			return nil, qFrom, qTo, "Rentang tanggal ekspor CSV resmi maksimal 31 hari kalender UTC."
		}
		vals.Set("from", qFrom)
		vals.Set("to", qTo)
	}
	if qMod != "" {
		vals.Set("module", qMod)
	}
	if qActor != "" {
		vals.Set("actor", qActor)
	}
	if qEvent != "" {
		vals.Set("event", qEvent)
	}
	if qTType != "" {
		vals.Set("target_type", qTType)
	}
	if qTID != "" {
		vals.Set("target_id", qTID)
	}
	if qCorr != "" {
		vals.Set("correlation_id", qCorr)
	}
	if qRes != "" {
		vals.Set("result", qRes)
	}
	if !forExport {
		lim, _ := strconv.Atoi(strings.TrimSpace(q.Get("limit")))
		if lim != 25 && lim != 50 && lim != 100 {
			lim = 50
		}
		vals.Set("limit", strconv.Itoa(lim))
		if qCursor != "" {
			vals.Set("cursor", qCursor)
		}
	}
	return vals, qFrom, qTo, ""
}

func (s *site) adminAudit(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	q := r.URL.Query()
	lim, _ := strconv.Atoi(strings.TrimSpace(q.Get("limit")))
	if lim != 25 && lim != 50 && lim != 100 {
		lim = 50
	}
	vals, normFrom, normTo, valErr := normalizeAuditFilterParams(r, false)
	qMod := strings.TrimSpace(q.Get("module"))
	qActor := strings.TrimSpace(q.Get("actor"))
	qEvent := strings.TrimSpace(q.Get("event"))
	qTType := strings.TrimSpace(q.Get("target_type"))
	qTID := strings.TrimSpace(q.Get("target_id"))
	qCorr := strings.TrimSpace(q.Get("correlation_id"))
	qRes := strings.ToUpper(strings.TrimSpace(q.Get("result")))
	qCursor := strings.TrimSpace(q.Get("cursor"))

	ops := &adminOpsData{
		Kind:                  "audit",
		AuditFilterModule:     qMod,
		AuditFilterActor:      qActor,
		AuditFilterEvent:      qEvent,
		AuditFilterTargetType: qTType,
		AuditFilterTargetID:   qTID,
		AuditFilterCorrID:     qCorr,
		AuditFilterResult:     qRes,
		AuditFilterFrom:       normFrom,
		AuditFilterTo:         normTo,
		AuditLimit:            lim,
		AuditCursor:           qCursor,
		AuditHasAdvFilter:     qActor != "" || qTType != "" || qTID != "" || qCorr != "",
	}
	exportVals := url.Values{}
	if qMod != "" {
		exportVals.Set("module", qMod)
	}
	if qActor != "" {
		exportVals.Set("actor", qActor)
	}
	if qEvent != "" {
		exportVals.Set("event", qEvent)
	}
	if qTType != "" {
		exportVals.Set("target_type", qTType)
	}
	if qTID != "" {
		exportVals.Set("target_id", qTID)
	}
	if qCorr != "" {
		exportVals.Set("correlation_id", qCorr)
	}
	if qRes != "" {
		exportVals.Set("result", qRes)
	}
	if normFrom != "" {
		exportVals.Set("from", normFrom)
	}
	if normTo != "" {
		exportVals.Set("to", normTo)
	}
	if encoded := exportVals.Encode(); encoded != "" {
		ops.AuditExportURL = "/admin/audit/export?" + encoded
	} else {
		ops.AuditExportURL = "/admin/audit/export"
	}

	if valErr != "" {
		ops.Error = valErr
	} else if s.api != "" && sess != nil {
		var res struct {
			Items      []adminAuditRow `json:"items"`
			Data       []adminAuditRow `json:"data"`
			NextCursor string          `json:"next_cursor"`
		}
		code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/audit-events?"+vals.Encode(), nil, &res)
		if err != nil {
			switch code {
			case http.StatusForbidden:
				ops.Error = "Akses Pusat Jejak Audit memerlukan peran Portal Administrator."
			case http.StatusUnprocessableEntity:
				ops.Error = fallbackMsg(msg, "Filter pencarian audit tidak valid. Periksa format UUID aktor dan rentang tanggal.")
			default:
				ops.Error = fallbackMsg(msg, "Data jejak audit belum dapat dimuat dari Portal API.")
			}
		} else {
			rows := res.Items
			if len(rows) == 0 && len(res.Data) > 0 {
				rows = res.Data
			}
			for i := range rows {
				if rows[i].Action == "" && rows[i].Event != "" {
					rows[i].Action = rows[i].Event
				}
				rows[i].Result = strings.ToUpper(strings.TrimSpace(rows[i].Result))
				if rows[i].Result == "" {
					rows[i].Result = "UNKNOWN"
				}
				rows[i].ResultTone = auditResultTone(rows[i].Result)
				if isAuditSuccessResult(rows[i].Result) {
					ops.AuditSuccessCount++
				} else {
					ops.AuditAlertCount++
				}
			}
			ops.AuditEvents = rows
			ops.AuditNextCursor = res.NextCursor
			if res.NextCursor != "" {
				nextVals := url.Values{}
				for k, v := range vals {
					if len(v) > 0 {
						nextVals.Set(k, v[0])
					}
				}
				nextVals.Set("cursor", res.NextCursor)
				ops.AuditNextURL = "/admin/audit?" + nextVals.Encode()
			}
		}
	}
	s.render(w, http.StatusOK, "admin_ops", page{
		Title: "Pusat Jejak Audit", Description: "Rekaman aktivitas administratif immutable (retensi 365 hari), filter terstruktur, paginasi kursor server, detail peristiwa, dan ekspor CSV resmi.",
		Active: "audit", IsAdmin: true, Example: s.api == "", AdminOps: ops,
	})
}

func (s *site) adminSettings(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	ops := &adminOpsData{Kind: "settings", ConfigSource: "default"}
	if s.api != "" && sess != nil {
		type cfgBody struct {
			Identity struct {
				Tagline     string `json:"tagline"`
				LogoMediaID string `json:"logo_media_id"`
			} `json:"identity"`
			Banner struct {
				Enabled bool   `json:"enabled"`
				Title   string `json:"title"`
				Body    string `json:"body"`
				Href    string `json:"href"`
			} `json:"banner"`
			Footer struct {
				Summary string `json:"summary"`
			} `json:"footer"`
			Contact struct {
				HelpLabel string `json:"help_label"`
				HelpHref  string `json:"help_href"`
				Email     string `json:"email"`
			} `json:"contact"`
			SEO struct {
				DefaultTitle       string `json:"default_title"`
				DefaultDescription string `json:"default_description"`
			} `json:"seo"`
		}
		type cfgRev struct {
			Version     int64   `json:"version"`
			Status      string  `json:"status"`
			Config      cfgBody `json:"config"`
			CreatedBy   string  `json:"created_by"`
			CreatedAt   string  `json:"created_at"`
			PublishedAt string  `json:"published_at"`
		}
		var state struct {
			HeadVersion int64    `json:"head_version"`
			Draft       *cfgRev  `json:"draft"`
			Published   *cfgRev  `json:"published"`
			Versions    []cfgRev `json:"versions"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/platform-configuration", nil, &state); err != nil {
			ops.Error = fallbackMsg(msg, "Pengaturan platform memerlukan peran Portal Administrator.")
		} else {
			ops.ConfigVersion = state.HeadVersion
			activeRev := state.Draft
			if activeRev != nil {
				ops.ConfigSource = "draft"
			} else if state.Published != nil {
				activeRev = state.Published
				ops.ConfigSource = "published"
			}
			if activeRev != nil {
				c := activeRev.Config
				ops.Tagline = c.Identity.Tagline
				ops.LogoMediaID = c.Identity.LogoMediaID
				ops.Summary = c.Footer.Summary
				ops.BannerEnabled = c.Banner.Enabled
				ops.BannerTitle = c.Banner.Title
				ops.BannerBody = c.Banner.Body
				ops.BannerHref = c.Banner.Href
				ops.ContactHelpLabel = c.Contact.HelpLabel
				ops.ContactHelpHref = c.Contact.HelpHref
				ops.ContactEmail = c.Contact.Email
				ops.SEODefaultTitle = c.SEO.DefaultTitle
				ops.SEODefaultDescription = c.SEO.DefaultDescription
			}
			for _, v := range state.Versions {
				ops.ConfigVersions = append(ops.ConfigVersions, adminConfigVersionRow{
					Version: v.Version, Status: v.Status, CreatedBy: v.CreatedBy, CreatedAt: v.CreatedAt, PublishedAt: v.PublishedAt,
				})
			}
		}
	}
	s.render(w, http.StatusOK, "admin_ops", page{
		Title: "Pengaturan Platform", Description: "Kelola identitas, banner pengumuman global, kontak bantuan, SEO default, publikasi draf, dan rollback versi.",
		Active: "settings", IsAdmin: true, Example: s.api == "", AdminOps: ops,
	})
}

func (s *site) adminRoles(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	ops := &adminOpsData{Kind: "roles"}
	if s.api != "" && sess != nil {
		var res struct {
			Data []adminRoleRow `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/rbac/roles", nil, &res); err != nil {
			ops.Error = fallbackMsg(msg, "Daftar peran RBAC belum dapat dimuat.")
		} else {
			ops.Roles = res.Data
		}
	}
	s.render(w, http.StatusOK, "admin_ops", page{
		Title: "Peran & Matriks Hak Akses (RBAC)", Description: "Ringkasan peran kanonis Teman Belajar yang terhubung dengan Keycloak SSO.",
		Active: "roles", IsAdmin: true, Example: s.api == "", AdminOps: ops,
	})
}

func adminModuleLabel(module string) string {
	switch strings.ToLower(strings.TrimSpace(module)) {
	case "knowledge", "knowledge_article", "knowledge_articles":
		return "Pengetahuan"
	case "news":
		return "Berita"
	case "announcement", "announcements":
		return "Pengumuman"
	case "faq", "faqs":
		return "FAQ"
	case "training_program", "training_programs":
		return "Pelatihan"
	case "microlearning":
		return "Microlearning"
	case "learning_path", "learning_paths":
		return "Jalur Belajar"
	case "media_collection", "media_collections", "media_gallery":
		return "Galeri Media"
	case "webinar", "webinars":
		return "Webinar"
	case "banner", "banners":
		return "Banner"
	default:
		return module
	}
}

func adminModuleHref(module, id string) string {
	switch strings.ToLower(strings.TrimSpace(module)) {
	case "knowledge", "knowledge_article", "knowledge_articles":
		if strings.TrimSpace(id) != "" {
			return "/admin/knowledge/" + url.PathEscape(id)
		}
		return "/admin/knowledge"
	case "news":
		return "/admin/news"
	case "announcement", "announcements":
		return "/admin/announcements"
	case "faq", "faqs":
		return "/admin/faqs"
	case "training_program", "training_programs":
		return "/admin/training-programs"
	case "microlearning":
		return "/admin/microlearning"
	case "learning_path", "learning_paths":
		return "/admin/learning-paths"
	case "media_collection", "media_collections", "media_gallery":
		return "/admin/media-gallery"
	case "webinar", "webinars":
		return "/admin/webinars"
	case "banner", "banners":
		return "/admin/banners"
	default:
		return "/admin/review-queue"
	}
}

func adminStatusLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "draft":
		return "Draf"
	case "in_review":
		return "Perlu ditinjau"
	case "approved":
		return "Siap terbit"
	case "published":
		return "Terbit"
	case "archived":
		return "Arsip"
	case "confirmed", "enrolled":
		return "Terkonfirmasi"
	case "pending", "applied":
		return "Menunggu"
	case "rejected":
		return "Ditolak"
	case "hidden":
		return "Disembunyikan"
	case "flagged":
		return "Ditandai"
	case "active":
		return "Aktif"
	case "inactive":
		return "Nonaktif"
	case "scheduled":
		return "Terjadwal"
	case "live":
		return "Berlangsung"
	case "completed":
		return "Selesai"
	case "cancelled":
		return "Dibatalkan"
	default:
		return status
	}
}

type adminBreadcrumb struct {
	Group     string
	GroupHref string
	Current   string
}

func adminBreadcrumbInfo(active, title string) adminBreadcrumb {
	switch active {
	case "admin":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Dasbor Eksekutif"}
	case "review-queue":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Antrean Peninjauan (SLA)"}
	case "workflow":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Papan Alur Kerja (Kanban)"}
	case "change-requests":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Permintaan Perubahan"}
	case "notifications":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Pusat Notifikasi Admin"}
	case "search", "admin-search":
		return adminBreadcrumb{Group: "Ringkasan & Tinjauan", GroupHref: "/admin", Current: "Pencarian Global Admin"}
	case "knowledge":
		cur := "Pusat Pengetahuan"
		if strings.TrimSpace(title) != "" && title != cur {
			cur = title
		}
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/knowledge", Current: cur}
	case "knowledge-hierarchy":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/knowledge", Current: "Pohon Topik KMS"}
	case "news":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/news", Current: "Berita"}
	case "announcements":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/announcements", Current: "Pengumuman"}
	case "faqs":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/faqs", Current: "FAQ & Bantuan"}
	case "banners":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/banners", Current: "Banner Beranda"}
	case "taxonomy":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/taxonomy", Current: "Kategori & Tag"}
	case "schedules":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/schedules", Current: "Kalender & Event"}
	case "certificates":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/certificates", Current: "Sertifikat & Verifikasi"}
	case "jp":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/jp", Current: "Target JP Tahunan ASN"}
	case "editor":
		return adminBreadcrumb{Group: "Editorial & Pengetahuan", GroupHref: "/admin/knowledge", Current: "Editor Konten"}
	case "training_programs":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/training-programs", Current: "Pelatihan Penuh"}
	case "enrollments":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/training-programs", Current: "Pendaftaran Peserta"}
	case "course_reviews":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/training-programs", Current: "Moderasi Ulasan"}
	case "microlearning":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/microlearning", Current: "Pembelajaran Singkat"}
	case "learning_paths":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/learning-paths", Current: "Jalur Belajar"}
	case "webinars":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/webinars", Current: "Webinar & Live"}
	case "media_gallery":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/media-gallery", Current: "Galeri Media"}
	case "media":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/media", Current: "Pustaka Media"}
	case "community":
		return adminBreadcrumb{Group: "Pembelajaran & Media", GroupHref: "/admin/community", Current: "Komunitas Belajar"}
	case "statistics":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/statistics", Current: "Statistik & SLA"}
	case "reports":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/reports", Current: "Pusat Pelaporan Eksekutif"}
	case "integration-health":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/integration-health", Current: "Kesehatan Integrasi"}
	case "moodle-events":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/integration-health", Current: "Antrean Peristiwa Moodle"}
	case "audit":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/audit", Current: "Jejak Audit"}
	case "settings":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/settings", Current: "Pengaturan Platform"}
	case "ai-assistant":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/ai-assistant", Current: "Studio & Pembekalan AI"}
	case "roles":
		return adminBreadcrumb{Group: "Tata Kelola & Sistem", GroupHref: "/admin/roles", Current: "Peran & RBAC"}
	default:
		cur := strings.TrimSpace(title)
		if cur == "" {
			cur = "Ruang Kerja Admin"
		}
		return adminBreadcrumb{Group: "Ruang Kerja", GroupHref: "/admin", Current: cur}
	}
}

func (s *site) adminSidebarBadgesAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"forbidden"}`))
		return
	}
	type badgePayload struct {
		ReviewQueue    int `json:"review_queue"`
		SLABreached    int `json:"sla_breached"`
		ChangeRequests int `json:"change_requests"`
		CourseReviews  int `json:"course_reviews"`
	}
	out := badgePayload{}
	if s.api == "" || sess == nil {
		out.ReviewQueue = 3
		out.ChangeRequests = 1
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(3)
	go func() {
		defer wg.Done()
		var res struct {
			KPI struct {
				PendingReview int `json:"pending_review"`
			} `json:"kpi"`
			ReviewQueue []adminReviewRow `json:"review_queue"`
		}
		if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/admin/dashboard/summary", nil, &res); err == nil {
			breached := 0
			for _, row := range res.ReviewQueue {
				if computeEditorialSLA(row.UpdatedAt).State == "breached" {
					breached++
				}
			}
			mu.Lock()
			out.ReviewQueue = res.KPI.PendingReview
			if out.ReviewQueue == 0 && len(res.ReviewQueue) > 0 {
				out.ReviewQueue = len(res.ReviewQueue)
			}
			out.SLABreached = breached
			mu.Unlock()
		}
	}()

	go func() {
		defer wg.Done()
		var res struct {
			Data []struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/admin/content-change-requests?page=1&page_size=50", nil, &res); err == nil {
			pending := 0
			for _, it := range res.Data {
				st := strings.ToLower(strings.TrimSpace(it.Status))
				if st == "pending" || st == "submitted" || st == "open" || st == "in_review" {
					pending++
				}
			}
			mu.Lock()
			out.ChangeRequests = pending
			mu.Unlock()
		}
	}()

	go func() {
		defer wg.Done()
		var res struct {
			Reviews []struct {
				Status string `json:"status"`
			} `json:"reviews"`
			Data []struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/admin/training-programs/reviews?page=1&page_size=50", nil, &res); err == nil {
			pending := 0
			items := res.Reviews
			if len(items) == 0 {
				items = res.Data
			}
			for _, it := range items {
				st := strings.ToLower(strings.TrimSpace(it.Status))
				if st == "pending" || st == "flagged" || st == "in_review" {
					pending++
				}
			}
			mu.Lock()
			out.CourseReviews = pending
			mu.Unlock()
		}
	}()

	wg.Wait()
	_ = json.NewEncoder(w).Encode(out)
}
