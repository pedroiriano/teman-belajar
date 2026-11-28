package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"teman-belajar-api/internal/transport/http/middleware"
	"time"

	"teman-belajar-api/internal/domain/rbac"
)

type RBACHandler struct {
	svc *rbac.Service
}

func NewRBACHandler(svc *rbac.Service) *RBACHandler {
	return &RBACHandler{svc: svc}
}

// List handles GET /api/v1/admin/rbac/roles
func (h *RBACHandler) List(w http.ResponseWriter, r *http.Request) {
	if !rbacAdministrator(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	policies, err := h.svc.List(r.Context())
	if err != nil {
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Failed to list role policies")
		return
	}
	respondJSON(w, http.StatusOK, policies)
}

// Get handles GET /api/v1/admin/rbac/roles/{id}
func (h *RBACHandler) Get(w http.ResponseWriter, r *http.Request) {
	if !rbacAdministrator(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 5 {
			id = parts[4]
		}
	}

	policy, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, rbac.ErrInvalidInput) || errors.Is(err, rbac.ErrSystemRole) {
			respondProblem(w, 422, "Validation Error", err.Error())
			return
		}
		if errors.Is(err, rbac.ErrNotFound) {
			respondProblem(w, http.StatusNotFound, "Not Found", "Role policy not found")
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Failed to get role policy")
		return
	}

	respondJSON(w, http.StatusOK, policy)
}

// Update handles PUT /api/v1/admin/rbac/roles/{id}
func (h *RBACHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !rbacAdministrator(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 5 {
			id = parts[4]
		}
	}

	var input rbac.UpdateRolePolicyInput
	if err := decodeRolePolicy(w, r, &input); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Invalid JSON payload")
		return
	}

	policy, err := h.svc.Update(r.Context(), id, input, rbacActor(r))
	if err != nil {
		if errors.Is(err, rbac.ErrInvalidInput) || errors.Is(err, rbac.ErrSystemRole) {
			respondProblem(w, 422, "Validation Error", err.Error())
			return
		}
		if errors.Is(err, rbac.ErrNotFound) {
			respondProblem(w, http.StatusNotFound, "Not Found", "Role policy not found")
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Failed to update role policy")
		return
	}

	respondJSON(w, http.StatusOK, policy)
}

// Create handles POST /api/v1/admin/rbac/roles
func (h *RBACHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !rbacAdministrator(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	var input rbac.CreateRolePolicyInput
	if err := decodeRolePolicy(w, r, &input); err != nil {
		respondProblem(w, http.StatusBadRequest, "Bad Request", "Invalid JSON payload")
		return
	}

	policy, err := h.svc.Create(r.Context(), input, rbacActor(r))
	if err != nil {
		if errors.Is(err, rbac.ErrInvalidInput) {
			respondProblem(w, http.StatusBadRequest, "Bad Request", err.Error())
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Failed to create role policy")
		return
	}

	respondJSON(w, http.StatusCreated, policy)
}

// Delete handles DELETE /api/v1/admin/rbac/roles/{id}
func (h *RBACHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !rbacAdministrator(w, r) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 5 {
			id = parts[4]
		}
	}

	err := h.svc.Delete(r.Context(), id, rbacActor(r))
	if err != nil {
		if errors.Is(err, rbac.ErrSystemRole) {
			respondProblem(w, http.StatusForbidden, "Forbidden", "Cannot delete system roles")
			return
		}
		if errors.Is(err, rbac.ErrInvalidInput) || errors.Is(err, rbac.ErrSystemRole) {
			respondProblem(w, 422, "Validation Error", err.Error())
			return
		}
		if errors.Is(err, rbac.ErrNotFound) {
			respondProblem(w, http.StatusNotFound, "Not Found", "Role policy not found")
			return
		}
		respondProblem(w, http.StatusInternalServerError, "Internal Error", "Failed to delete role policy")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Role policy deleted successfully"})
}

func rbacAdministrator(w http.ResponseWriter, r *http.Request) bool {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.Subject == "" {
		respondProblem(w, 401, "Unauthorized", "Identitas terverifikasi diperlukan")
		return false
	}
	if !rbac.IsAdministrator(claims.RealmAccess.Roles) {
		respondProblem(w, 403, "Forbidden", "Hanya Administrator dapat mengelola hak akses")
		return false
	}
	return true
}
func decodeRolePolicy(w http.ResponseWriter, r *http.Request, input any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return rbac.ErrInvalidInput
	}
	return nil
}

func rbacActor(r *http.Request) string {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	return claims.Subject
}
