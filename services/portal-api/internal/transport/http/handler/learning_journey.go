package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/learningjourney"
	"teman-belajar-api/internal/transport/http/middleware"
)

type LearningJourneyHandler struct {
	svc *learningjourney.Service
}

func NewLearningJourneyHandler(svc *learningjourney.Service) *LearningJourneyHandler {
	return &LearningJourneyHandler{svc: svc}
}

func (h *LearningJourneyHandler) decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Invalid learning journey request body")
		return false
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Trailing data in learning journey request body")
		return false
	}
	return true
}

func (h *LearningJourneyHandler) error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, learningjourney.ErrValidation):
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Learning journey input is invalid")
	case errors.Is(err, learningjourney.ErrForbidden), errors.Is(err, learningjourney.ErrInvalidTransition):
		respondProblem(w, http.StatusForbidden, "Forbidden", "Learning journey operation is not allowed")
	case errors.Is(err, learningjourney.ErrNotFound):
		respondProblem(w, http.StatusNotFound, "Not Found", "Learning journey not found")
	case errors.Is(err, learningjourney.ErrConflict):
		respondProblem(w, http.StatusConflict, "Conflict", "Learning journey conflict or duplicate slug")
	default:
		respondProblem(w, http.StatusInternalServerError, "Internal Server Error", "Learning journey service error")
	}
}

func journeyFilter(r *http.Request) (learningjourney.Filter, error) {
	page, pageSize := 1, 12
	var err error
	if raw := r.URL.Query().Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil || page < 1 {
			return learningjourney.Filter{}, learningjourney.ErrValidation
		}
	}
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		pageSize, err = strconv.Atoi(raw)
		if err != nil || pageSize < 1 || pageSize > 100 {
			return learningjourney.Filter{}, learningjourney.ErrValidation
		}
	}
	return learningjourney.Filter{
		Query:    r.URL.Query().Get("q"),
		Status:   r.URL.Query().Get("status"),
		Academy:  r.URL.Query().Get("academy"),
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (h *LearningJourneyHandler) PublicList(w http.ResponseWriter, r *http.Request) {
	f, err := journeyFilter(r)
	if err != nil {
		h.error(w, err)
		return
	}
	res, err := h.svc.ListPublic(r.Context(), f)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) PublicDetail(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetPublic(r.Context(), r.PathValue("slug"))
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) MyProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	res, err := h.svc.GetProgress(r.Context(), r.PathValue("slug"), learning.FederatedIdentity{Subject: claims.Subject, Email: claims.Email})
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	f, err := journeyFilter(r)
	if err != nil {
		h.error(w, err)
		return
	}
	res, err := h.svc.ListAdmin(r.Context(), f)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) AdminGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := trainingClaims(w, r); !ok {
		return
	}
	res, err := h.svc.GetAdmin(r.Context(), r.PathValue("id"))
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var in learningjourney.Input
	if !h.decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.Create(r.Context(), in, claims.RealmAccess.Roles, claims.Subject)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, res)
}

func (h *LearningJourneyHandler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var in learningjourney.Input
	if !h.decodeBody(w, r, &in) {
		return
	}
	res, err := h.svc.Update(r.Context(), r.PathValue("id"), in, claims.RealmAccess.Roles, claims.Subject)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}

func (h *LearningJourneyHandler) AdminTransition(w http.ResponseWriter, r *http.Request) {
	claims, ok := trainingClaims(w, r)
	if !ok {
		return
	}
	var body struct {
		Status learningjourney.Status `json:"status"`
	}
	if !h.decodeBody(w, r, &body) {
		return
	}
	res, err := h.svc.Transition(r.Context(), r.PathValue("id"), body.Status, claims.RealmAccess.Roles, claims.Subject)
	if err != nil {
		h.error(w, err)
		return
	}
	respondJSON(w, http.StatusOK, res)
}
