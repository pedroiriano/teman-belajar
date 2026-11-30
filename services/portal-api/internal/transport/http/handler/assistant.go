package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"teman-belajar-api/internal/domain/assistant"
	"teman-belajar-api/internal/transport/http/middleware"
)

type AssistantHandler struct {
	svc *assistant.Service
}

func NewAssistantHandler(svc *assistant.Service) *AssistantHandler {
	return &AssistantHandler{svc: svc}
}

func (h *AssistantHandler) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, h.svc.Status(r.Context()))
}

func (h *AssistantHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Question string                  `json:"question"`
		Stream   bool                    `json:"stream"`
		History  []assistant.ChatMessage `json:"history,omitempty"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format permintaan asisten AI tidak valid.")
		return
	}

	clientKey := extractClientIP(r)
	req := assistant.ChatRequest{
		Question:  body.Question,
		History:   body.History,
		ClientKey: clientKey,
	}

	if !body.Stream {
		res, err := h.svc.Ask(r.Context(), req, nil)
		if err != nil {
			h.writeError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		respondJSON(w, http.StatusOK, res)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		res, err := h.svc.Ask(r.Context(), req, nil)
		if err != nil {
			h.writeError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, res)
		return
	}

	trimmed := strings.TrimSpace(body.Question)
	if len([]rune(trimmed)) < 2 || len([]rune(trimmed)) > 600 {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", assistant.ErrValidation.Error())
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	wroteHeader := false
	sendEvent := func(event string, payload any) error {
		if !wroteHeader {
			w.WriteHeader(http.StatusOK)
			wroteHeader = true
		}
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	// Immediately open the SSE stream so browser & proxy receive headers without blocking on cold LLM inference.
	_ = sendEvent("status", map[string]string{"text": "Menyusun jawaban dari seluruh konten Teman Belajar…"})

	res, err := h.svc.Ask(r.Context(), req, func(delta string) error {
		return sendEvent("delta", map[string]string{"text": delta})
	})
	if err != nil {
		if !wroteHeader {
			h.writeError(w, err)
			return
		}
		_ = sendEvent("error", map[string]string{"message": err.Error()})
		return
	}
	_ = sendEvent("done", res)
}

func (h *AssistantHandler) AdminOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := h.svc.AdminOverview(r.Context())
	if err != nil {
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Gagal memuat ringkasan Studio AI.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, ov)
}

func (h *AssistantHandler) AdminSaveSettings(w http.ResponseWriter, r *http.Request) {
	var in assistant.Settings
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format konfigurasi AI tidak valid.")
		return
	}
	actor := actorLabelFromRequest(r)
	saved, err := h.svc.SaveSettings(r.Context(), in, actor)
	if err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, saved)
}

func (h *AssistantHandler) AdminCreateKnowledge(w http.ResponseWriter, r *http.Request) {
	var in assistant.CustomKnowledgeItem
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024))
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format pengetahuan kustom AI tidak valid.")
		return
	}
	created, err := h.svc.CreateCustomKnowledge(r.Context(), in, actorLabelFromRequest(r))
	if err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, created)
}

func (h *AssistantHandler) AdminUpdateKnowledge(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var in assistant.CustomKnowledgeItem
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024))
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format pembaruan pengetahuan AI tidak valid.")
		return
	}
	updated, err := h.svc.UpdateCustomKnowledge(r.Context(), id, in, actorLabelFromRequest(r))
	if err != nil {
		if errors.Is(err, assistant.ErrNotFound) {
			respondProblem(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, updated)
}

func (h *AssistantHandler) AdminDeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := h.svc.DeleteCustomKnowledge(r.Context(), id); err != nil {
		if errors.Is(err, assistant.ErrNotFound) {
			respondProblem(w, http.StatusNotFound, "Not Found", err.Error())
			return
		}
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AssistantHandler) AdminPullModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Model string `json:"model"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024))
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format permintaan unduh model tidak valid.")
		return
	}
	st, err := h.svc.StartPullModel(in.Model)
	if err != nil {
		respondProblem(w, http.StatusConflict, "Pull In Progress / Invalid", err.Error())
		return
	}
	respondJSON(w, http.StatusAccepted, st)
}

func (h *AssistantHandler) AdminClearCache(w http.ResponseWriter, r *http.Request) {
	epoch := h.svc.ClearCache(r.Context())
	respondJSON(w, http.StatusOK, map[string]any{"cleared": true, "cache_epoch": epoch})
}

func (h *AssistantHandler) AdminPlayground(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Question string `json:"question"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	if err := dec.Decode(&in); err != nil {
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", "Format pertanyaan uji coba tidak valid.")
		return
	}
	res, err := h.svc.AdminPlayground(r.Context(), in.Question)
	if err != nil {
		h.writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, res)
}

func actorLabelFromRequest(r *http.Request) string {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return "admin"
	}
	if strings.TrimSpace(claims.PreferredUsername) != "" {
		return claims.PreferredUsername
	}
	if strings.TrimSpace(claims.Email) != "" {
		return claims.Email
	}
	return claims.Subject
}

func (h *AssistantHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, assistant.ErrValidation):
		respondProblem(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
	case errors.Is(err, assistant.ErrRateLimited):
		respondProblem(w, http.StatusTooManyRequests, "Too Many Requests", err.Error())
	default:
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Layanan asisten belajar sedang sibuk.")
	}
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
