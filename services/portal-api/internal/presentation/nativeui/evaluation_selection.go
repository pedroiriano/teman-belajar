package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type mentorView struct {
	ID            string  `json:"id"`
	FullName      string  `json:"full_name"`
	TitleRole     string  `json:"title_role"`
	Organization  string  `json:"organization"`
	Expertise     string  `json:"expertise"`
	Bio           string  `json:"bio"`
	Email         string  `json:"email"`
	Status        string  `json:"status"`
	RoleLabel     string  `json:"role_label"`
	FeedbackCount int     `json:"feedback_count"`
	AverageRating float64 `json:"average_rating"`
	RatingLabel   string  `json:"-"`
}

type surveyView struct {
	ID            string `json:"id"`
	ProgramSlug   string `json:"program_slug"`
	ProgramTitle  string `json:"program_title"`
	UserName      string `json:"user_name"`
	MaterialScore int    `json:"material_score"`
	DeliveryScore int    `json:"delivery_score"`
	FacilityScore int    `json:"facility_score"`
	ImpactScore   int    `json:"impact_score"`
	NPSScore      int    `json:"nps_score"`
	Comments      string `json:"comments"`
	Suggestions   string `json:"suggestions"`
	SubmittedAt   string `json:"submitted_at"`
	UpdatedAt     string `json:"updated_at"`
}

type surveySummaryView struct {
	TotalResponses int     `json:"total_responses"`
	AvgMaterial    float64 `json:"avg_material"`
	AvgDelivery    float64 `json:"avg_delivery"`
	AvgFacility    float64 `json:"avg_facility"`
	AvgImpact      float64 `json:"avg_impact"`
	AvgNPS         float64 `json:"avg_nps"`
}

type mentorFeedbackView struct {
	ID                  string `json:"id"`
	MentorID            string `json:"mentor_id"`
	MentorName          string `json:"mentor_name"`
	ProgramSlug         string `json:"program_slug"`
	ProgramTitle        string `json:"program_title"`
	UserName            string `json:"user_name"`
	MasteryScore        int    `json:"mastery_score"`
	CommunicationScore  int    `json:"communication_score"`
	ResponsivenessScore int    `json:"responsiveness_score"`
	OverallRating       int    `json:"overall_rating"`
	FeedbackText        string `json:"feedback_text"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

type adminMentorsPageData struct {
	Mentors        []mentorView
	Feedbacks      []mentorFeedbackView
	ProgramOptions []adminProgramOption
	FilterMentor   string
	FilterProgram  string
	FilterQuery    string
	TotalFeedbacks int
	AvgOverall     string
	Error          string
}

type adminSurveysPageData struct {
	Surveys []surveyView
	Summary surveySummaryView
	Error   string
}

func (s *site) loadProgramMentors(ctx context.Context, slug string) []mentorView {
	if s.api == "" {
		return []mentorView{
			{ID: "6c800000-0000-4000-8000-000000000001", FullName: "Dr. Rahmat Hidayat, M.Kom.", TitleRole: "Widyaiswara & Arsitek SPBE", Organization: "Diskominfo Kota Depok", RoleLabel: "Mentor Utama", RatingLabel: "4,9", FeedbackCount: 8},
		}
	}
	var res struct {
		Data []mentorView `json:"data"`
	}
	if _, _, err := s.fetch(ctx, "/api/v1/training-programs/"+url.PathEscape(slug)+"/mentors", &res); err != nil {
		return nil
	}
	for i := range res.Data {
		if res.Data[i].AverageRating > 0 {
			res.Data[i].RatingLabel = strings.ReplaceAll(strconv.FormatFloat(res.Data[i].AverageRating, 'f', 1, 64), ".", ",")
		}
	}
	return res.Data
}

func (s *site) loadMySurveyAndMentorFeedbacks(ctx context.Context, sess *authSession, slug string) (*surveyView, []mentorFeedbackView) {
	if sess == nil || s.api == "" {
		return nil, nil
	}
	var mySurvey *surveyView
	var svRes struct {
		Submitted bool        `json:"submitted"`
		Survey    *surveyView `json:"survey"`
	}
	if st, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/learning/me/training-programs/"+url.PathEscape(slug)+"/survey", nil, &svRes); err == nil && st == http.StatusOK && svRes.Submitted {
		mySurvey = svRes.Survey
	}
	var fbRes struct {
		Data []mentorFeedbackView `json:"data"`
	}
	_, _, _ = s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/learning/me/mentor-feedbacks?program_slug="+url.QueryEscape(slug), nil, &fbRes)
	return mySurvey, fbRes.Data
}

func (s *site) actionSubmitEnrollmentDoc(w http.ResponseWriter, r *http.Request) {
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
	docURL := strings.TrimSpace(r.PostFormValue("document_url"))
	docName := strings.TrimSpace(r.PostFormValue("document_filename"))
	notes := strings.TrimSpace(r.PostFormValue("notes"))
	if docURL == "" || docName == "" {
		s.setFlash(w, "error", "Nama berkas dan tautan dokumen persyaratan wajib diisi.")
		http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
		return
	}
	payload := map[string]string{
		"document_url":      docURL,
		"document_filename": docName,
		"notes":             notes,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/learning/me/training-programs/"+slug+"/document", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengirim berkas persyaratan."))
	} else {
		s.setFlash(w, "success", "Berkas persyaratan berhasil dikirim untuk diverifikasi pengelola.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) actionSubmitSurvey(w http.ResponseWriter, r *http.Request) {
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
	mat, _ := strconv.Atoi(r.PostFormValue("material_score"))
	del, _ := strconv.Atoi(r.PostFormValue("delivery_score"))
	fac, _ := strconv.Atoi(r.PostFormValue("facility_score"))
	imp, _ := strconv.Atoi(r.PostFormValue("impact_score"))
	nps, _ := strconv.Atoi(r.PostFormValue("nps_score"))
	payload := map[string]any{
		"program_title":  strings.TrimSpace(r.PostFormValue("program_title")),
		"material_score": mat,
		"delivery_score": del,
		"facility_score": fac,
		"impact_score":   imp,
		"nps_score":      nps,
		"comments":       strings.TrimSpace(r.PostFormValue("comments")),
		"suggestions":    strings.TrimSpace(r.PostFormValue("suggestions")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/learning/me/training-programs/"+slug+"/survey", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Survei evaluasi belum dapat disimpan."))
	} else {
		s.setFlash(w, "success", "Terima kasih! Survei evaluasi digital pascapelatihan Anda telah disimpan.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) actionSubmitMentorFeedback(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	slug := r.PathValue("slug")
	mentorID := strings.TrimSpace(r.PostFormValue("mentor_id"))
	if !slugPattern.MatchString(slug) || mentorID == "" {
		s.setFlash(w, "error", "Pilih mentor terlebih dahulu.")
		http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
		return
	}
	mast, _ := strconv.Atoi(r.PostFormValue("mastery_score"))
	comm, _ := strconv.Atoi(r.PostFormValue("communication_score"))
	resp, _ := strconv.Atoi(r.PostFormValue("responsiveness_score"))
	overall, _ := strconv.Atoi(r.PostFormValue("overall_rating"))
	payload := map[string]any{
		"program_slug":         slug,
		"program_title":        strings.TrimSpace(r.PostFormValue("program_title")),
		"mastery_score":        mast,
		"communication_score":  comm,
		"responsiveness_score": resp,
		"overall_rating":       overall,
		"feedback_text":        strings.TrimSpace(r.PostFormValue("feedback_text")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/learning/me/mentors/"+url.PathEscape(mentorID)+"/feedback", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Feedback mentor belum dapat disimpan (pastikan catatan minimal 5 karakter)."))
	} else {
		s.setFlash(w, "success", "Feedback untuk mentor berhasil dikirim dan tercatat di riwayat evaluasi.")
	}
	http.Redirect(w, r, "/training-programs/"+slug, http.StatusSeeOther)
}

func (s *site) mediaProgressGetAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if sess == nil || s.api == "" {
		_, _ = w.Write([]byte(`{"max_verified_second":0,"verified_ratio":0,"min_ratio":0.9,"completed":false}`))
		return
	}
	var out map[string]any
	if st, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/me/media-progress/"+url.PathEscape(r.PathValue("targetType"))+"/"+url.PathEscape(r.PathValue("targetId")), nil, &out); err != nil || st != http.StatusOK {
		_, _ = w.Write([]byte(`{"max_verified_second":0,"verified_ratio":0,"min_ratio":0.9,"completed":false}`))
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (s *site) mediaProgressHeartbeatAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"forbidden"}`))
		return
	}
	if s.api == "" {
		_, _ = w.Write([]byte(`{"max_verified_second":0,"verified_ratio":0,"min_ratio":0.9,"completed":false}`))
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"invalid_payload"}`))
		return
	}
	var out map[string]any
	if st, _, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/me/media-progress/heartbeat", payload, &out); err != nil || st >= 400 {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"upstream_failed"}`))
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (s *site) adminEnrollmentVerifyDoc(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	payload := map[string]string{
		"decision": strings.TrimSpace(r.PostFormValue("decision")),
		"notes":    strings.TrimSpace(r.PostFormValue("notes")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/enrollments/"+url.PathEscape(id)+"/verify-document", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui verifikasi berkas."))
	} else {
		s.setFlash(w, "success", "Status verifikasi berkas peserta berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/enrollments", http.StatusSeeOther)
}

func (s *site) adminEnrollmentSubstanceTest(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	score, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(r.PostFormValue("score")), ",", "."), 64)
	passed := r.PostFormValue("passed") == "true"
	payload := map[string]any{
		"score":  score,
		"passed": passed,
		"notes":  strings.TrimSpace(r.PostFormValue("notes")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/enrollments/"+url.PathEscape(id)+"/substance-test", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan hasil tes substansi."))
	} else {
		s.setFlash(w, "success", "Skor & kelulusan tes substansi peserta berhasil dicatat.")
	}
	http.Redirect(w, r, "/admin/enrollments", http.StatusSeeOther)
}

func (s *site) adminEnrollmentPromoteWaitlist(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/enrollments/"+url.PathEscape(id)+"/promote-waitlist", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mempromosikan antrean waiting list (periksa sisa kuota gelombang)."))
	} else {
		s.setFlash(w, "success", "Peserta berhasil dipromosikan dari Waiting List ke antrean konfirmasi aktif.")
	}
	http.Redirect(w, r, "/admin/enrollments", http.StatusSeeOther)
}

func (s *site) adminMentorsPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	data := &adminMentorsPageData{
		FilterMentor:  strings.TrimSpace(r.URL.Query().Get("mentor_id")),
		FilterProgram: strings.TrimSpace(r.URL.Query().Get("program_slug")),
		FilterQuery:   strings.TrimSpace(r.URL.Query().Get("q")),
	}
	if s.api != "" && sess != nil {
		var mRes struct {
			Data []mentorView `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/mentors", nil, &mRes); err != nil {
			data.Error = fallbackMsg(msg, "Daftar mentor belum dapat dimuat.")
		} else {
			for i := range mRes.Data {
				if mRes.Data[i].AverageRating > 0 {
					mRes.Data[i].RatingLabel = strings.ReplaceAll(strconv.FormatFloat(mRes.Data[i].AverageRating, 'f', 1, 64), ".", ",")
				}
			}
			data.Mentors = mRes.Data
		}
		fbQ := url.Values{}
		if data.FilterMentor != "" {
			fbQ.Set("mentor_id", data.FilterMentor)
		}
		if data.FilterProgram != "" {
			fbQ.Set("program_slug", data.FilterProgram)
		}
		if data.FilterQuery != "" {
			fbQ.Set("q", data.FilterQuery)
		}
		var fbRes struct {
			Data []mentorFeedbackView `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/mentors/feedbacks?"+fbQ.Encode(), nil, &fbRes); err == nil {
			data.Feedbacks = fbRes.Data
			data.TotalFeedbacks = len(fbRes.Data)
			if len(fbRes.Data) > 0 {
				var sum int
				for _, fb := range fbRes.Data {
					sum += fb.OverallRating
				}
				avg := float64(sum) / float64(len(fbRes.Data))
				data.AvgOverall = strings.ReplaceAll(fmt.Sprintf("%.1f", avg), ".", ",")
			}
		}
		var tpRes struct {
			Data []struct {
				Slug  string `json:"slug"`
				Title string `json:"title"`
			} `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/training-programs?page=1&page_size=50", nil, &tpRes); err == nil {
			for _, tp := range tpRes.Data {
				data.ProgramOptions = append(data.ProgramOptions, adminProgramOption{Slug: tp.Slug, Title: tp.Title})
			}
		}
	}
	s.render(w, http.StatusOK, "admin_mentors", page{
		Title: "Mentor & Riwayat Feedback", Description: "Kelola master mentor/narasumber, penugasan program, serta pantau seluruh riwayat feedback peserta ke mentor.",
		Active: "mentors", IsAdmin: true, Example: s.api == "", AdminMentors: data,
	})
}

func (s *site) adminMentorCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		payload := map[string]string{
			"full_name":    strings.TrimSpace(r.PostFormValue("full_name")),
			"title_role":   strings.TrimSpace(r.PostFormValue("title_role")),
			"organization": strings.TrimSpace(r.PostFormValue("organization")),
			"expertise":    strings.TrimSpace(r.PostFormValue("expertise")),
			"bio":          strings.TrimSpace(r.PostFormValue("bio")),
			"email":        strings.TrimSpace(r.PostFormValue("email")),
			"status":       firstNonEmpty(strings.TrimSpace(r.PostFormValue("status")), "active"),
		}
		method := http.MethodPost
		path := "/api/v1/admin/mentors"
		okMsg := "Data mentor berhasil ditambahkan."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/mentors/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Profil mentor berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan data mentor."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/mentors", http.StatusSeeOther)
	}
}

func (s *site) adminMentorAssign(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	payload := map[string]string{
		"program_slug": strings.TrimSpace(r.PostFormValue("program_slug")),
		"role_label":   firstNonEmpty(strings.TrimSpace(r.PostFormValue("role_label")), "Mentor Utama"),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/mentors/"+url.PathEscape(id)+"/assign", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menugaskan mentor ke program pelatihan."))
	} else {
		s.setFlash(w, "success", "Mentor berhasil ditugaskan pada program pelatihan.")
	}
	http.Redirect(w, r, "/admin/mentors", http.StatusSeeOther)
}

func (s *site) adminMentorFeedbackExportCSV(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled || s.api == "" || sess == nil {
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.api+"/api/v1/admin/mentors/feedbacks/export?"+r.URL.RawQuery, nil) // #nosec G704 -- fixed internal s.api origin
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	resp, err := s.client.Do(req) // #nosec G704 -- fixed internal s.api origin
	if err != nil || resp.StatusCode >= 400 {
		http.Error(w, "Ekspor CSV tidak tersedia", http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="riwayat-feedback-mentor.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}

func (s *site) adminSurveysPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	data := &adminSurveysPageData{}
	if s.api != "" && sess != nil {
		var res struct {
			Data    []surveyView      `json:"data"`
			Summary surveySummaryView `json:"summary"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/surveys", nil, &res); err != nil {
			data.Error = fallbackMsg(msg, "Data survei pascapelatihan belum dapat dimuat.")
		} else {
			data.Surveys = res.Data
			data.Summary = res.Summary
		}
	}
	s.render(w, http.StatusOK, "admin_surveys", page{
		Title: "Survei Pascapelatihan", Description: "Rekap evaluasi digital pascapelatihan (Materi, Penyelenggaraan, Fasilitas, Dampak & NPS).",
		Active: "surveys", IsAdmin: true, Example: s.api == "", AdminSurveys: data,
	})
}
