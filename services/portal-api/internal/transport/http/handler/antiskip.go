package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"teman-belajar-api/internal/domain/antiskip"
	"teman-belajar-api/internal/transport/http/middleware"
)

type AntiSkipHandler struct{ svc *antiskip.Service }

func NewAntiSkipHandler(svc *antiskip.Service) *AntiSkipHandler { return &AntiSkipHandler{svc: svc} }

func (h *AntiSkipHandler) GetState(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	st, err := h.svc.GetState(r.Context(), claims.Subject, r.PathValue("targetType"), r.PathValue("targetId"))
	if err != nil {
		if errors.Is(err, antiskip.ErrValidation) {
			respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Invalid media watch target")
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Unable to load media watch progress")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, st)
}

func (h *AntiSkipHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		respondProblem(w, http.StatusUnauthorized, "Unauthorized", "Missing validated identity")
		return
	}
	var in antiskip.HeartbeatInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Invalid heartbeat payload")
		return
	}
	st, err := h.svc.RecordHeartbeat(r.Context(), claims.Subject, in)
	if err != nil {
		if errors.Is(err, antiskip.ErrValidation) {
			respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Invalid media watch heartbeat")
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Unable to record media watch heartbeat")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	respondJSON(w, http.StatusOK, st)
}
