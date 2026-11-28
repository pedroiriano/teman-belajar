package rbac

import (
	"context"
	"errors"
	"teman-belajar-api/internal/domain/audit"
	"testing"
)

func TestPermissionsRejectUnknownAndRecoveryLockout(t *testing.T) {
	for _, permissions := range []map[string][]string{{"unknown": {"read"}}, {"news": {"root"}}, {"news": {"read", "read"}}} {
		if !errors.Is(ValidatePermissions(permissions), ErrInvalidInput) {
			t.Fatal("invalid permission accepted")
		}
	}
	protected := &RolePolicy{ID: "super-administrator"}
	if !errors.Is(validatePolicyUpdate(protected, UpdateRolePolicyInput{Permissions: map[string][]string{}}), ErrSystemRole) {
		t.Fatal("super authority could be removed")
	}
	admin := &RolePolicy{ID: "portal-administrator"}
	if !errors.Is(validatePolicyUpdate(admin, UpdateRolePolicyInput{Permissions: map[string][]string{"roles": {"read"}}}), ErrInvalidInput) {
		t.Fatal("recovery lockout accepted")
	}
	if err := validatePolicyUpdate(admin, UpdateRolePolicyInput{Permissions: map[string][]string{"users": {"read", "edit"}, "roles": {"read", "edit"}}}); err != nil {
		t.Fatal(err)
	}
}
func TestEffectivePermissionsUseTrustedRoleAndSystemPolicy(t *testing.T) {
	svc := NewService(&mockRBACRepo{policies: []RolePolicy{{Name: "Content Editor", IsSystem: true, Permissions: map[string][]string{"news": {"read", "edit"}}}, {Name: "Content Editor", IsSystem: false, Permissions: map[string][]string{"news": {"publish"}}}}})
	for _, tc := range []struct {
		roles  []string
		action string
		want   bool
	}{{[]string{"Content Editor"}, "edit", true}, {[]string{"Content Editor"}, "publish", false}, {[]string{"Learner"}, "edit", false}, {[]string{"Super Administrator"}, "publish", true}} {
		got, err := svc.Allows(context.Background(), tc.roles, "news", tc.action)
		if err != nil || got != tc.want {
			t.Fatalf("%v/%s: got %v %v", tc.roles, tc.action, got, err)
		}
	}
}

type failingPolicyAudit struct{}

func (failingPolicyAudit) CreateEvent(context.Context, *audit.AuditEvent) error {
	return errors.New("audit unavailable")
}
func TestPolicyMutationRequiresAudit(t *testing.T) {
	repo := &mockRBACRepo{}
	svc := NewService(repo, failingPolicyAudit{})
	_, err := svc.Create(context.Background(), CreateRolePolicyInput{Name: "Test Template"}, "actor")
	if err == nil || len(repo.policies) != 0 {
		t.Fatal("unaudited mutation accepted")
	}
}
