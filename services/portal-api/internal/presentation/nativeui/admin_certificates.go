package nativeui

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type adminCertificateCourse struct {
	ID        int    `json:"id"`
	ShortName string `json:"short_name"`
	FullName  string `json:"full_name"`
	Category  string `json:"category"`
	Visible   bool   `json:"visible"`
	MoodleURL string `json:"-"`
}

type adminCertificateAuditRow struct {
	ID          string
	OccurredAt  string
	Action      string
	ActionLabel string
	TargetID    string
	Result      string
	ResultTone  string
	IPMasked    string
	VerifyHref  string
}

type adminCertificatesData struct {
	Verify            *certificateView
	Courses           []adminCertificateCourse
	AuditRows         []adminCertificateAuditRow
	MyCertificates    []transcriptCertView
	MoodleBaseURL     string
	MoodleTemplateURL string
	PublicVerifyURL   string
	TotalAuditEvents  int
	ValidCount        int
	FailedCount       int
	TranscriptCount   int
	MoodleWarning     string
	Error             string
}

func certificateAuditActionLabel(action string) string {
	switch strings.ToUpper(strings.TrimSpace(action)) {
	case "CERTIFICATE_VERIFIED":
		return "Verifikasi Sertifikat Sah"
	case "CERTIFICATE_VERIFY_FAILED":
		return "Kode Tidak Ditemukan"
	case "CERTIFICATE_VERIFY_INVALID":
		return "Format Kode Tidak Valid"
	case "CERTIFICATE_VERIFY_ERROR":
		return "Gangguan Layanan Verifikasi"
	case "TRANSCRIPT_ACCESSED":
		return "Akses Transkrip Kompetensi"
	default:
		if strings.TrimSpace(action) == "" {
			return "Aktivitas Sertifikat"
		}
		return action
	}
}

func (s *site) adminCertificatesPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	moodleBase := strings.TrimRight(strings.TrimSpace(s.auth.MoodleURL), "/")
	cd := &adminCertificatesData{
		Verify:          &certificateView{Code: code},
		MoodleBaseURL:   moodleBase,
		PublicVerifyURL: s.portal + "/certificates/verify",
	}
	if moodleBase != "" {
		cd.MoodleTemplateURL = moodleBase + "/mod/customcert/manage_templates.php"
	}

	// 1. Live or Example Certificate Verification
	if code != "" {
		cd.Verify.Queried = true
		if len(code) > 64 {
			cd.Verify.Message = "Kode sertifikat maksimal 64 karakter."
		} else if s.api == "" {
			if strings.EqualFold(code, "TB-2026-DEMO01") {
				cd.Verify.Valid = true
				cd.Verify.Code = "TB-2026-DEMO01"
				cd.Verify.RecipientName = "Peserta Contoh Teman Belajar"
				cd.Verify.CourseName = "Manajemen Pengetahuan Instansi Pemerintah"
				cd.Verify.CertificateName = "Sertifikat Kelulusan Resmi"
				cd.Verify.Issuer = "Teman Belajar · LMS Formal"
				cd.Verify.IssuedAt = "18 November 2026"
				cd.Verify.PublicVerifyURL = s.portal + "/certificates/verify?code=TB-2026-DEMO01"
			} else {
				cd.Verify.Message = "Sertifikat tidak ditemukan. Pada mode pratinjau, gunakan kode contoh TB-2026-DEMO01."
			}
		} else {
			var res struct {
				Valid       bool   `json:"valid"`
				Message     string `json:"message"`
				Certificate *struct {
					Code            string `json:"code"`
					RecipientName   string `json:"recipient_name"`
					CourseName      string `json:"course_name"`
					CertificateName string `json:"certificate_name"`
					IssuedAt        int64  `json:"issued_at"`
					Issuer          string `json:"issuer"`
					VerificationURL string `json:"verification_url"`
				} `json:"certificate"`
			}
			status, _, err := s.fetch(r.Context(), "/api/v1/certificates/verify?code="+url.QueryEscape(code), &res)
			switch {
			case err == nil && res.Valid && res.Certificate != nil:
				cd.Verify.Valid = true
				cd.Verify.Code = res.Certificate.Code
				cd.Verify.RecipientName = res.Certificate.RecipientName
				cd.Verify.CourseName = res.Certificate.CourseName
				cd.Verify.CertificateName = res.Certificate.CertificateName
				cd.Verify.Issuer = firstNonEmpty(res.Certificate.Issuer, "Teman Belajar")
				cd.Verify.VerificationURL = res.Certificate.VerificationURL
				cd.Verify.PublicVerifyURL = s.portal + "/certificates/verify?code=" + url.QueryEscape(res.Certificate.Code)
				if res.Certificate.IssuedAt > 0 {
					issued := time.Unix(res.Certificate.IssuedAt, 0).In(time.FixedZone("WIB", 7*60*60))
					cd.Verify.IssuedAt = dateLabel(issued.Format("2006-01-02"))
				}
			case status == http.StatusNotFound:
				cd.Verify.Valid = false
				cd.Verify.Message = fallbackMsg(res.Message, "Sertifikat dengan kode tersebut tidak ditemukan atau verifikasi publik (verifyany) belum diaktifkan di Moodle.")
			default:
				cd.Verify.Unavailable = true
				cd.Verify.Message = "Layanan verifikasi Moodle/Portal API sedang tidak dapat dijangkau. Periksa kesehatan integrasi."
			}
		}
	}

	if s.api == "" {
		cd.Courses = []adminCertificateCourse{
			{ID: 101, ShortName: "SPBE-101", FullName: "Arsitektur & Tata Kelola SPBE Dasar", Category: "Transformasi Digital", Visible: true},
			{ID: 102, ShortName: "KMS-201", FullName: "Manajemen Pengetahuan Instansi Pemerintah", Category: "Manajemen Pengetahuan", Visible: true},
		}
		cd.AuditRows = []adminCertificateAuditRow{
			{
				ID: "aud-cert-1", OccurredAt: "2026-11-25T09:15:00Z", Action: "CERTIFICATE_VERIFIED",
				ActionLabel: "Verifikasi Sertifikat Sah", TargetID: "TB-2026-DEMO01",
				Result: "SUCCESS", ResultTone: "ok", IPMasked: "192.0.2.0/24",
				VerifyHref: "/admin/certificates?code=TB-2026-DEMO01",
			},
		}
		cd.TotalAuditEvents = 1
		cd.ValidCount = 1
	} else if sess != nil {
		// 2. Active Moodle Courses (for direct mod_customcert management)
		var coursesRes struct {
			Data []adminCertificateCourse `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/courses", nil, &coursesRes); err != nil {
			cd.MoodleWarning = fallbackMsg(msg, "Daftar kursus Moodle sementara tidak dapat dimuat.")
		} else {
			for _, c := range coursesRes.Data {
				if moodleBase != "" && c.ID > 0 {
					c.MoodleURL = moodleBase + "/course/view.php?id=" + strconv.Itoa(c.ID)
				}
				cd.Courses = append(cd.Courses, c)
			}
		}

		// 3. Real Verification & Transcript Audit Events from Audit Center
		var auditRes struct {
			Items []adminAuditRow `json:"items"`
			Data  []adminAuditRow `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/audit-events?module=verification&limit=50", nil, &auditRes); err == nil {
			rows := auditRes.Items
			if len(rows) == 0 {
				rows = auditRes.Data
			}
			for _, it := range rows {
				act := firstNonEmpty(it.Action, it.Event)
				resUpper := strings.ToUpper(strings.TrimSpace(it.Result))
				tone := "ok"
				switch resUpper {
				case "SUCCESS", "CREATED":
					tone = "ok"
					if strings.EqualFold(act, "TRANSCRIPT_ACCESSED") {
						cd.TranscriptCount++
					} else {
						cd.ValidCount++
					}
				case "NOT_FOUND", "INVALID_INPUT", "REJECTED", "DENIED":
					tone = "warning"
					cd.FailedCount++
				case "ERROR", "FAILED":
					tone = "breached"
					cd.FailedCount++
				}
				verifyHref := ""
				if it.TargetID != "" && !strings.EqualFold(act, "TRANSCRIPT_ACCESSED") {
					verifyHref = "/admin/certificates?code=" + url.QueryEscape(it.TargetID)
				}
				cd.AuditRows = append(cd.AuditRows, adminCertificateAuditRow{
					ID:          it.ID,
					OccurredAt:  it.OccurredAt,
					Action:      act,
					ActionLabel: certificateAuditActionLabel(act),
					TargetID:    it.TargetID,
					Result:      firstNonEmpty(it.Result, "SUCCESS"),
					ResultTone:  tone,
					IPMasked:    it.IPMasked,
					VerifyHref:  verifyHref,
				})
			}
			cd.TotalAuditEvents = len(cd.AuditRows)
		}

		// 4. Current Admin's own Moodle certificates (if enrolled/graduated)
		var certRes struct {
			Data []transcriptCertView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/certificates", nil, &certRes); err == nil {
			for _, c := range certRes.Data {
				if c.TimeCreated > 0 {
					t := time.Unix(c.TimeCreated, 0).In(time.FixedZone("WIB", 7*60*60))
					c.IssuedLabel = dateLabel(t.Format("2006-01-02"))
				}
				cd.MyCertificates = append(cd.MyCertificates, c)
			}
		}
	}

	s.render(w, http.StatusOK, "admin_certificates", page{
		Title:             "Pengelolaan & Verifikasi Sertifikat",
		Description:       "Validasi keaslian kode sertifikat, pantau riwayat verifikasi publik, cetak bukti keabsahan, serta akses pengelolaan templat sertifikat Moodle (mod_customcert).",
		Active:            "certificates",
		IsAdmin:           true,
		Example:           s.api == "",
		AdminCertificates: cd,
	})
}
