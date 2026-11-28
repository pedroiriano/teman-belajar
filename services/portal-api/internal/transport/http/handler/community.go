package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"teman-belajar-api/internal/domain/audit"
	"teman-belajar-api/internal/domain/community"
	"teman-belajar-api/internal/transport/http/middleware"
)

type CommunityHandler struct {
	svc       *community.Service
	auditRepo audit.Repository
}

func NewCommunityHandler(svc *community.Service, auditRepo audit.Repository) *CommunityHandler {
	return &CommunityHandler{svc: svc, auditRepo: auditRepo}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *CommunityHandler) actorFromRequest(r *http.Request) (community.Actor, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || strings.TrimSpace(claims.Subject) == "" {
		return community.Actor{}, false
	}
	name := strings.TrimSpace(claims.Name)
	if name == "" {
		name = strings.TrimSpace(claims.PreferredUsername)
	}
	return community.Actor{Subject: claims.Subject, Name: name}, true
}

func (h *CommunityHandler) PublicList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	res, err := h.svc.ListPublicTopics(r.Context(), community.ListFilter{
		Category: q.Get("category"),
		Query:    q.Get("q"),
		Sort:     q.Get("sort"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Daftar diskusi komunitas belum dapat dimuat."})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *CommunityHandler) PublicDetail(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetPublicTopicDetail(r.Context(), r.PathValue("slug"))
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Topik diskusi tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Detail diskusi belum dapat dimuat."})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *CommunityHandler) CreateTopic(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actorFromRequest(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Silakan masuk untuk membuat topik diskusi."})
		return
	}
	var in community.CreateTopicInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "Format permintaan tidak valid."})
		return
	}
	topic, err := h.svc.CreateTopic(r.Context(), in, actor)
	if errors.Is(err, community.ErrValidation) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal menyimpan topik diskusi."})
		return
	}
	writeJSON(w, http.StatusCreated, topic)
}

func (h *CommunityHandler) CreateReply(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actorFromRequest(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Silakan masuk untuk mengirim balasan."})
		return
	}
	var in community.CreateReplyInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24*1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "Format balasan tidak valid."})
		return
	}
	rep, err := h.svc.CreateReply(r.Context(), r.PathValue("slug"), in, actor)
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Topik diskusi tidak ditemukan."})
		return
	}
	if errors.Is(err, community.ErrTopicLocked) {
		writeJSON(w, http.StatusConflict, map[string]string{"detail": err.Error()})
		return
	}
	if errors.Is(err, community.ErrValidation) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal mengirim balasan."})
		return
	}
	writeJSON(w, http.StatusCreated, rep)
}

func (h *CommunityHandler) ToggleVote(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.actorFromRequest(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Silakan masuk untuk memberi tanda membantu."})
		return
	}
	var in community.VoteInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "Format vote tidak valid."})
		return
	}
	res, err := h.svc.ToggleVote(r.Context(), in, actor)
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Konten tidak ditemukan."})
		return
	}
	if errors.Is(err, community.ErrValidation) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal memperbarui tanda membantu."})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *CommunityHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	res, err := h.svc.AdminListTopics(r.Context(), community.ListFilter{
		Category: q.Get("category"),
		Status:   q.Get("status"),
		Query:    q.Get("q"),
		Sort:     q.Get("sort"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal memuat moderasi komunitas."})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *CommunityHandler) AdminDetail(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.AdminGetTopicDetail(r.Context(), r.PathValue("id"))
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Topik tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal memuat detail moderasi topik."})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *CommunityHandler) AdminModerateTopic(w http.ResponseWriter, r *http.Request) {
	actor, _ := h.actorFromRequest(r)
	var in community.ModerateTopicInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "Format moderasi tidak valid."})
		return
	}
	updated, err := h.svc.AdminModerateTopic(r.Context(), r.PathValue("id"), in, actor.Name)
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Topik tidak ditemukan."})
		return
	}
	if errors.Is(err, community.ErrValidation) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal memoderasi topik."})
		return
	}
	if h.auditRepo != nil {
		_ = h.auditRepo.CreateEvent(r.Context(), &audit.AuditEvent{
			ID:          "comm-topic-" + updated.ID + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
			ActorUserID: actor.Subject,
			Action:      "community_topic_moderated",
			Module:      "community",
			TargetType:  "community_topic",
			TargetID:    updated.ID,
			Result:      updated.Status,
			OccurredAt:  time.Now().UTC(),
		})
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *CommunityHandler) AdminModerateReply(w http.ResponseWriter, r *http.Request) {
	actor, _ := h.actorFromRequest(r)
	var in community.ModerateReplyInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024)).Decode(&in); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": "Format moderasi balasan tidak valid."})
		return
	}
	updated, err := h.svc.AdminModerateReply(r.Context(), r.PathValue("id"), in, actor.Name)
	if errors.Is(err, community.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Balasan tidak ditemukan."})
		return
	}
	if errors.Is(err, community.ErrValidation) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"detail": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "Gagal memoderasi balasan."})
		return
	}
	if h.auditRepo != nil {
		_ = h.auditRepo.CreateEvent(r.Context(), &audit.AuditEvent{
			ID:          "comm-reply-" + updated.ID + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
			ActorUserID: actor.Subject,
			Action:      "community_reply_moderated",
			Module:      "community",
			TargetType:  "community_reply",
			TargetID:    updated.ID,
			Result:      updated.Status,
			OccurredAt:  time.Now().UTC(),
		})
	}
	writeJSON(w, http.StatusOK, updated)
}
