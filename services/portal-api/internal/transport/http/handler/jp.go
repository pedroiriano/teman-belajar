package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"teman-belajar-api/internal/domain/jp"
	"teman-belajar-api/internal/transport/http/middleware"
)

type JPHandler struct {
	svc *jp.Service
}

func NewJPHandler(svc *jp.Service) *JPHandler {
	return &JPHandler{svc: svc}
}

func jpIdentityFromRequest(w http.ResponseWriter, r *http.Request) (jp.Identity, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Identitas pengguna tidak ditemukan")
		return jp.Identity{}, false
	}
	return jp.Identity{
		Subject:  claims.Subject,
		Username: claims.PreferredUsername,
		Name:     claims.Name,
		Email:    claims.Email,
	}, true
}

func parseJPYear(raw string) int {
	y, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return y
}

func writeJPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, jp.ErrInvalidInput):
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
	case errors.Is(err, jp.ErrNotFound):
		respondProblem(w, http.StatusNotFound, "Not Found", err.Error())
	case errors.Is(err, jp.ErrConflict):
		respondProblem(w, http.StatusConflict, "Conflict", err.Error())
	case errors.Is(err, jp.ErrForbidden):
		respondProblem(w, http.StatusForbidden, "Forbidden", err.Error())
	default:
		respondProblem(w, http.StatusInternalServerError, "Internal Server Error", "Gagal memproses data JP ASN")
	}
}

func (h *JPHandler) GetMySummary(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := parseJPYear(r.URL.Query().Get("year"))
	doSync := r.URL.Query().Get("sync") != "false"
	sum, err := h.svc.GetMySummary(r.Context(), id, year, doSync)
	if err != nil {
		writeJPError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, map[string]any{"data": sum})
}

func (h *JPHandler) SyncMyJP(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := parseJPYear(r.URL.Query().Get("year"))
	sum, err := h.svc.GetMySummary(r.Context(), id, year, true)
	if err != nil {
		writeJPError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, map[string]any{"data": sum})
}

func (h *JPHandler) ListMyLedger(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := parseJPYear(r.URL.Query().Get("year"))
	src := strings.TrimSpace(r.URL.Query().Get("source"))
	entries, err := h.svc.ListMyLedger(r.Context(), id.Subject, year, src)
	if err != nil {
		writeJPError(w, err)
		return
	}
	if entries == nil {
		entries = []jp.LedgerEntry{}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, map[string]any{"data": entries})
}

func (h *JPHandler) UpdateMyProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	var in jp.UpdateProfileInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&in); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload JSON tidak valid")
		return
	}
	prof, err := h.svc.UpdateMyProfile(r.Context(), id, in)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": prof})
}

func (h *JPHandler) ListMyClaims(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := parseJPYear(r.URL.Query().Get("year"))
	claims, err := h.svc.ListMyClaims(r.Context(), id.Subject, year)
	if err != nil {
		writeJPError(w, err)
		return
	}
	if claims == nil {
		claims = []jp.ExternalClaim{}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, map[string]any{"data": claims})
}

func (h *JPHandler) SubmitClaim(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	var raw struct {
		Title             string  `json:"title"`
		Organizer         string  `json:"organizer"`
		Channel           string  `json:"channel"`
		ActivityType      string  `json:"activity_type"`
		CompletedAt       string  `json:"completed_at"`
		RequestedJP       float64 `json:"requested_jp"`
		CertificateNumber string  `json:"certificate_number"`
		EvidenceMediaID   *string `json:"evidence_media_id"`
		EvidenceURL       string  `json:"evidence_url"`
		Notes             string  `json:"notes"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&raw); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload klaim JSON tidak valid")
		return
	}
	compAt, err := parseFlexibleDate(raw.CompletedAt)
	if err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format tanggal selesai wajib YYYY-MM-DD atau RFC3339")
		return
	}
	created, err := h.svc.SubmitExternalClaim(r.Context(), id, jp.SubmitClaimInput{
		Title:             raw.Title,
		Organizer:         raw.Organizer,
		Channel:           raw.Channel,
		ActivityType:      raw.ActivityType,
		CompletedAt:       compAt,
		RequestedJP:       raw.RequestedJP,
		CertificateNumber: raw.CertificateNumber,
		EvidenceMediaID:   raw.EvidenceMediaID,
		EvidenceURL:       raw.EvidenceURL,
		Notes:             raw.Notes,
	})
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]any{"data": created})
}

func (h *JPHandler) ExportMyCSV(w http.ResponseWriter, r *http.Request) {
	id, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := h.svc.NormalizeYear(parseJPYear(r.URL.Query().Get("year")))
	entries, err := h.svc.ListMyLedger(r.Context(), id.Subject, year, "")
	if err != nil {
		writeJPError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rekap-jp-%d.csv"`, year))
	w.Header().Set("Cache-Control", "no-store")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Tahun", "Sumber", "Judul Kegiatan", "Penyelenggara", "Jalur", "JP Mentah", "JP Diakui", "Status", "No Sertifikat", "Tanggal Selesai"})
	for _, e := range entries {
		_ = cw.Write([]string{
			strconv.Itoa(e.Year), jp.SourceLabel(e.SourceType), e.Title, e.Organizer, e.Channel,
			fmt.Sprintf("%.2f", e.RawJP), fmt.Sprintf("%.2f", e.CreditedJP), e.Status, e.CertificateCode, e.CompletedAt.Format("2006-01-02"),
		})
	}
	cw.Flush()
}

// --- Admin / BKPSDM Endpoints ---

func (h *JPHandler) AdminOverview(w http.ResponseWriter, r *http.Request) {
	year := parseJPYear(r.URL.Query().Get("year"))
	ov, _, err := h.svc.AdminOverviewAndLearners(r.Context(), year, r.URL.Query().Get("opd_code"), r.URL.Query().Get("category"), "", "")
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": ov})
}

func (h *JPHandler) AdminLearners(w http.ResponseWriter, r *http.Request) {
	year := parseJPYear(r.URL.Query().Get("year"))
	q := r.URL.Query()
	ov, learners, err := h.svc.AdminOverviewAndLearners(r.Context(), year, q.Get("opd_code"), q.Get("category"), q.Get("status"), q.Get("q"))
	if err != nil {
		writeJPError(w, err)
		return
	}
	if learners == nil {
		learners = []jp.AdminLearnerRow{}
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": learners, "overview": ov})
}

func (h *JPHandler) AdminUpdateProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	subject := strings.TrimSpace(r.PathValue("userSubject"))
	var in jp.UpdateProfileInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&in); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload profil JSON tidak valid")
		return
	}
	prof, err := h.svc.AdminUpdateProfile(r.Context(), subject, in, actor.Subject)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": prof})
}

func (h *JPHandler) AdminListClaims(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	year := parseJPYear(r.URL.Query().Get("year"))
	claims, err := h.svc.ListAdminClaims(r.Context(), status, year)
	if err != nil {
		writeJPError(w, err)
		return
	}
	if claims == nil {
		claims = []jp.ExternalClaim{}
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": claims})
}

func (h *JPHandler) AdminReviewClaim(w http.ResponseWriter, r *http.Request) {
	actor, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	claimID := strings.TrimSpace(r.PathValue("id"))
	var in jp.ReviewClaimInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&in); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload tinjauan klaim tidak valid")
		return
	}
	updated, err := h.svc.ReviewExternalClaim(r.Context(), claimID, in, actor.Subject)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": updated})
}

func (h *JPHandler) AdminRevokeLedger(w http.ResponseWriter, r *http.Request) {
	actor, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	entryID := strings.TrimSpace(r.PathValue("id"))
	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload pencabutan tidak valid")
		return
	}
	revoked, err := h.svc.RevokeLedgerEntry(r.Context(), entryID, body.Reason, actor.Subject)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": revoked})
}

func (h *JPHandler) AdminGetPolicy(w http.ResponseWriter, r *http.Request) {
	year := parseJPYear(r.PathValue("year"))
	pol, err := h.svc.GetPolicy(r.Context(), year)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": pol})
}

func (h *JPHandler) AdminUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	actor, ok := jpIdentityFromRequest(w, r)
	if !ok {
		return
	}
	year := parseJPYear(r.PathValue("year"))
	var raw struct {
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
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&raw); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Payload kebijakan JP tidak valid")
		return
	}
	var deadline time.Time
	if strings.TrimSpace(raw.ClaimDeadlineAt) != "" {
		if d, err := parseFlexibleDate(raw.ClaimDeadlineAt); err == nil {
			deadline = d
		}
	}
	saved, err := h.svc.UpdatePolicy(r.Context(), year, jp.Policy{
		PNSTargetJP:          raw.PNSTargetJP,
		PPPKTargetJP:         raw.PPPKTargetJP,
		PPPKMode:             raw.PPPKMode,
		NonASNTargetJP:       raw.NonASNTargetJP,
		SelfLearningCapJP:    raw.SelfLearningCapJP,
		KMSContributionCapJP: raw.KMSContributionCapJP,
		KMSArticleJP:         raw.KMSArticleJP,
		ClaimDeadlineAt:      deadline,
		IsLocked:             raw.IsLocked,
	}, actor.Subject)
	if err != nil {
		writeJPError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": saved})
}

func (h *JPHandler) AdminExportCSV(w http.ResponseWriter, r *http.Request) {
	year := h.svc.NormalizeYear(parseJPYear(r.URL.Query().Get("year")))
	scope := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("scope")))
	if scope == "" {
		scope = "learners"
	}
	ov, learners, err := h.svc.AdminOverviewAndLearners(r.Context(), year, r.URL.Query().Get("opd_code"), r.URL.Query().Get("category"), r.URL.Query().Get("status"), "")
	if err != nil {
		writeJPError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="laporan-jp-%s-%d.csv"`, scope, year))
	w.Header().Set("Cache-Control", "no-store")
	cw := csv.NewWriter(w)
	if scope == "opd" {
		_ = cw.Write([]string{"Tahun", "Kode OPD", "Nama OPD", "Total Pegawai", "Terpenuhi", "Sesuai Laju", "Perlu Perhatian", "Belum Terpenuhi", "Dikecualikan", "Rata-rata JP", "Kepatuhan (%)"})
		for _, o := range ov.OPDBreakdown {
			_ = cw.Write([]string{
				strconv.Itoa(year), o.OPDCode, o.OPDName, strconv.Itoa(o.TotalLearners),
				strconv.Itoa(o.MetCount), strconv.Itoa(o.OnTrackCount), strconv.Itoa(o.AtRiskCount),
				strconv.Itoa(o.UnmetCount), strconv.Itoa(o.ExemptCount), fmt.Sprintf("%.2f", o.AverageJP), fmt.Sprintf("%.1f", o.ComplianceRate),
			})
		}
	} else {
		_ = cw.Write([]string{"Tahun", "Nama Pegawai", "Kategori ASN", "Kode OPD", "Nama OPD", "Jabatan", "Target JP", "JP Terverifikasi", "JP Menunggu", "Sisa JP", "Capaian (%)", "Status Kepatuhan"})
		for _, l := range learners {
			_ = cw.Write([]string{
				strconv.Itoa(year), l.Profile.DisplayName, strings.ToUpper(l.Profile.ASNCategory),
				l.Profile.OPDCode, l.Profile.OPDName, l.Profile.JobTitle,
				fmt.Sprintf("%.2f", l.TargetJP), fmt.Sprintf("%.2f", l.VerifiedJP), fmt.Sprintf("%.2f", l.PendingJP),
				fmt.Sprintf("%.2f", l.RemainingJP), fmt.Sprintf("%.1f", l.ProgressPercent), l.ComplianceLabel,
			})
		}
	}
	cw.Flush()
}

func parseFlexibleDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	loc := time.FixedZone("WIB", 7*3600)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, jp.ErrInvalidInput
}
