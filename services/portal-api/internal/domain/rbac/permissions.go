package rbac

import (
	"context"
	"fmt"
	"strings"
)

var permissionModules = map[string]bool{"dashboard": true, "knowledge": true, "news": true, "announcements": true, "faqs": true, "training-programs": true, "microlearning": true, "learning-paths": true, "workflow": true, "review-queue": true, "schedule": true, "statistics": true, "users": true, "roles": true, "platform-configuration": true, "integration-health": true, "moodle-events": true, "audit": true, "media": true, "media-gallery": true, "knowledge-hierarchy": true, "taxonomy": true, "notifications": true, "webinars": true, "banners": true, "reports": true, "recommendations": true, "content-change-requests": true, "enrollments": true, "course-reviews": true}
var permissionActions = map[string]bool{"read": true, "create": true, "edit": true, "review": true, "publish": true, "delete": true}

func ValidatePermissions(permissions map[string][]string) error {
	if len(permissions) > len(permissionModules) {
		return ErrInvalidInput
	}
	for module, actions := range permissions {
		if !permissionModules[module] || len(actions) > 6 {
			return fmt.Errorf("%w: unknown module or action", ErrInvalidInput)
		}
		seen := map[string]bool{}
		for _, action := range actions {
			if !permissionActions[action] || seen[action] {
				return ErrInvalidInput
			}
			seen[action] = true
		}
	}
	return nil
}
func IsAdministrator(roles []string) bool {
	for _, role := range roles {
		if role == "Portal Administrator" || role == "Super Administrator" {
			return true
		}
	}
	return false
}
func (s *Service) Allows(ctx context.Context, roles []string, module, action string) (bool, error) {
	// Existing trusted Super Administrator remains the recovery authority.
	for _, role := range roles {
		if role == "Super Administrator" {
			return true, nil
		}
	}
	policies, err := s.repo.List(ctx)
	if err != nil {
		return false, err
	}
	for _, policy := range policies {
		if !policy.IsSystem {
			continue
		}
		matched := false
		for _, role := range roles {
			if role == policy.Name {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		for _, permission := range policy.Permissions[module] {
			if permission == action {
				return true, nil
			}
		}
	}
	return false, nil
}
func validatePolicyUpdate(existing *RolePolicy, input UpdateRolePolicyInput) error {
	if input.Description != nil && len(strings.TrimSpace(*input.Description)) > 2000 {
		return ErrInvalidInput
	}
	if input.Permissions == nil {
		return nil
	}
	if err := ValidatePermissions(input.Permissions); err != nil {
		return err
	}
	if existing.ID == "super-administrator" {
		return ErrSystemRole
	}
	if existing.ID == "portal-administrator" {
		for _, module := range []string{"users", "roles"} {
			for _, action := range []string{"read", "edit"} {
				found := false
				for _, permission := range input.Permissions[module] {
					if permission == action {
						found = true
					}
				}
				if !found {
					return fmt.Errorf("%w: administrator recovery access cannot be removed", ErrInvalidInput)
				}
			}
		}
	}
	return nil
}
