package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	as "teman-belajar-api/internal/domain/accountsecurity"
	"teman-belajar-api/internal/transport/http/middleware"
	"time"
)

type AccountSecurityHandler struct {
	svc     *as.Service
	limiter *notificationActionLimiter
}

func NewAccountSecurityHandler(svc *as.Service) *AccountSecurityHandler {
	return &AccountSecurityHandler{svc, newNotificationActionLimiter(12, time.Minute)}
}
func accountActor(r *http.Request) as.Actor {
	c, _ := middleware.ClaimsFromContext(r.Context())
	return as.Actor{Subject: c.Subject, Roles: c.RealmAccess.Roles}
}
func accountProblem(w http.ResponseWriter, err error) {
	status := 503
	detail := "Layanan akun belum tersedia; permintaan tercatat yang tertunda akan dicoba kembali. Muat ulang status akun."
	switch {
	case errors.Is(err, as.ErrInvalid):
		status = 422
		detail = "Periksa ID, peran, dan tanggal akses (15 menit hingga 90 hari)."
	case errors.Is(err, as.ErrForbidden):
		status = 403
		detail = "Kewenangan akun tidak mengizinkan tindakan ini."
	case errors.Is(err, as.ErrConflict):
		status = 409
		detail = "Akun/peran tidak tersedia, peran sudah diberikan permanen, atau masih memiliki akses sementara aktif. Muat ulang sebelum mencoba."
	}
	respondProblem(w, status, http.StatusText(status), detail)
}
func (h *AccountSecurityHandler) Features(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	data, err := h.svc.Features(ctx)
	if err != nil {
		accountProblem(w, err)
		return
	}
	respondJSON(w, 200, data)
}
func (h *AccountSecurityHandler) Session(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, 200, map[string]bool{"active": true})
}
func (h *AccountSecurityHandler) State(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	a := accountActor(r)
	target := r.PathValue("id")
	if target == "" {
		target = a.Subject
	}
	data, err := h.svc.State(ctx, a, target)
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		accountProblem(w, err)
		return
	}
	respondJSON(w, 200, data)
}
func accountDecode(w http.ResponseWriter, r *http.Request, input any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return as.ErrInvalid
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return as.ErrInvalid
	}
	return nil
}
func (h *AccountSecurityHandler) Mutate(w http.ResponseWriter, r *http.Request) {
	a := accountActor(r)
	w.Header().Set("Cache-Control", "no-store")
	if ok, retry := h.limiter.allow(a.Subject); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retry))
		respondProblem(w, 429, "Too Many Requests", "Tunggu sebelum mengirim permintaan keamanan berikutnya.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	var input struct {
		Action  string    `json:"action"`
		Role    string    `json:"role"`
		Expires time.Time `json:"expires_at"`
		LeaseID string    `json:"lease_id"`
		Roles   []string  `json:"roles"`
	}
	if err := accountDecode(w, r, &input); err != nil {
		accountProblem(w, err)
		return
	}
	target := r.PathValue("id")
	var err error
	var result any = map[string]bool{"success": true}
	switch input.Action {
	case "grant_temporary":
		result, err = h.svc.Grant(ctx, a, target, input.Role, input.Expires)
	case "revoke_temporary":
		err = h.svc.CancelGrant(ctx, a, target, input.LeaseID)
	case "set_roles":
		err = h.svc.Roles(ctx, a, target, input.Roles)
	default:
		err = h.svc.Action(ctx, a, target, input.Action)
	}
	if err != nil {
		accountProblem(w, err)
		return
	}
	respondJSON(w, 200, result)
}
