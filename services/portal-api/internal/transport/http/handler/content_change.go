package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	cc "teman-belajar-api/internal/domain/contentchange"
	"teman-belajar-api/internal/transport/http/middleware"
	"time"
)

type ContentChangeHandler struct{ svc *cc.Service }

func NewContentChangeHandler(svc *cc.Service) *ContentChangeHandler {
	return &ContentChangeHandler{svc: svc}
}
func contentChangeActor(w http.ResponseWriter, r *http.Request) (cc.Actor, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.Subject == "" {
		respondProblem(w, 401, "Unauthorized", "Missing validated identity")
		return cc.Actor{}, false
	}
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}
	return cc.Actor{Subject: claims.Subject, Name: name, Roles: claims.RealmAccess.Roles}, true
}
func contentChangeError(w http.ResponseWriter, err error) {
	status := 500
	detail := "Permintaan perubahan belum dapat diproses."
	switch {
	case errors.Is(err, cc.ErrInvalid):
		status = 422
		detail = "Data permintaan tidak valid. Periksa konten, kolom, rincian dan alasan."
	case errors.Is(err, cc.ErrForbidden):
		status = 403
		detail = "Akses ditolak. Persetujuan memerlukan Portal Administrator; catatan keputusan wajib."
	case errors.Is(err, cc.ErrNotFound):
		status = 404
		detail = "Konten atau permintaan tidak ditemukan."
	case errors.Is(err, cc.ErrConflict):
		status = 409
		detail = "Permintaan sudah aktif atau berubah. Muat ulang sebelum mencoba lagi."
	}
	respondProblem(w, status, http.StatusText(status), detail)
}
func contentChangeDecode(w http.ResponseWriter, r *http.Request, v any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(v) != nil {
		contentChangeError(w, cc.ErrInvalid)
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		contentChangeError(w, cc.ErrInvalid)
		return false
	}
	return true
}
func contentChangeNumber(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return -1
	}
	return n
}
func (h *ContentChangeHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	a, ok := contentChangeActor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	result, err := h.svc.List(r.Context(), cc.Filter{EntityType: q.Get("entity_type"), EntityID: q.Get("entity_id"), Status: q.Get("status"), Page: contentChangeNumber(r, "page", 1), PageSize: contentChangeNumber(r, "page_size", 20)}, a)
	if err != nil {
		contentChangeError(w, err)
		return
	}
	respondJSON(w, 200, result)
}
func (h *ContentChangeHandler) Targets(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	a, ok := contentChangeActor(w, r)
	if !ok {
		return
	}
	items, err := h.svc.Targets(r.Context(), r.URL.Query().Get("entity_type"), r.URL.Query().Get("q"), contentChangeNumber(r, "page", 1), a)
	if err != nil {
		contentChangeError(w, err)
		return
	}
	respondJSON(w, 200, map[string]any{"data": items})
}
func (h *ContentChangeHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	a, ok := contentChangeActor(w, r)
	if !ok {
		return
	}
	var in cc.Input
	if !contentChangeDecode(w, r, &in) {
		return
	}
	item, err := h.svc.Create(r.Context(), in, a)
	if err != nil {
		contentChangeError(w, err)
		return
	}
	respondJSON(w, 201, item)
}
func (h *ContentChangeHandler) Detail(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	a, ok := contentChangeActor(w, r)
	if !ok {
		return
	}
	item, events, err := h.svc.Detail(r.Context(), r.PathValue("id"), a)
	if err != nil {
		contentChangeError(w, err)
		return
	}
	respondJSON(w, 200, map[string]any{"request": item, "events": events})
}
func (h *ContentChangeHandler) Decide(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	a, ok := contentChangeActor(w, r)
	if !ok {
		return
	}
	var in cc.Decision
	if !contentChangeDecode(w, r, &in) {
		return
	}
	item, err := h.svc.Decide(r.Context(), r.PathValue("id"), in, a)
	if err != nil {
		contentChangeError(w, err)
		return
	}
	respondJSON(w, 200, item)
}
