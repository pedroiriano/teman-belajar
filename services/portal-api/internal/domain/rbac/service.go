package rbac

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"regexp"
	"strings"
	"teman-belajar-api/internal/domain/audit"
	"time"
)

var (
	ErrNotFound      = errors.New("role policy not found")
	ErrSystemRole    = errors.New("system role policy is protected")
	ErrInvalidInput  = errors.New("invalid role input")
	ErrAlreadyExists = errors.New("role policy already exists")
)

var slugRegex = regexp.MustCompile(`[^a-z0-9-]+`)

type Service struct {
	repo      Repository
	auditRepo audit.Repository
}

func NewService(repo Repository, audits ...audit.Repository) *Service {
	svc := &Service{repo: repo}
	if len(audits) > 0 {
		svc.auditRepo = audits[0]
	}
	return svc
}

func (s *Service) List(ctx context.Context) ([]RolePolicy, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*RolePolicy, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateRolePolicyInput, actor ...string) (*RolePolicy, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	if err := validatePolicyUpdate(existing, input); err != nil {
		return nil, err
	}
	if input.Permissions == nil {
		input.Permissions = existing.Permissions
	}

	if err := s.auditAttempt(ctx, actor, "role_policy.update_requested", id); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, input.Permissions, input.Description)
}

func (s *Service) Create(ctx context.Context, input CreateRolePolicyInput, actor ...string) (*RolePolicy, error) {
	name := strings.TrimSpace(input.Name)
	if len(name) < 3 || len(name) > 120 || len(input.Description) > 2000 {
		return nil, fmt.Errorf("%w: name must be at least 3 characters", ErrInvalidInput)
	}

	// Generate slug ID
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = slugRegex.ReplaceAllString(slug, "")
	if slug == "" {
		slug = fmt.Sprintf("custom-role-%d", time.Now().Unix())
	}

	existing, _ := s.repo.GetByID(ctx, slug)
	if existing != nil {
		slug = fmt.Sprintf("%s-%d", slug, time.Now().Unix()%1000)
	}

	perms := input.Permissions
	if len(perms) == 0 && input.TemplateID != "" {
		template, _ := s.repo.GetByID(ctx, input.TemplateID)
		if template != nil {
			perms = make(map[string][]string)
			for k, v := range template.Permissions {
				perms[k] = append([]string(nil), v...)
			}
		}
	}
	if perms == nil {
		perms = map[string][]string{
			"dashboard": {"read"},
			"knowledge": {"read"},
			"news":      {"read"},
		}
	}

	if err := ValidatePermissions(perms); err != nil {
		return nil, err
	}
	policy := RolePolicy{
		ID:          slug,
		Name:        name,
		Description: input.Description,
		IsSystem:    false,
		UserCount:   0,
		Permissions: perms,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.auditAttempt(ctx, actor, "role_policy.create_requested", slug); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, policy)
}

func (s *Service) Delete(ctx context.Context, id string, actor ...string) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsSystem {
		return ErrSystemRole
	}
	if err := s.auditAttempt(ctx, actor, "role_policy.delete_requested", id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) auditAttempt(ctx context.Context, actors []string, action, id string) error {
	if s.auditRepo == nil {
		return nil
	}
	if len(actors) == 0 || actors[0] == "" {
		return ErrInvalidInput
	}
	return s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{ID: uuid.NewString(), ActorUserID: actors[0], Action: action, Module: "roles", TargetType: "role_policy", TargetID: id, Result: "attempt", OccurredAt: time.Now().UTC()})
}
