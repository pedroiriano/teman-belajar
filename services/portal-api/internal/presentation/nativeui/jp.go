package nativeui

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type jpPolicyView struct {
	Year                 int     `json:"jp_year"`
	PNSTargetJP          float64 `json:"pns_target_jp"`
	PPPKTargetJP         float64 `json:"pppk_target_jp"`
	PPPKMode             string  `json:"pppk_mode"`
	NonASNTargetJP       float64 `json:"non_asn_target_jp"`
	SelfLearningCapJP    float64 `json:"self_learning_cap_jp"`
	KMSContributionCapJP float64 `json:"kms_contribution_cap_jp"`
	KMSArticleJP         float64 `json:"kms_article_jp"`
	ClaimDeadlineAt      string  `json:"claim_deadline_at"`
	IsLocked             bool    `json:"is_locked"`
}

type jpProfileView struct {
	UserSubject       string   `json:"user_subject"`
	DisplayName       string   `json:"display_name"`
	Username          string   `json:"username"`
	Email             string   `json:"email"`
	ASNCategory       string   `json:"asn_category"`
	NIPMasked         string   `json:"nip_masked"`
	OPDCode           string   `json:"opd_code"`
	OPDName           string   `json:"opd_name"`
	JobTitle          string   `json:"job_title"`
	ExemptionStatus   string   `json:"exemption_status"`
	ExemptionReason   string   `json:"exemption_reason"`
	CustomTargetJP    *float64 `json:"custom_target_jp"`
	ProfileVerifiedAt string   `json:"profile_verified_at"`
}

type jpSourceBreakdownView struct {
	SourceType string  `json:"source_type"`
	Label      string  `json:"label"`
	RawJP      float64 `json:"raw_jp"`
	CreditedJP float64 `json:"credited_jp"`
	Count      int     `json:"count"`
	CapJP      float64 `json:"cap_jp"`
}

type jpRecommendationView struct {
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Summary   string  `json:"summary"`
	JPCredits float64 `json:"jp_credits"`
	Href      string  `json:"href"`
}

type jpLedgerRowView struct {
	ID              string  `json:"id"`
	Year            int     `json:"jp_year"`
	SourceType      string  `json:"source_type"`
	SourceLabel     string  `json:"-"`
	Title           string  `json:"title"`
	Organizer       string  `json:"organizer"`
	Channel         string  `json:"channel"`
	RawJP           float64 `json:"raw_jp"`
	CreditedJP      float64 `json:"credited_jp"`
	CapNote         string  `json:"cap_note"`
	Status          string  `json:"status"`
	CertificateCode string  `json:"certificate_code"`
	CompletedAt     string  `json:"completed_at"`
}

type jpClaimRowView struct {
	ID                string   `json:"id"`
	UserSubject       string   `json:"user_subject"`
	DisplayName       string   `json:"display_name"`
	OPDName           string   `json:"opd_name"`
	Year              int      `json:"jp_year"`
	Title             string   `json:"title"`
	Organizer         string   `json:"organizer"`
	Channel           string   `json:"channel"`
	ActivityType      string   `json:"activity_type"`
	CompletedAt       string   `json:"completed_at"`
	RequestedJP       float64  `json:"requested_jp"`
	ApprovedJP        *float64 `json:"approved_jp"`
	CertificateNumber string   `json:"certificate_number"`
	EvidenceURL       string   `json:"evidence_url"`
	Notes             string   `json:"notes"`
	Status            string   `json:"status"`
	StatusLabel       string   `json:"-"`
	ReviewNote        string   `json:"review_note"`
	CreatedAt         string   `json:"created_at"`
}

type jpSummaryView struct {
	Year               int                     `json:"jp_year"`
	Profile            jpProfileView           `json:"profile"`
	Policy             jpPolicyView            `json:"policy"`
	TargetJP           float64                 `json:"target_jp"`
	VerifiedJP         float64                 `json:"verified_jp"`
	PendingJP          float64                 `json:"pending_jp"`
	RemainingJP        float64                 `json:"remaining_jp"`
	ProgressPercent    float64                 `json:"progress_percent"`
	ComplianceStatus   string                  `json:"compliance_status"`
	ComplianceLabel    string                  `json:"compliance_label"`
	KlasikalJP         float64                 `json:"klasikal_jp"`
	NonklasikalJP      float64                 `json:"nonklasikal_jp"`
	SelfLearningUsedJP float64                 `json:"self_learning_used_jp"`
	SelfLearningCapJP  float64                 `json:"self_learning_cap_jp"`
	KMSUsedJP          float64                 `json:"kms_used_jp"`
	KMSCapJP           float64                 `json:"kms_cap_jp"`
	Breakdown          []jpSourceBreakdownView `json:"breakdown"`
	Recommendations    []jpRecommendationView  `json:"recommendations"`
	Tone               string                  `json:"-"`
}

type jpProfilePageData struct {
	Year    int
	Years   []int
	Summary jpSummaryView
	Ledger  []jpLedgerRowView
	Claims  []jpClaimRowView
	Error   string
}

type adminJPOPDRow struct {
	OPDCode        string  `json:"opd_code"`
	OPDName        string  `json:"opd_name"`
	TotalLearners  int     `json:"total_learners"`
	MetCount       int     `json:"met_count"`
	OnTrackCount   int     `json:"on_track_count"`
	AtRiskCount    int     `json:"at_risk_count"`
	UnmetCount     int     `json:"unmet_count"`
	ExemptCount    int     `json:"exempt_count"`
	AverageJP      float64 `json:"average_jp"`
	ComplianceRate float64 `json:"compliance_rate"`
}

type adminJPLearnerRow struct {
	Profile          jpProfileView `json:"profile"`
	TargetJP         float64       `json:"target_jp"`
	VerifiedJP       float64       `json:"verified_jp"`
	PendingJP        float64       `json:"pending_jp"`
	RemainingJP      float64       `json:"remaining_jp"`
	ProgressPercent  float64       `json:"progress_percent"`
	ComplianceStatus string        `json:"compliance_status"`
	ComplianceLabel  string        `json:"compliance_label"`
	Tone                string        `json:"-"`
	CustomTargetJPInput string        `json:"-"`
	EntriesCount        int           `json:"entries_count"`
}

type adminJPOverviewView struct {
	Year            int                     `json:"jp_year"`
	Policy          jpPolicyView            `json:"policy"`
	TotalLearners   int                     `json:"total_learners"`
	ObligatedCount  int                     `json:"obligated_count"`
	MetCount        int                     `json:"met_count"`
	AtRiskCount     int                     `json:"at_risk_count"`
	UnmetCount      int                     `json:"unmet_count"`
	PendingClaims   int                     `json:"pending_claims"`
	AverageJP       float64                 `json:"average_jp"`
	ComplianceRate  float64                 `json:"compliance_rate"`
	KlasikalJP      float64                 `json:"klasikal_jp"`
	NonklasikalJP   float64                 `json:"nonklasikal_jp"`
	OPDBreakdown    []adminJPOPDRow         `json:"opd_breakdown"`
	SourceBreakdown []jpSourceBreakdownView `json:"source_breakdown"`
}

type adminJPPageData struct {
	Year           int
	Years          []int
	FilterOPD      string
	FilterCategory string
	FilterStatus   string
	Overview       adminJPOverviewView
	Learners       []adminJPLearnerRow
	Claims         []jpClaimRowView
	Policy         jpPolicyView
	DeadlineDate   string
	Error          string
}

func jpStatusTone(st string) string {
	switch st {
	case "met", "approved":
		return "ok"
	case "at_risk", "submitted":
		return "warning"
	case "unmet", "rejected":
		return "breached"
	default:
		return "ok"
	}
}

func jpSourceLabelUI(src string) string {
	switch src {
	case "moodle_course":
		return "Kursus Moodle"
	case "training_program":
		return "Pelatihan Penuh"
	case "webinar":
		return "Webinar & Live"
	case "learning_path":
		return "Jalur Belajar"
	case "microlearning":
		return "Microlearning"
	case "kms_article":
		return "Kontribusi KMS"
	case "external_claim":
		return "Klaim Eksternal"
	default:
		return src
	}
}

func jpClaimStatusLabelUI(st string) string {
	switch st {
	case "approved":
		return "Disetujui"
	case "rejected":
		return "Ditolak"
	default:
		return "Menunggu Verifikasi"
	}
}

func jpASNCategoryLabel(cat string) string {
	switch strings.ToLower(strings.TrimSpace(cat)) {
	case "pppk":
		return "PPPK"
	case "non_asn":
		return "Non-ASN / Umum"
	default:
		return "PNS"
	}
}

func jpFmt(v float64) string {
	if v == float64(int(v)) {
		return strconv.Itoa(int(v))
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func normalizeJPYearParam(raw string) int {
	nowY := time.Now().In(jakartaLoc()).Year()
	y, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || y < nowY-2 || y > nowY+1 {
		return nowY
	}
	return y
}

func jpYearOptions(cur int) []int {
	nowY := time.Now().In(jakartaLoc()).Year()
	return []int{nowY, nowY - 1}
}

func (s *site) loadLearnerJPSummary(r *http.Request, sess *authSession, year int) *jpSummaryView {
	if s.api == "" || sess == nil {
		return nil
	}
	var res struct {
		Data jpSummaryView `json:"data"`
	}
	if status, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/me/jp/summary?year=%d", year), nil, &res); err == nil && status == http.StatusOK {
		res.Data.Tone = jpStatusTone(res.Data.ComplianceStatus)
		return &res.Data
	}
	return nil
}

func (s *site) jpProfilePage(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if sess == nil && s.auth.Enabled() {
		s.learnerSpace("/profile/jp", "Target & Rekap JP Tahunan ASN", "Pantau capaian minimal 20 JP PNS / 24 JP PPPK per tahun kalender, kelola profil OPD, dan ajukan klaim sertifikat eksternal.", "Pengembangan Kompetensi ASN · UU 20/2023", "Perlu Masuk Akun", "Masuk & Buka Rekap JP", []string{
			"Akumulasi otomatis dari Pelatihan Moodle, Webinar, Microlearning, dan Kontribusi KMS.",
			"Pengajuan klaim sertifikat pelatihan eksternal (LAN, BPSDM, BSSN, dll) terverifikasi.",
			"Ekspor CSV & Cetak PDF Rekap JP Tahunan siap dukung SIASN / Bangkom.",
		})(w, r)
		return
	}
	year := normalizeJPYearParam(r.URL.Query().Get("year"))
	data := &jpProfilePageData{
		Year:  year,
		Years: jpYearOptions(year),
	}
	if s.api == "" || sess == nil {
		data.Summary = jpSummaryView{
			Year: year, TargetJP: 20, VerifiedJP: 12, PendingJP: 4, RemainingJP: 8, ProgressPercent: 60,
			ComplianceStatus: "on_track", ComplianceLabel: "Sesuai Laju", Tone: "ok",
			KlasikalJP: 8, NonklasikalJP: 4, SelfLearningUsedJP: 2, SelfLearningCapJP: 4, KMSUsedJP: 2, KMSCapJP: 6,
			Profile: jpProfileView{DisplayName: "Peserta Contoh ASN", ASNCategory: "pns", OPDCode: "DISKOMINFO", OPDName: "Dinas Komunikasi dan Informatika", JobTitle: "Pranata Komputer", ExemptionStatus: "active"},
			Recommendations: []jpRecommendationView{
				{Kind: "Pelatihan Penuh", Title: "Manajemen Pengetahuan Instansi Pemerintah", Summary: "Kurikulum kompetensi berbasis PerBRIN 2/2024.", JPCredits: 8, Href: "/training-programs"},
			},
		}
		data.Ledger = []jpLedgerRowView{
			{ID: "demo-1", Year: year, SourceType: "moodle_course", SourceLabel: "Kursus Moodle", Title: "Arsitektur SPBE Dasar", Organizer: "Teman Belajar · Moodle LMS", Channel: "klasikal", RawJP: 8, CreditedJP: 8, Status: "verified", CompletedAt: "2026-10-15T08:00:00Z"},
		}
	} else {
		var sumRes struct {
			Data jpSummaryView `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/me/jp/summary?year=%d", year), nil, &sumRes); err != nil {
			data.Error = fallbackMsg(msg, "Ringkasan JP tahunan belum dapat dimuat.")
		} else {
			sumRes.Data.Tone = jpStatusTone(sumRes.Data.ComplianceStatus)
			data.Summary = sumRes.Data
		}
		var ledRes struct {
			Data []jpLedgerRowView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/me/jp/ledger?year=%d", year), nil, &ledRes); err == nil {
			for i := range ledRes.Data {
				ledRes.Data[i].SourceLabel = jpSourceLabelUI(ledRes.Data[i].SourceType)
			}
			data.Ledger = ledRes.Data
		}
		var clRes struct {
			Data []jpClaimRowView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/me/jp/claims?year=%d", year), nil, &clRes); err == nil {
			for i := range clRes.Data {
				clRes.Data[i].StatusLabel = jpClaimStatusLabelUI(clRes.Data[i].Status)
			}
			data.Claims = clRes.Data
		}
	}

	s.render(w, http.StatusOK, "jp_profile", page{
		Title:       "Target & Rekap JP Tahunan ASN",
		Description: "Pantau pemenuhan target JP tahunan (PNS 20 JP / PPPK 24 JP), buku besar capaian terverifikasi, dan pengajuan klaim sertifikat eksternal.",
		Active:      "catalog",
		Section:     "JP Tahunan ASN",
		SectionPath: "/profile/jp",
		Example:     s.api == "",
		JPProfile:   data,
	})
}

func (s *site) jpLearnerSync(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	year := normalizeJPYearParam(r.PostFormValue("year"))
	if s.api != "" && sess != nil {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, fmt.Sprintf("/api/v1/me/jp/sync?year=%d", year), nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyinkronkan capaian JP terbaru."))
		} else {
			s.setFlash(w, "success", "Capaian JP terbaru dari Moodle, Webinar, Microlearning, dan KMS berhasil disinkronkan.")
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/profile/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) jpLearnerProfileSave(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	year := normalizeJPYearParam(r.PostFormValue("year"))
	payload := map[string]any{
		"asn_category": strings.TrimSpace(r.PostFormValue("asn_category")),
		"opd_code":     strings.TrimSpace(r.PostFormValue("opd_code")),
		"opd_name":     strings.TrimSpace(r.PostFormValue("opd_name")),
		"job_title":    strings.TrimSpace(r.PostFormValue("job_title")),
		"nip_masked":   strings.TrimSpace(r.PostFormValue("nip_masked")),
	}
	if s.api != "" && sess != nil {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/jp/profile", payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui profil kepegawaian JP."))
		} else {
			s.setFlash(w, "success", "Profil kategori ASN & OPD berhasil diperbarui.")
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/profile/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) jpLearnerClaimSubmit(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	year := normalizeJPYearParam(r.PostFormValue("year"))
	reqJP, _ := strconv.ParseFloat(strings.TrimSpace(r.PostFormValue("requested_jp")), 64)
	payload := map[string]any{
		"title":              strings.TrimSpace(r.PostFormValue("title")),
		"organizer":          strings.TrimSpace(r.PostFormValue("organizer")),
		"channel":            strings.TrimSpace(r.PostFormValue("channel")),
		"activity_type":      strings.TrimSpace(r.PostFormValue("activity_type")),
		"completed_at":       strings.TrimSpace(r.PostFormValue("completed_at")),
		"requested_jp":       reqJP,
		"certificate_number": strings.TrimSpace(r.PostFormValue("certificate_number")),
		"evidence_url":       strings.TrimSpace(r.PostFormValue("evidence_url")),
		"notes":              strings.TrimSpace(r.PostFormValue("notes")),
	}
	if s.api != "" && sess != nil {
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/me/jp/claims", payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengajukan klaim sertifikat eksternal. Pastikan judul, penyelenggara, tanggal selesai, dan angka JP terisi benar."))
		} else {
			s.setFlash(w, "success", "Klaim sertifikat JP eksternal berhasil dikirim dan menunggu verifikasi Admin/BKPSDM.")
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/profile/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) jpLearnerExportCSV(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && sess == nil {
		http.Redirect(w, r, "/auth/login?next=%2Fprofile%2Fjp", http.StatusFound)
		return
	}
	year := normalizeJPYearParam(r.URL.Query().Get("year"))
	if s.api == "" || sess == nil {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rekap-jp-%d.csv"`, year))
		_, _ = w.Write([]byte("Tahun,Sumber,Judul Kegiatan,Penyelenggara,Jalur,JP Mentah,JP Diakui,Status\n"))
		return
	}
	s.proxyCSVDownload(w, r, sess, fmt.Sprintf("/api/v1/me/jp/export?year=%d", year), fmt.Sprintf("rekap-jp-%d.csv", year))
}

// --- Admin JP Compliance Console (/admin/jp) ---

func (s *site) adminJPPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	q := r.URL.Query()
	year := normalizeJPYearParam(q.Get("year"))
	fOPD := strings.TrimSpace(q.Get("opd_code"))
	fCat := strings.TrimSpace(q.Get("category"))
	fStat := strings.TrimSpace(q.Get("status"))

	data := &adminJPPageData{
		Year:           year,
		Years:          jpYearOptions(year),
		FilterOPD:      fOPD,
		FilterCategory: fCat,
		FilterStatus:   fStat,
		Policy: jpPolicyView{
			Year: year, PNSTargetJP: 20, PPPKTargetJP: 24, PPPKMode: "target",
			SelfLearningCapJP: 4, KMSContributionCapJP: 6, KMSArticleJP: 2,
		},
		DeadlineDate: fmt.Sprintf("%d-01-15", year+1),
	}

	if s.api == "" || sess == nil {
		data.Overview = adminJPOverviewView{
			Year: year, TotalLearners: 2, ObligatedCount: 2, MetCount: 1, AtRiskCount: 1, PendingClaims: 1, AverageJP: 15, ComplianceRate: 50,
			KlasikalJP: 20, NonklasikalJP: 10,
			OPDBreakdown: []adminJPOPDRow{
				{OPDCode: "DISKOMINFO", OPDName: "Dinas Komunikasi dan Informatika", TotalLearners: 2, MetCount: 1, AtRiskCount: 1, AverageJP: 15, ComplianceRate: 50},
			},
		}
		data.Learners = []adminJPLearnerRow{
			{Profile: jpProfileView{UserSubject: "sub-1", DisplayName: "Contoh ASN 1", ASNCategory: "pns", OPDCode: "DISKOMINFO", OPDName: "Dinas Komunikasi dan Informatika", ExemptionStatus: "active"}, TargetJP: 20, VerifiedJP: 20, ProgressPercent: 100, ComplianceStatus: "met", ComplianceLabel: "Terpenuhi", Tone: "ok", EntriesCount: 3},
		}
		data.Claims = []jpClaimRowView{
			{ID: "cl-demo-1", DisplayName: "Contoh ASN 1", OPDName: "Dinas Komunikasi dan Informatika", Year: year, Title: "Pelatihan Keamanan Siber BSSN", Organizer: "BSSN", Channel: "nonklasikal", RequestedJP: 6, CertificateNumber: "BSSN-2026-001", Status: "submitted", StatusLabel: "Menunggu Verifikasi", CompletedAt: "2026-10-20T00:00:00Z"},
		}
	} else {
		vals := url.Values{"year": {strconv.Itoa(year)}}
		if fOPD != "" {
			vals.Set("opd_code", fOPD)
		}
		if fCat != "" {
			vals.Set("category", fCat)
		}
		if fStat != "" {
			vals.Set("status", fStat)
		}
		var lrRes struct {
			Data     []adminJPLearnerRow `json:"data"`
			Overview adminJPOverviewView `json:"overview"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/jp/learners?"+vals.Encode(), nil, &lrRes); err != nil {
			data.Error = fallbackMsg(msg, "Data kepatuhan JP ASN belum dapat dimuat.")
		} else {
			data.Overview = lrRes.Overview
			data.Policy = lrRes.Overview.Policy
			if len(data.Policy.ClaimDeadlineAt) >= 10 {
				data.DeadlineDate = data.Policy.ClaimDeadlineAt[:10]
			}
			for i := range lrRes.Data {
				lrRes.Data[i].Tone = jpStatusTone(lrRes.Data[i].ComplianceStatus)
				if lrRes.Data[i].Profile.CustomTargetJP != nil {
					lrRes.Data[i].CustomTargetJPInput = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", *lrRes.Data[i].Profile.CustomTargetJP), "0"), ".")
				}
			}
			data.Learners = lrRes.Data
		}
		var clRes struct {
			Data []jpClaimRowView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/jp/claims?year=%d", year), nil, &clRes); err == nil {
			for i := range clRes.Data {
				clRes.Data[i].StatusLabel = jpClaimStatusLabelUI(clRes.Data[i].Status)
			}
			data.Claims = clRes.Data
		}
	}

	s.render(w, http.StatusOK, "admin_jp", page{
		Title:       "Target & Kepatuhan JP Tahunan ASN",
		Description: "Pemantauan kepatuhan minimal 20 JP PNS / 24 JP PPPK per OPD, verifikasi klaim sertifikat eksternal, pengelolaan profil ASN, dan kebijakan JP tahunan.",
		Active:      "jp",
		IsAdmin:     true,
		Example:     s.api == "",
		AdminJP:     data,
	})
}

func (s *site) adminJPClaimReview(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	year := normalizeJPYearParam(r.PostFormValue("year"))
	dec := strings.TrimSpace(r.PostFormValue("decision"))
	note := strings.TrimSpace(r.PostFormValue("review_note"))
	payload := map[string]any{
		"decision":    dec,
		"review_note": note,
	}
	if rawJP := strings.TrimSpace(r.PostFormValue("approved_jp")); rawJP != "" {
		if v, err := strconv.ParseFloat(rawJP, 64); err == nil && v > 0 {
			payload["approved_jp"] = v
		}
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/jp/claims/"+url.PathEscape(id)+"/review", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memproses keputusan klaim JP eksternal."))
	} else if dec == "approved" {
		s.setFlash(w, "success", "Klaim JP eksternal disetujui dan langsung dikreditkan ke Buku Besar JP pegawai.")
	} else {
		s.setFlash(w, "success", "Klaim JP eksternal ditolak dan catatan perbaikan telah dikirim ke pegawai.")
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) adminJPProfileUpdate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	sub := strings.TrimSpace(r.PathValue("userSubject"))
	year := normalizeJPYearParam(r.PostFormValue("year"))
	payload := map[string]any{
		"display_name":     strings.TrimSpace(r.PostFormValue("display_name")),
		"asn_category":     strings.TrimSpace(r.PostFormValue("asn_category")),
		"opd_code":         strings.TrimSpace(r.PostFormValue("opd_code")),
		"opd_name":         strings.TrimSpace(r.PostFormValue("opd_name")),
		"job_title":        strings.TrimSpace(r.PostFormValue("job_title")),
		"exemption_status": strings.TrimSpace(r.PostFormValue("exemption_status")),
		"exemption_reason": strings.TrimSpace(r.PostFormValue("exemption_reason")),
		"verify":           r.PostFormValue("verify") == "true",
	}
	if rawCustom := strings.TrimSpace(r.PostFormValue("custom_target_jp")); rawCustom != "" {
		if v, err := strconv.ParseFloat(rawCustom, 64); err == nil && v >= 0 {
			payload["custom_target_jp"] = v
		}
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/jp/profiles/"+url.PathEscape(sub), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui profil JP ASN."))
	} else {
		s.setFlash(w, "success", "Profil kompetensi & target JP ASN berhasil diperbarui.")
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) adminJPPolicySave(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	year := normalizeJPYearParam(r.PathValue("year"))
	parseF := func(name string, def float64) float64 {
		v, err := strconv.ParseFloat(strings.TrimSpace(r.PostFormValue(name)), 64)
		if err != nil || v < 0 {
			return def
		}
		return v
	}
	payload := map[string]any{
		"pns_target_jp":           parseF("pns_target_jp", 20),
		"pppk_target_jp":          parseF("pppk_target_jp", 24),
		"pppk_mode":               firstNonEmpty(strings.TrimSpace(r.PostFormValue("pppk_mode")), "target"),
		"non_asn_target_jp":       parseF("non_asn_target_jp", 0),
		"self_learning_cap_jp":    parseF("self_learning_cap_jp", 4),
		"kms_contribution_cap_jp": parseF("kms_contribution_cap_jp", 6),
		"kms_article_jp":          parseF("kms_article_jp", 2),
		"claim_deadline_at":       strings.TrimSpace(r.PostFormValue("claim_deadline_at")),
		"is_locked":               r.PostFormValue("is_locked") == "true",
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, fmt.Sprintf("/api/v1/admin/jp/policies/%d", year), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan kebijakan JP tahunan."))
	} else {
		s.setFlash(w, "success", fmt.Sprintf("Kebijakan Target & Plafon JP Tahun %d berhasil disimpan.", year))
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) adminJPLedgerRevoke(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		id = strings.TrimSpace(r.PostFormValue("entry_id"))
	}
	year := normalizeJPYearParam(r.PostFormValue("year"))
	reason := strings.TrimSpace(r.PostFormValue("reason"))
	if id == "" || len(reason) < 4 {
		s.setFlash(w, "error", "ID entri Buku Besar JP dan alasan pencabutan (minimal 4 karakter) wajib diisi.")
		http.Redirect(w, r, fmt.Sprintf("/admin/jp?year=%d", year), http.StatusSeeOther)
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/jp/ledger/"+url.PathEscape(id)+"/revoke", map[string]string{"reason": reason}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mencabut entri Buku Besar JP."))
	} else {
		s.setFlash(w, "success", "Entri Buku Besar JP berhasil dicabut dan terekam pada Jejak Audit.")
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/jp?year=%d", year), http.StatusSeeOther)
}

func (s *site) adminJPExportCSV(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	year := normalizeJPYearParam(r.URL.Query().Get("year"))
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	if scope != "opd" {
		scope = "learners"
	}
	if s.api == "" || sess == nil {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="laporan-jp-%s-%d.csv"`, scope, year))
		_, _ = w.Write([]byte("Tahun,Nama,Target JP,JP Terverifikasi,Status\n"))
		return
	}
	s.proxyCSVDownload(w, r, sess, fmt.Sprintf("/api/v1/admin/jp/export?year=%d&scope=%s", year, url.QueryEscape(scope)), fmt.Sprintf("laporan-jp-%s-%d.csv", scope, year))
}

func (s *site) proxyCSVDownload(w http.ResponseWriter, r *http.Request, sess *authSession, apiPath, filename string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.api+apiPath, nil) // #nosec G704 -- fixed internal s.api origin
	if err != nil {
		http.Error(w, "Gagal menyiapkan unduhan CSV.", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	resp, err := s.client.Do(req) // #nosec G704 -- fixed internal s.api origin
	if err != nil {
		http.Error(w, "Layanan ekspor JP belum dapat dijangkau.", http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		http.Error(w, "Ekspor CSV JP ditolak atau tidak tersedia.", resp.StatusCode)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 10<<20))
}
