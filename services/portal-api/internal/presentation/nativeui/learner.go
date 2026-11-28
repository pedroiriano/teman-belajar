package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type enrolledCourseView struct {
	ID               int     `json:"id"`
	ShortName        string  `json:"short_name"`
	FullName         string  `json:"full_name"`
	Progress         float64 `json:"-"`
	ProgressPtr      *float64 `json:"progress"`
	Completed        bool    `json:"completed"`
	CompletionStatus string  `json:"completion_status"`
	CourseURL        string  `json:"-"`
}

type engagementCard struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	URL        string `json:"url"`
	Reason     string `json:"reason"`
	Bookmarked bool   `json:"bookmarked"`
	ViewCount  int64  `json:"view_count"`
}

type myLearningData struct {
	Courses       []enrolledCourseView
	Certificates  []transcriptCertView
	Wishlist      []engagementCard
	Bookmarks     []engagementCard
	RecentViews   []engagementCard
	MoodleWarning string
}

type dashboardData struct {
	TotalCourses     int
	CompletedCourses int
	TotalCerts       int
	UnreadNotifs     int
	Courses          []enrolledCourseView
	Recommendations  []engagementCard
	MoodleWarning    string
}

type profileData struct {
	DisplayName   string
	Username      string
	Email         string
	Subject       string
	Roles         []string
	MoodleLinked  bool
	MoodleUser    string
	MoodleEmail   string
	MoodleWarning string
	SecurityReady bool
}

type transcriptCertView struct {
	Code               string `json:"code"`
	CourseName         string `json:"course_name"`
	CertificateName    string `json:"certificate_name"`
	TimeCreated        int64  `json:"timecreated"`
	IssuedLabel        string `json:"-"`
	DownloadURL        string `json:"download_url"`
	VerifyURL          string `json:"verify_url"`
	PublicVerification bool   `json:"public_verification"`
	LinkedInAddURL     string `json:"-"`
	LinkedInShareURL   string `json:"-"`
}

func buildLinkedInCertLinks(certName, courseName, issuer, code, publicVerifyURL string, issuedUnix int64) (string, string) {
	title := strings.TrimSpace(courseName)
	if title == "" {
		title = strings.TrimSpace(certName)
	}
	if title == "" {
		title = "Sertifikat Kompetensi Teman Belajar"
	}
	org := strings.TrimSpace(issuer)
	if org == "" {
		org = "Teman Belajar"
	}
	q := url.Values{}
	q.Set("startTask", "CERTIFICATION_NAME")
	q.Set("name", title)
	q.Set("organizationName", org)
	if strings.TrimSpace(code) != "" {
		q.Set("certId", strings.TrimSpace(code))
	}
	if strings.TrimSpace(publicVerifyURL) != "" {
		q.Set("certUrl", strings.TrimSpace(publicVerifyURL))
	}
	if issuedUnix > 0 {
		t := time.Unix(issuedUnix, 0).In(jakartaLoc())
		q.Set("issueYear", strconv.Itoa(t.Year()))
		q.Set("issueMonth", strconv.Itoa(int(t.Month())))
	}
	addURL := "https://www.linkedin.com/profile/add?" + q.Encode()
	shareURL := ""
	if strings.TrimSpace(publicVerifyURL) != "" {
		shareURL = "https://www.linkedin.com/sharing/share-offsite/?url=" + url.QueryEscape(strings.TrimSpace(publicVerifyURL))
	}
	return addURL, shareURL
}

type transcriptCourseView struct {
	CourseID         int     `json:"course_id"`
	CourseName       string  `json:"course_name"`
	Category         string  `json:"category"`
	Completed        bool    `json:"completed"`
	Progress         float64 `json:"progress"`
	FinalGrade       string  `json:"final_grade"`
	CertificateCode  string  `json:"certificate_code"`
	CompletionStatus string  `json:"completion_status"`
}

type transcriptData struct {
	DocumentNumber    string
	Institution       string
	IssuedLabel       string
	TotalCourses      int
	CompletedCourses  int
	InProgressCourses int
	TotalCertificates int
	Courses           []transcriptCourseView
	Certificates      []transcriptCertView
	Warnings          []string
	Unavailable       bool
}

type notifItem struct {
	ID         string `json:"id"`
	EventType  string `json:"event_type"`
	EventLabel string `json:"-"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	DeepLink   string `json:"deep_link"`
	Priority   string `json:"priority"`
	ReadAt     string `json:"read_at"`
	CreatedAt  string `json:"created_at"`
	IsUnread   bool   `json:"-"`
	TargetURL  string `json:"-"`
}

type notifPrefItem struct {
	EventType   string `json:"event_type"`
	Label       string `json:"-"`
	Description string `json:"-"`
	Enabled     bool   `json:"enabled"`
}

type notificationsData struct {
	UnreadCount     int
	ReadCount       int
	TotalCount      int
	ActivePrefCount int
	TotalPrefCount  int
	Items           []notifItem
	Preferences     []notifPrefItem
	Error           string
}

type liveWebinarView struct {
	ID                  int      `json:"id"`
	Title               string   `json:"title"`
	Summary             string   `json:"summary"`
	StartsAt            string   `json:"starts_at"`
	EndsAt              string   `json:"ends_at"`
	Speakers            []string `json:"speakers"`
	SpeakersText        string   `json:"-"`
	ScheduleLabel       string   `json:"-"`
	Capacity            int      `json:"capacity"`
	RegisteredCount     int      `json:"registered_count"`
	RegistrationState   string   `json:"registration_state"`
	Status              string   `json:"status"`
	StatusLabel         string   `json:"-"`
	Registered          bool     `json:"registered"`
	CancellationAllowed bool     `json:"cancellation_allowed"`
	JoinURL             string   `json:"join_url"`
	RecordingURL        string   `json:"recording_url"`
	CoverImageURL       string   `json:"cover_image_url"`
	AttendanceState     string   `json:"attendance_state"`
	AttendanceLabel     string   `json:"-"`
	JPCredits           float64  `json:"jp_credits"`
}

type engagementState struct {
	TargetType        string
	TargetID          string
	Bookmarked        bool
	AverageRating     string
	RatingCount       int
	CurrentUserRating int
}

type prereqWarningView struct {
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type enrollmentStateView struct {
	Enrolled             bool
	Status               string
	StatusLabel          string
	CohortLabel          string
	AppliedAt            string
	DocumentStatus       string
	DocumentFilename     string
	DocumentNotes        string
	SubstanceScore       string
	SubstancePassed      string
	WaitlistPosition     int
	PrerequisitesMet     bool
	PrerequisiteWarning  string
	MissingPrerequisites []prereqWarningView
}

type myReviewView struct {
	HasReview bool
	Rating    int
	Title     string
	Content   string
}

type microProgressView struct {
	ItemID          string  `json:"item_id"`
	ProgressPercent float64 `json:"progress_percent"`
	State           string  `json:"state"`
	StateLabel      string  `json:"-"`
}

func (s *site) loginLink(next string) string {
	safe := safeLocalRedirect(next, "/my-learning")
	if s.auth.Enabled() {
		return "/auth/login?next=" + url.QueryEscape(safe)
	}
	return s.portal + safe
}

func (s *site) renderRequest(w http.ResponseWriter, _ *http.Request, status int, name string, data page) {
	s.render(w, status, name, data)
}

func (s *site) myLearningPage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil {
		s.learnerSpace("/my-learning", "Koleksi Saya", "Pantau kelas aktif Moodle, materi tersimpan (bookmark), progres microlearning, dan sertifikat Anda dalam satu ruang personal.", "Ruang Pembelajar · Terautentikasi SSO", "Perlu Masuk Akun", "Masuk & Buka Koleksi Saya", []string{
			"Melanjutkan kelas pelatihan formal dan aktivitas Moodle dari posisi terakhir.",
			"Mengakses daftar bookmark panduan Pusat Pengetahuan & microlearning.",
			"Memantau progres tahapan Jalur Belajar serta membuka prasyarat berikutnya.",
		})(w, r)
		return
	}
	data := &myLearningData{}
	if s.api != "" {
		var coursesRes struct {
			Data []enrolledCourseView `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/courses", nil, &coursesRes); err != nil {
			if strings.Contains(strings.ToLower(msg), "not mapped") {
				data.MoodleWarning = "Akun Moodle Anda akan tersinkronisasi otomatis saat mendaftar pelatihan formal pertama."
			} else if msg != "" {
				data.MoodleWarning = msg
			} else {
				data.MoodleWarning = "Daftar kelas Moodle sedang tidak dapat dimuat. Data bookmark tetap tersedia."
			}
		} else {
			for _, c := range coursesRes.Data {
				if c.ProgressPtr != nil {
					c.Progress = *c.ProgressPtr
				}
				if s.auth.MoodleURL != "" && c.ID > 0 {
					c.CourseURL = strings.TrimRight(s.auth.MoodleURL, "/") + "/course/view.php?id=" + strconv.Itoa(c.ID)
				}
				data.Courses = append(data.Courses, c)
			}
		}
		var certRes struct {
			Data []transcriptCertView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/certificates", nil, &certRes); err == nil {
			for _, c := range certRes.Data {
				if c.TimeCreated > 0 {
					t := time.Unix(c.TimeCreated, 0).In(time.FixedZone("WIB", 7*60*60))
					c.IssuedLabel = dateLabel(t.Format("2006-01-02"))
				}
				pubVerify := s.portal + "/certificates/verify?code=" + url.QueryEscape(c.Code)
				c.LinkedInAddURL, c.LinkedInShareURL = buildLinkedInCertLinks(c.CertificateName, c.CourseName, "Teman Belajar", c.Code, pubVerify, c.TimeCreated)
				data.Certificates = append(data.Certificates, c)
			}
		}
		var bmRes struct {
			Data []engagementCard `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/bookmarks", nil, &bmRes); err == nil {
			for _, it := range bmRes.Data {
				it.URL = s.nextDestination(it.URL)
				if it.TargetType == "training_program" {
					data.Wishlist = append(data.Wishlist, it)
				} else {
					data.Bookmarks = append(data.Bookmarks, it)
				}
			}
		}
		var rvRes struct {
			Data []engagementCard `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/recent-views", nil, &rvRes); err == nil {
			for _, it := range rvRes.Data {
				it.URL = s.nextDestination(it.URL)
				data.RecentViews = append(data.RecentViews, it)
			}
		}
	}
	s.renderRequest(w, r, http.StatusOK, "my_learning", page{
		Title: "Koleksi Saya", Description: "Kelas aktif Moodle, materi tersimpan, dan riwayat belajar personal Anda.",
		Active: "catalog", Section: "Koleksi Saya", SectionPath: "/my-learning",
		MyLearning: data,
	})
}

func (s *site) learnerDashboardPage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil {
		s.learnerSpace("/dashboard", "Dasbor Pembelajar", "Ringkasan capaian belajar, rekomendasi personal, dan status pelatihan aktif Anda.", "Ruang Pembelajar · Terautentikasi SSO", "Perlu Masuk Akun", "Masuk & Buka Dasbor", []string{
			"Rekap kelas sedang berjalan, kelulusan, dan sertifikat terbit.",
			"Rekomendasi materi yang dipersonalisasi sesuai aktivitas belajar Anda.",
			"Akses cepat ke notifikasi, transkrip, dan webinar terjadwal.",
		})(w, r)
		return
	}
	dash := &dashboardData{}
	if s.api != "" {
		var coursesRes struct {
			Data []enrolledCourseView `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/courses", nil, &coursesRes); err != nil {
			dash.MoodleWarning = msg
		} else {
			dash.TotalCourses = len(coursesRes.Data)
			for _, c := range coursesRes.Data {
				if c.ProgressPtr != nil {
					c.Progress = *c.ProgressPtr
				}
				if c.Completed {
					dash.CompletedCourses++
				}
				if s.auth.MoodleURL != "" && c.ID > 0 {
					c.CourseURL = strings.TrimRight(s.auth.MoodleURL, "/") + "/course/view.php?id=" + strconv.Itoa(c.ID)
				}
				if len(dash.Courses) < 4 {
					dash.Courses = append(dash.Courses, c)
				}
			}
		}
		var certRes struct {
			Data []transcriptCertView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/certificates", nil, &certRes); err == nil {
			dash.TotalCerts = len(certRes.Data)
		}
		var recRes struct {
			Data []engagementCard `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/recommendations?limit=6", nil, &recRes); err == nil {
			for _, it := range recRes.Data {
				it.URL = s.nextDestination(it.URL)
				dash.Recommendations = append(dash.Recommendations, it)
			}
		}
		var notifRes struct {
			UnreadCount int `json:"unread_count"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notifications/summary?audience=portal", nil, &notifRes); err == nil {
			dash.UnreadNotifs = notifRes.UnreadCount
		}
	}
	jpSummary := s.loadLearnerJPSummary(r, sess, time.Now().In(jakartaLoc()).Year())
	s.renderRequest(w, r, http.StatusOK, "learner_dashboard", page{
		Title: "Dasbor Pembelajar", Description: "Ringkasan capaian belajar, kelas aktif, dan rekomendasi personal Anda.",
		Active: "catalog", Section: "Dasbor Pembelajar", SectionPath: "/dashboard",
		Dashboard: dash,
		JPSummary: jpSummary,
	})
}

func filterDisplayRoles(roles []string) []string {
	out := make([]string, 0, len(roles))
	for _, role := range roles {
		r := strings.TrimSpace(role)
		low := strings.ToLower(r)
		if r == "" || low == "offline_access" || low == "uma_authorization" || strings.HasPrefix(low, "default-roles-") {
			continue
		}
		out = append(out, r)
	}
	return out
}

func (s *site) profilePage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil {
		s.learnerSpace("/profile", "Profil & Keamanan Akun", "Kelola informasi profil pembelajar, sesi aktif, serta akses cepat ke transkrip kompetensi.", "Akun & Identitas · Keycloak SSO", "Identitas Terpusat", "Masuk & Buka Profil Akun", []string{
			"Informasi identitas akun yang disinkronkan aman melalui Keycloak SSO.",
			"Status pemetaan akun pembelajaran Moodle LMS.",
			"Akses langsung menuju Transkrip Belajar dan riwayat sertifikat resmi.",
		})(w, r)
		return
	}
	prof := &profileData{
		DisplayName: sess.Name,
		Username:    sess.Username,
		Email:       sess.Email,
		Subject:     sess.Subject,
		Roles:       filterDisplayRoles(sess.Roles),
	}
	if prof.DisplayName == "" {
		prof.DisplayName = prof.Username
	}
	if s.api != "" {
		var meRes struct {
			DisplayName string `json:"display_name"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me", nil, &meRes); err == nil && meRes.DisplayName != "" {
			prof.DisplayName = meRes.DisplayName
		}
		var lmsRes struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
			Email    string `json:"email"`
			Data     *struct {
				ID       int    `json:"id"`
				Username string `json:"username"`
				Email    string `json:"email"`
			} `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me", nil, &lmsRes); err == nil {
			id, uname, email := lmsRes.ID, lmsRes.Username, lmsRes.Email
			if id == 0 && lmsRes.Data != nil {
				id, uname, email = lmsRes.Data.ID, lmsRes.Data.Username, lmsRes.Data.Email
			}
			if id > 0 {
				prof.MoodleLinked = true
				prof.MoodleUser = uname
				prof.MoodleEmail = email
			}
		} else if msg != "" {
			prof.MoodleWarning = msg
		}
		if status, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/account/security", nil, nil); err == nil && status == http.StatusOK {
			prof.SecurityReady = true
		}
	}
	s.renderRequest(w, r, http.StatusOK, "profile", page{
		Title: "Profil & Keamanan Akun", Description: "Informasi akun terfederasi Keycloak dan status koneksi Moodle LMS Anda.",
		Active: "catalog", Section: "Profil Akun", SectionPath: "/profile",
		Profile: prof,
	})
}

func (s *site) transcriptPage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil {
		s.learnerSpace("/profile/transcript", "Transkrip & Sertifikat", "Lihat riwayat kelulusan kursus formal, nilai kompetensi, serta unduh atau cetak sertifikat resmi Anda.", "Kredensial Kompetensi · Moodle LMS", "Terautentikasi SSO", "Masuk & Buka Transkrip", []string{
			"Daftar lengkap kelulusan pelatihan formal dengan status terverifikasi.",
			"Kode sertifikat unik yang langsung terhubung ke layanan Verifikasi Sertifikat.",
			"Ringkasan progres, nilai akhir, dan status kelulusan dari Moodle LMS.",
		})(w, r)
		return
	}
	tr := &transcriptData{}
	if s.api != "" {
		type transcriptPayload struct {
			DocumentNumber string `json:"document_number"`
			IssuedAt       int64  `json:"issued_at"`
			Institution    string `json:"institution"`
			Summary        struct {
				TotalCourses      int `json:"total_courses"`
				CompletedCourses  int `json:"completed_courses"`
				InProgressCourses int `json:"in_progress_courses"`
				TotalCertificates int `json:"total_certificates"`
			} `json:"summary"`
			Courses  []transcriptCourseView `json:"courses"`
			Warnings []string               `json:"warnings"`
		}
		var raw struct {
			transcriptPayload
			Data *transcriptPayload `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/transcript", nil, &raw); err != nil {
			tr.Unavailable = true
		} else {
			res := raw.transcriptPayload
			if raw.Data != nil {
				res = *raw.Data
			}
			tr.DocumentNumber = res.DocumentNumber
			tr.Institution = res.Institution
			if res.IssuedAt > 0 {
				t := time.Unix(res.IssuedAt, 0).In(time.FixedZone("WIB", 7*60*60))
				tr.IssuedLabel = dateLabel(t.Format("2006-01-02"))
			}
			tr.TotalCourses = res.Summary.TotalCourses
			tr.CompletedCourses = res.Summary.CompletedCourses
			tr.InProgressCourses = res.Summary.InProgressCourses
			tr.TotalCertificates = res.Summary.TotalCertificates
			tr.Courses = res.Courses
			tr.Warnings = res.Warnings
		}
		var certRes struct {
			Data []transcriptCertView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/certificates", nil, &certRes); err == nil {
			issuer := firstNonEmpty(tr.Institution, "Teman Belajar")
			for _, c := range certRes.Data {
				if c.TimeCreated > 0 {
					t := time.Unix(c.TimeCreated, 0).In(time.FixedZone("WIB", 7*60*60))
					c.IssuedLabel = dateLabel(t.Format("2006-01-02"))
				}
				pubVerify := s.portal + "/certificates/verify?code=" + url.QueryEscape(c.Code)
				c.LinkedInAddURL, c.LinkedInShareURL = buildLinkedInCertLinks(c.CertificateName, c.CourseName, issuer, c.Code, pubVerify, c.TimeCreated)
				tr.Certificates = append(tr.Certificates, c)
			}
		}
	}
	s.renderRequest(w, r, http.StatusOK, "transcript", page{
		Title: "Transkrip & Sertifikat", Description: "Catatan resmi kelulusan pelatihan formal dan sertifikat kompetensi Anda.",
		Active: "catalog", Section: "Transkrip", SectionPath: "/profile/transcript",
		Transcript: tr,
	})
}

func notifEventLabel(eventType string) string {
	switch eventType {
	case "learning.reminder":
		return "Pengingat jadwal & aktivitas belajar"
	case "learning.course_updated":
		return "Pembaruan materi kursus & pelatihan"
	case "learning.course_completed":
		return "Kelulusan kursus & penerbitan sertifikat"
	case "content.workflow":
		return "Pembaruan alur editorial & peninjauan"
	case "system.notice":
		return "Pemberitahuan resmi sistem"
	default:
		if strings.TrimSpace(eventType) == "" {
			return "Aktivitas sistem"
		}
		return eventType
	}
}

func notifEventDescription(eventType string) string {
	switch eventType {
	case "learning.reminder":
		return "Pengingat jadwal gelombang pelatihan, sesi webinar mendatang, dan tenggat belajar."
	case "learning.course_updated":
		return "Informasi saat materi kursus Moodle, silabus, atau modul microlearning diperbarui."
	case "learning.course_completed":
		return "Konfirmasi penyelesaian pelatihan dan ketersediaan sertifikat kelulusan resmi."
	case "content.workflow":
		return "Pengajuan tinjauan SLA 48 jam, catatan revisi editorial, permintaan perubahan, dan publikasi terjadwal."
	case "system.notice":
		return "Aktivitas keamanan akun, status integrasi, dan pengumuman pemeliharaan layanan."
	default:
		return "Pemberitahuan otomatis untuk kategori aktivitas ini."
	}
}

func (s *site) notificationsPage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil {
		s.learnerSpace("/notifications", "Pusat Notifikasi", "Lihat pemberitahuan pendaftaran gelombang, pengingat webinar, pembaruan jalur belajar, dan preferensi notifikasi.", "Pemberitahuan Personal · Terautentikasi SSO", "Perlu Masuk Akun", "Masuk & Buka Notifikasi", []string{
			"Notifikasi pendaftaran pelatihan dan jadwal gelombang WIB.",
			"Pengingat sesi Webinar & pembaruan status sertifikat terbit.",
			"Pengaturan preferensi notifikasi per jenis aktivitas belajar.",
		})(w, r)
		return
	}
	nd := &notificationsData{}
	if s.api != "" {
		var listRes struct {
			Data        []notifItem `json:"data"`
			UnreadCount int         `json:"unread_count"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notifications?audience=portal&page=1&page_size=50", nil, &listRes); err != nil {
			nd.Error = msg
			if nd.Error == "" {
				nd.Error = "Daftar notifikasi belum dapat dimuat saat ini."
			}
		} else {
			nd.UnreadCount = listRes.UnreadCount
			for _, it := range listRes.Data {
				it.IsUnread = strings.TrimSpace(it.ReadAt) == ""
				it.EventLabel = notifEventLabel(it.EventType)
				it.TargetURL = s.nextDestination(it.DeepLink)
				nd.Items = append(nd.Items, it)
				if !it.IsUnread {
					nd.ReadCount++
				}
			}
			nd.TotalCount = len(nd.Items)
		}
		var prefRes struct {
			Data []notifPrefItem `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notification-preferences?audience=portal", nil, &prefRes); err == nil {
			for _, pr := range prefRes.Data {
				pr.Label = notifEventLabel(pr.EventType)
				pr.Description = notifEventDescription(pr.EventType)
				if pr.Enabled {
					nd.ActivePrefCount++
				}
				nd.Preferences = append(nd.Preferences, pr)
			}
			nd.TotalPrefCount = len(nd.Preferences)
		}
	}
	s.renderRequest(w, r, http.StatusOK, "notifications", page{
		Title: "Pusat Notifikasi", Description: "Pemberitahuan aktivitas belajar dan preferensi notifikasi akun Anda.",
		Active: "catalog", Section: "Notifikasi", SectionPath: "/notifications",
		Notifications: nd,
	})
}

func (s *site) notifMarkRead(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	id := strings.TrimSpace(r.PostFormValue("id"))
	if id != "" {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/me/notifications/"+url.PathEscape(id)+"/read?audience=portal", nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menandai notifikasi telah dibaca."))
		} else {
			s.setFlash(w, "success", "Notifikasi ditandai sudah dibaca.")
		}
	}
	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

func (s *site) notifMarkAllRead(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/me/notifications/read-all?audience=portal", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menandai semua notifikasi."))
	} else {
		s.setFlash(w, "success", "Seluruh notifikasi telah ditandai dibaca.")
	}
	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

func (s *site) notifSavePreference(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	eventType := strings.TrimSpace(r.PostFormValue("event_type"))
	enabled := r.PostFormValue("enabled") == "true"
	if eventType != "" {
		body := map[string]bool{"enabled": enabled}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/notification-preferences/"+url.PathEscape(eventType)+"?audience=portal", body, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan preferensi notifikasi."))
		} else {
			s.setFlash(w, "success", "Preferensi notifikasi berhasil diperbarui.")
		}
	}
	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

func (s *site) notifAudienceFor(r *http.Request, sess *authSession) string {
	aud := strings.TrimSpace(r.URL.Query().Get("audience"))
	if aud == "" {
		aud = strings.TrimSpace(r.FormValue("audience"))
	}
	if aud == "admin" && sess != nil && isAdminRoleList(sess.Roles) {
		return "admin"
	}
	return "portal"
}

func (s *site) notifPreviewAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if sess == nil {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthenticated","unread_count":0,"items":[]}`))
		return
	}
	aud := s.notifAudienceFor(r, sess)
	type previewItem struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		Body       string `json:"body"`
		EventType  string `json:"event_type"`
		EventLabel string `json:"event_label"`
		TargetURL  string `json:"target_url"`
		IsUnread   bool   `json:"is_unread"`
		TimeLabel  string `json:"time_label"`
		Priority   string `json:"priority"`
	}
	resp := struct {
		Audience    string        `json:"audience"`
		UnreadCount int           `json:"unread_count"`
		Items       []previewItem `json:"items"`
	}{
		Audience: aud,
		Items:    []previewItem{},
	}
	if s.api != "" {
		var listRes struct {
			Data        []notifItem `json:"data"`
			UnreadCount int         `json:"unread_count"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notifications?audience="+aud+"&page=1&page_size=6", nil, &listRes); err == nil {
			resp.UnreadCount = listRes.UnreadCount
			for _, it := range listRes.Data {
				target := s.nextDestination(it.DeepLink)
				if aud == "admin" && strings.HasPrefix(it.DeepLink, "/admin") {
					target = it.DeepLink
				}
				resp.Items = append(resp.Items, previewItem{
					ID:         it.ID,
					Title:      it.Title,
					Body:       it.Body,
					EventType:  it.EventType,
					EventLabel: notifEventLabel(it.EventType),
					TargetURL:  target,
					IsUnread:   strings.TrimSpace(it.ReadAt) == "",
					TimeLabel:  timeLabel(it.CreatedAt),
					Priority:   it.Priority,
				})
			}
		}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *site) notifMarkAllReadAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"ok":false,"error":"forbidden"}`))
		return
	}
	aud := s.notifAudienceFor(r, sess)
	if s.api != "" {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/me/notifications/read-all?audience="+aud, nil, nil); err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": fallbackMsg(msg, "Gagal menandai semua notifikasi.")})
			return
		}
	}
	_, _ = w.Write([]byte(`{"ok":true,"unread_count":0}`))
}

func (s *site) notifMarkReadAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"ok":false,"error":"forbidden"}`))
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	aud := s.notifAudienceFor(r, sess)
	if id != "" && s.api != "" {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/me/notifications/"+url.PathEscape(id)+"/read?audience="+aud, nil, nil); err != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": fallbackMsg(msg, "Gagal menandai notifikasi dibaca.")})
			return
		}
	}
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *site) adminNotificationsPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	nd := &notificationsData{}
	if s.api != "" && sess != nil {
		var listRes struct {
			Data        []notifItem `json:"data"`
			UnreadCount int         `json:"unread_count"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notifications?audience=admin&page=1&page_size=50", nil, &listRes); err != nil {
			nd.Error = fallbackMsg(msg, "Daftar notifikasi admin belum dapat dimuat saat ini.")
		} else {
			nd.UnreadCount = listRes.UnreadCount
			for _, it := range listRes.Data {
				it.IsUnread = strings.TrimSpace(it.ReadAt) == ""
				it.EventLabel = notifEventLabel(it.EventType)
				if strings.HasPrefix(it.DeepLink, "/admin") {
					it.TargetURL = it.DeepLink
				} else {
					it.TargetURL = s.nextDestination(it.DeepLink)
				}
				nd.Items = append(nd.Items, it)
				if !it.IsUnread {
					nd.ReadCount++
				}
			}
			nd.TotalCount = len(nd.Items)
		}
		var prefRes struct {
			Data []notifPrefItem `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notification-preferences?audience=admin", nil, &prefRes); err == nil {
			for _, pr := range prefRes.Data {
				pr.Label = notifEventLabel(pr.EventType)
				pr.Description = notifEventDescription(pr.EventType)
				if pr.Enabled {
					nd.ActivePrefCount++
				}
				nd.Preferences = append(nd.Preferences, pr)
			}
			nd.TotalPrefCount = len(nd.Preferences)
		}
	}
	s.render(w, http.StatusOK, "notifications", page{
		Title: "Pusat Notifikasi Admin", Description: "Pemberitahuan antrean peninjauan, perubahan konten, dan status operasional ruang kerja Admin.",
		Active: "notifications", IsAdmin: true, Section: "Pusat Notifikasi Admin", SectionPath: "/admin/notifications",
		Notifications: nd,
	})
}

func (s *site) adminNotifMarkRead(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PostFormValue("id"))
	if id != "" && s.api != "" && sess != nil {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/me/notifications/"+url.PathEscape(id)+"/read?audience=admin", nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menandai notifikasi telah dibaca."))
		} else {
			s.setFlash(w, "success", "Notifikasi ditandai sudah dibaca.")
		}
	}
	http.Redirect(w, r, "/admin/notifications", http.StatusSeeOther)
}

func (s *site) adminNotifMarkAllRead(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	if s.api != "" && sess != nil {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/me/notifications/read-all?audience=admin", nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menandai semua notifikasi."))
		} else {
			s.setFlash(w, "success", "Seluruh notifikasi admin telah ditandai dibaca.")
		}
	}
	http.Redirect(w, r, "/admin/notifications", http.StatusSeeOther)
}

func (s *site) adminNotifSavePreference(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	eventType := strings.TrimSpace(r.PostFormValue("event_type"))
	enabled := r.PostFormValue("enabled") == "true"
	if eventType != "" && s.api != "" && sess != nil {
		body := map[string]bool{"enabled": enabled}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/notification-preferences/"+url.PathEscape(eventType)+"?audience=admin", body, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan preferensi notifikasi admin."))
		} else {
			s.setFlash(w, "success", "Preferensi notifikasi admin berhasil diperbarui.")
		}
	}
	http.Redirect(w, r, "/admin/notifications", http.StatusSeeOther)
}

func (s *site) notifSaveAllPreferences(admin bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sess *authSession
		if admin {
			var ok bool
			sess, ok = s.requireAdminMutation(w, r)
			if !ok {
				return
			}
		} else {
			sess = s.currentSession(r)
			if !s.verifyCSRF(r, sess) {
				http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
				return
			}
		}
		aud := "portal"
		redir := "/notifications"
		if admin {
			aud = "admin"
			redir = "/admin/notifications"
		}
		enabled := r.PostFormValue("enabled") == "true"
		if s.api != "" && sess != nil {
			var prefRes struct {
				Data []notifPrefItem `json:"data"`
			}
			if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/notification-preferences?audience="+aud, nil, &prefRes); err != nil {
				s.setFlash(w, "error", fallbackMsg(msg, "Gagal memuat daftar preferensi notifikasi."))
				http.Redirect(w, r, redir, http.StatusSeeOther)
				return
			}
			failed := 0
			for _, pr := range prefRes.Data {
				if pr.EventType == "" {
					continue
				}
				if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/notification-preferences/"+url.PathEscape(pr.EventType)+"?audience="+aud, map[string]bool{"enabled": enabled}, nil); err != nil {
					failed++
				}
			}
			if failed > 0 {
				s.setFlash(w, "error", "Sebagian preferensi notifikasi gagal diperbarui.")
			} else if enabled {
				s.setFlash(w, "success", "Seluruh kategori notifikasi berhasil diaktifkan.")
			} else {
				s.setFlash(w, "success", "Seluruh kategori notifikasi berhasil dinonaktifkan sementara.")
			}
		}
		http.Redirect(w, r, redir, http.StatusSeeOther)
	}
}

func (s *site) webinarAction(register bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.currentSession(r)
		if !s.verifyCSRF(r, sess) {
			http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
			return
		}
		id := r.PathValue("id")
		if _, err := strconv.Atoi(id); err != nil {
			http.Redirect(w, r, "/webinars", http.StatusSeeOther)
			return
		}
		method := http.MethodPost
		okMsg := "Pendaftaran webinar berhasil dikonfirmasi."
		if !register {
			method = http.MethodDelete
			okMsg = "Pendaftaran webinar telah dibatalkan."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, "/api/v1/webinars/"+id+"/registrations", nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Perubahan pendaftaran webinar belum dapat diproses."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		next := safeLocalRedirect(r.PostFormValue("next"), "/webinars")
		http.Redirect(w, r, next, http.StatusSeeOther)
	}
}

func (s *site) actionBookmark(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	targetType := strings.TrimSpace(r.PostFormValue("target_type"))
	targetID := strings.TrimSpace(r.PostFormValue("target_id"))
	remove := r.PostFormValue("mode") == "remove"
	next := safeLocalRedirect(r.PostFormValue("next"), "/my-learning")
	method := http.MethodPut
	okMsg := "Materi berhasil disimpan ke Koleksi Saya."
	if targetType == "training_program" {
		okMsg = "Pelatihan berhasil ditambahkan ke Wishlist di Koleksi Saya."
	}
	if remove {
		method = http.MethodDelete
		okMsg = "Materi dihapus dari daftar simpanan."
		if targetType == "training_program" {
			okMsg = "Pelatihan dihapus dari Wishlist Anda."
		}
	}
	if targetType != "" && targetID != "" {
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, "/api/v1/me/bookmarks/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui bookmark."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) actionRating(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	targetType := strings.TrimSpace(r.PostFormValue("target_type"))
	targetID := strings.TrimSpace(r.PostFormValue("target_id"))
	mode := strings.TrimSpace(r.PostFormValue("mode"))
	score, _ := strconv.Atoi(r.PostFormValue("rating"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/knowledge")
	if targetType != "" && targetID != "" {
		if mode == "clear" || score == 0 {
			if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/me/ratings/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), nil, nil); err != nil {
				s.setFlash(w, "error", fallbackMsg(msg, "Gagal menghapus penilaian."))
			} else {
				s.setFlash(w, "success", "Penilaian berhasil dihapus.")
			}
		} else if score >= 1 && score <= 5 {
			if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/ratings/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), map[string]int{"rating": score}, nil); err != nil {
				s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan penilaian."))
			} else {
				s.setFlash(w, "success", fmt.Sprintf("Terima kasih! Penilaian %d/5 berhasil disimpan.", score))
			}
		}
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) actionEnroll(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	slug := r.PathValue("slug")
	if !slugPattern.MatchString(slug) {
		http.Redirect(w, r, "/training-programs", http.StatusSeeOther)
		return
	}
	cohortID := strings.TrimSpace(r.PostFormValue("cohort_id"))
	notes := strings.TrimSpace(r.PostFormValue("notes"))
	if cohortID == "" {
		s.setFlash(w, "error", "Pilih gelombang pelatihan terlebih dahulu.")
		http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
		return
	}
	payload := map[string]string{"cohort_id": cohortID, "notes": notes}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/learning/me/training-programs/"+slug+"/enroll", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Pendaftaran pelatihan belum dapat diproses."))
	} else {
		s.setFlash(w, "success", "Pendaftaran gelombang pelatihan Anda telah tercatat.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) actionSubmitReview(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	slug := r.PathValue("slug")
	if !slugPattern.MatchString(slug) {
		http.Redirect(w, r, "/training-programs", http.StatusSeeOther)
		return
	}
	rating, _ := strconv.Atoi(r.PostFormValue("rating"))
	title := strings.TrimSpace(r.PostFormValue("title"))
	body := strings.TrimSpace(r.PostFormValue("content"))
	if rating < 1 || rating > 5 || len([]rune(body)) < 5 {
		s.setFlash(w, "error", "Pilih bintang 1–5 dan tulis ulasan minimal 5 karakter.")
		http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
		return
	}
	payload := map[string]any{"rating": rating, "title": title, "content": body}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/training-programs/"+slug+"/reviews", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Ulasan belum dapat disimpan."))
	} else {
		s.setFlash(w, "success", "Ulasan pelatihan Anda berhasil disimpan.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) actionDeleteReview(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	slug := r.PathValue("slug")
	if !slugPattern.MatchString(slug) {
		http.Redirect(w, r, "/training-programs", http.StatusSeeOther)
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/training-programs/"+slug+"/reviews/my", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menghapus ulasan."))
	} else {
		s.setFlash(w, "success", "Ulasan Anda telah dihapus.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) actionMicroProgress(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/microlearning")
	percent, _ := strconv.ParseFloat(r.PostFormValue("progress_percent"), 64)
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if id != "" {
		payload := map[string]any{"progress_percent": percent, "position_seconds": 0}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/microlearning/"+url.PathEscape(id)+"/progress", payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui progres belajar."))
		} else if percent >= 100 {
			s.setFlash(w, "success", "Materi ditandai selesai (100%).")
		} else {
			s.setFlash(w, "success", fmt.Sprintf("Progres belajar dicatat (%.0f%%).", percent))
		}
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) loadEngagementState(ctx context.Context, sess *authSession, targetType, targetID string) *engagementState {
	if targetID == "" {
		return nil
	}
	st := &engagementState{TargetType: targetType, TargetID: targetID}
	if s.api == "" {
		return st
	}
	var sum struct {
		Average float64 `json:"average"`
		Count   int     `json:"count"`
	}
	if _, _, err := s.fetch(ctx, "/api/v1/ratings/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), &sum); err == nil && sum.Count > 0 {
		st.AverageRating = strings.ReplaceAll(strconv.FormatFloat(sum.Average, 'f', 1, 64), ".", ",")
		st.RatingCount = sum.Count
	}
	if sess != nil {
		var myRating struct {
			CurrentUserRating *int `json:"current_user_rating"`
		}
		if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/me/ratings/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), nil, &myRating); err == nil && myRating.CurrentUserRating != nil {
			st.CurrentUserRating = *myRating.CurrentUserRating
		}
		var bm struct {
			Data []struct {
				TargetType string `json:"target_type"`
				TargetID   string `json:"target_id"`
			} `json:"data"`
		}
		if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/me/bookmarks", nil, &bm); err == nil {
			for _, it := range bm.Data {
				if it.TargetType == targetType && it.TargetID == targetID {
					st.Bookmarked = true
					break
				}
			}
		}
		_, _, _ = s.fetchAuth(ctx, sess, http.MethodPut, "/api/v1/me/recent-views/"+url.PathEscape(targetType)+"/"+url.PathEscape(targetID), nil, nil)
	}
	return st
}

func (s *site) loadBookmarkOnlyState(ctx context.Context, sess *authSession, targetType, targetID string) *engagementState {
	if targetID == "" {
		return nil
	}
	st := &engagementState{TargetType: targetType, TargetID: targetID}
	if s.api == "" || sess == nil {
		return st
	}
	var bm struct {
		Data []struct {
			TargetType string `json:"target_type"`
			TargetID   string `json:"target_id"`
		} `json:"data"`
	}
	if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/me/bookmarks", nil, &bm); err == nil {
		for _, it := range bm.Data {
			if it.TargetType == targetType && it.TargetID == targetID {
				st.Bookmarked = true
				break
			}
		}
	}
	return st
}

func (s *site) loadEnrollmentAndMyReview(ctx context.Context, sess *authSession, slug string) (*enrollmentStateView, *myReviewView) {
	if sess == nil || s.api == "" {
		return nil, nil
	}
	var enroll *enrollmentStateView
	var eRes struct {
		HasApplication       bool                `json:"has_application"`
		Status               string              `json:"status"`
		CohortLabel          string              `json:"cohort_label"`
		AppliedAt            string              `json:"applied_at"`
		PrerequisitesMet     *bool               `json:"prerequisites_met"`
		PrerequisiteWarning  string              `json:"prerequisite_warning"`
		MissingPrerequisites []prereqWarningView `json:"missing_prerequisites"`
		Enrollment           *struct {
			Status           string   `json:"status"`
			CohortLabel      string   `json:"cohort_label"`
			AppliedAt        string   `json:"applied_at"`
			DocumentStatus   string   `json:"document_status"`
			DocumentFilename string   `json:"document_filename"`
			DocumentNotes    string   `json:"document_notes"`
			SubstanceScore   *float64 `json:"substance_score"`
			SubstancePassed  *bool    `json:"substance_passed"`
			WaitlistPosition *int     `json:"waitlist_position"`
		} `json:"enrollment"`
	}
	if status, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/learning/me/training-programs/"+slug+"/enrollment-status", nil, &eRes); err == nil && status == http.StatusOK {
		stVal := eRes.Status
		cohortLbl := eRes.CohortLabel
		appliedAt := eRes.AppliedAt
		var docStatus, docFile, docNotes, substScore, substPassed string
		var wlPos int
		if eRes.Enrollment != nil {
			if stVal == "" {
				stVal = eRes.Enrollment.Status
				cohortLbl = eRes.Enrollment.CohortLabel
				appliedAt = eRes.Enrollment.AppliedAt
			}
			docStatus = eRes.Enrollment.DocumentStatus
			docFile = eRes.Enrollment.DocumentFilename
			docNotes = eRes.Enrollment.DocumentNotes
			if eRes.Enrollment.SubstanceScore != nil {
				substScore = fmt.Sprintf("%.1f", *eRes.Enrollment.SubstanceScore)
			}
			if eRes.Enrollment.SubstancePassed != nil {
				if *eRes.Enrollment.SubstancePassed {
					substPassed = "Lulus"
				} else {
					substPassed = "Belum Lulus" // #nosec G101 -- Indonesian UI status label, not a credential
				}
			}
			if eRes.Enrollment.WaitlistPosition != nil {
				wlPos = *eRes.Enrollment.WaitlistPosition
			}
		}
		prereqsMet := true
		if eRes.PrerequisitesMet != nil {
			prereqsMet = *eRes.PrerequisitesMet
		}
		if stVal != "" || !prereqsMet || len(eRes.MissingPrerequisites) > 0 {
			enroll = &enrollmentStateView{
				Enrolled:             stVal != "",
				Status:               stVal,
				StatusLabel:          enrollmentStatusLabel(stVal),
				CohortLabel:          cohortLbl,
				AppliedAt:            dateLabel(appliedAt),
				DocumentStatus:       docStatus,
				DocumentFilename:     docFile,
				DocumentNotes:        docNotes,
				SubstanceScore:       substScore,
				SubstancePassed:      substPassed,
				WaitlistPosition:     wlPos,
				PrerequisitesMet:     prereqsMet,
				PrerequisiteWarning:  firstNonEmpty(eRes.PrerequisiteWarning, "Belum Memenuhi Syarat"),
				MissingPrerequisites: eRes.MissingPrerequisites,
			}
		}
	}
	var rev *myReviewView
	var rRes struct {
		Rating  int    `json:"rating"`
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if status, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/training-programs/"+slug+"/reviews/my", nil, &rRes); err == nil && status == http.StatusOK && rRes.Rating > 0 {
		rev = &myReviewView{HasReview: true, Rating: rRes.Rating, Title: rRes.Title, Content: rRes.Content}
	}
	return enroll, rev
}

func (s *site) loadMicroProgress(ctx context.Context, sess *authSession, itemID string) *microProgressView {
	if sess == nil || s.api == "" || itemID == "" {
		return nil
	}
	var mp microProgressView
	if status, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/me/microlearning/"+url.PathEscape(itemID)+"/progress", nil, &mp); err == nil && status == http.StatusOK {
		mp.ItemID = itemID
		if mp.ProgressPercent >= 100 || mp.State == "completed" {
			mp.StateLabel = "Selesai dipelajari"
		} else if mp.ProgressPercent > 0 {
			mp.StateLabel = fmt.Sprintf("Sedang dipelajari (%.0f%%)", mp.ProgressPercent)
		} else {
			mp.StateLabel = "Belum dimulai"
		}
		return &mp
	}
	return &microProgressView{ItemID: itemID, StateLabel: "Belum dimulai"}
}

func enrollmentStatusLabel(status string) string {
	switch status {
	case "confirmed", "enrolled":
		return "Terdaftar aktif"
	case "pending", "applied":
		return "Menunggu verifikasi"
	case "document_review":
		return "Verifikasi berkas"
	case "substance_test":
		return "Tahap tes substansi"
	case "waitlisted":
		return "Antrean Waiting List"
	case "completed":
		return "Lulus / Selesai"
	case "rejected":
		return "Pendaftaran ditolak"
	case "cancelled":
		return "Dibatalkan"
	default:
		return status
	}
}

func fallbackMsg(msg, def string) string {
	if strings.TrimSpace(msg) != "" {
		return msg
	}
	return def
}
