package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"teman-belajar-api/internal/domain/evaluation"
	"teman-belajar-api/internal/transport/http/middleware"
)

type EvaluationHandler struct{ svc *evaluation.Service }

func NewEvaluationHandler(svc *evaluation.Service) *EvaluationHandler {
	return &EvaluationHandler{svc: svc}
}

func (h *EvaluationHandler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Invalid evaluation request body")
		return false
	}
	return true
}

func (h *EvaluationHandler) error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, evaluation.ErrValidation):
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Input evaluasi atau mentor tidak valid")
	case errors.Is(err, evaluation.ErrNotFound):
		respondProblem(w, http.StatusNotFound, "Not Found", "Data mentor atau evaluasi tidak ditemukan")
	case errors.Is(err, evaluation.ErrForbidden):
		respondProblem(w, http.StatusForbidden, "Forbidden", "Operasi tidak diizinkan")
	default:
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Layanan evaluasi sedang tidak tersedia")
	}
}

func (h *EvaluationHandler) PublicProgramMentors(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListProgramMentors(r.Context(), r.PathValue("slug"))
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *EvaluationHandler) GetMySurvey(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	sv, err := h.svc.GetMySurvey(r.Context(), claims.Subject, r.PathValue("slug"))
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"submitted": sv != nil, "survey": sv})
}

func (h *EvaluationHandler) SubmitSurvey(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	var in evaluation.SurveyInput
	if !h.decode(w, r, &in) {
		return
	}
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}
	sv, err := h.svc.SubmitSurvey(r.Context(), claims.Subject, name, r.PathValue("slug"), in)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, sv)
}

func (h *EvaluationHandler) SubmitMentorFeedback(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	var in evaluation.MentorFeedbackInput
	if !h.decode(w, r, &in) {
		return
	}
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}
	fb, err := h.svc.SubmitMentorFeedback(r.Context(), claims.Subject, name, r.PathValue("mentorId"), in)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, fb)
}

func (h *EvaluationHandler) ListMyMentorFeedbacks(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	items, err := h.svc.ListMyMentorFeedbacks(r.Context(), claims.Subject, r.URL.Query().Get("program_slug"))
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *EvaluationHandler) AdminListMentors(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	items, err := h.svc.ListAdminMentors(r.Context())
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *EvaluationHandler) AdminCreateMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var in evaluation.MentorInput
	if !h.decode(w, r, &in) {
		return
	}
	m, err := h.svc.CreateMentor(r.Context(), in, claims.Subject)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, m)
}

func (h *EvaluationHandler) AdminUpdateMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var in evaluation.MentorInput
	if !h.decode(w, r, &in) {
		return
	}
	m, err := h.svc.UpdateMentor(r.Context(), r.PathValue("id"), in, claims.Subject)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, m)
}

func (h *EvaluationHandler) AdminAssignMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var in evaluation.AssignMentorInput
	if !h.decode(w, r, &in) {
		return
	}
	if err := h.svc.AssignMentor(r.Context(), r.PathValue("id"), in, claims.Subject); err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *EvaluationHandler) AdminListSurveys(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	items, sum, err := h.svc.ListAdminSurveys(r.Context(), r.URL.Query().Get("program_slug"), 200)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": items, "summary": sum})
}

func (h *EvaluationHandler) AdminListAllMentorFeedbacks(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	items, err := h.svc.ListAllMentorFeedbacks(r.Context(), evaluation.FeedbackFilter{
		MentorID:    strings.TrimSpace(r.URL.Query().Get("mentor_id")),
		ProgramSlug: strings.TrimSpace(r.URL.Query().Get("program_slug")),
		Query:       strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:       500,
	})
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"data": items, "total": len(items)})
}

func (h *EvaluationHandler) AdminExportMentorFeedbacksCSV(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	items, err := h.svc.ListAllMentorFeedbacks(r.Context(), evaluation.FeedbackFilter{
		MentorID:    strings.TrimSpace(r.URL.Query().Get("mentor_id")),
		ProgramSlug: strings.TrimSpace(r.URL.Query().Get("program_slug")),
		Query:       strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:       500,
	})
	if err != nil {
		h.error(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="riwayat-feedback-mentor.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Tanggal", "Mentor", "Program Pelatihan", "Peserta", "Penguasaan Materi", "Komunikasi", "Responsivitas", "Skor Keseluruhan", "Catatan Feedback"})
	for _, fb := range items {
		_ = cw.Write([]string{
			fb.UpdatedAt.Format("2006-01-02 15:04"),
			fb.MentorName,
			fb.ProgramTitle,
			fb.UserName,
			strconv.Itoa(fb.MasteryScore),
			strconv.Itoa(fb.CommunicationScore),
			strconv.Itoa(fb.ResponsivenessScore),
			strconv.Itoa(fb.OverallRating),
			fb.FeedbackText,
		})
	}
	cw.Flush()
}
