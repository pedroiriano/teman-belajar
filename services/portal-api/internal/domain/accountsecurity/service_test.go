package accountsecurity

import (
	"context"
	"errors"
	"teman-belajar-api/internal/domain/audit"
	"testing"
	"time"
)

const adminID = "11111111-1111-4111-8111-111111111111"
const learnerID = "22222222-2222-4222-8222-222222222222"

type testStore struct {
	leases           []Lease
	pending, blocked bool
	revoked          bool
}

func (m *testStore) Lock(_ context.Context, _ string, f func() error) error { return f() }
func (m *testStore) Leases(context.Context, string) ([]Lease, error)        { return m.leases, nil }
func (m *testStore) AddLease(_ context.Context, v Lease) error {
	m.leases = append(m.leases, v)
	return nil
}
func (m *testStore) SetLeaseState(_ context.Context, id, state string) error {
	for i := range m.leases {
		if m.leases[i].ID == id {
			m.leases[i].State = state
		}
	}
	return nil
}
func (m *testStore) DueLeases(context.Context) ([]Lease, error) { return m.leases, nil }
func (m *testStore) Revoke(_ context.Context, _ string, b bool, _ string) error {
	m.revoked = true
	m.pending = true
	m.blocked = m.blocked || b
	return nil
}
func (m *testStore) SetBlocked(_ context.Context, _ string, b bool) error { m.blocked = b; return nil }
func (m *testStore) CompleteRevocation(context.Context, string) error     { m.pending = false; return nil }
func (m *testStore) CurrentRevocation(_ context.Context, id string) (Revocation, bool, error) {
	return Revocation{id, m.blocked}, m.pending, nil
}
func (m *testStore) PendingRevocations(context.Context) ([]Revocation, error) {
	if m.pending {
		return []Revocation{{learnerID, m.blocked}}, nil
	}
	return nil, nil
}
func (m *testStore) RevocationPending(context.Context, string) (bool, error) { return m.pending, nil }
func (m *testStore) CheckSession(_ context.Context, _ string, _ int64, r []string) ([]string, error) {
	return r, nil
}

type testProvider struct {
	roles      []string
	logoutFail bool
	changes    int
	emailCalls int
	removed    string
	disabled   bool
}

func (m *testProvider) User(_ context.Context, id string) (User, error) {
	roles := m.roles
	if id == adminID {
		roles = []string{"Portal Administrator"}
	}
	return User{ID: id, Username: "fixture", Enabled: true, Roles: roles, DirectRoles: roles}, nil
}
func (m *testProvider) Credentials(context.Context, string) ([]Credential, error) { return nil, nil }
func (m *testProvider) Features(context.Context) (Features, error)                { return Features{OTP: true}, nil }
func (m *testProvider) SetEnabled(_ context.Context, _ string, b bool) error {
	m.disabled = !b
	return nil
}
func (m *testProvider) Logout(context.Context, string) error {
	if m.logoutFail {
		return ErrUnavailable
	}
	return nil
}
func (m *testProvider) RequiredAction(context.Context, string, string) error { return nil }
func (m *testProvider) SendEmail(context.Context, string, string) error      { m.emailCalls++; return nil }
func (m *testProvider) ChangeRole(_ context.Context, _ string, r string, add bool) error {
	m.changes++
	if !add {
		m.removed = r
	}
	return nil
}

type testPolicy struct{}

func (testPolicy) Allows(context.Context, []string, string, string) (bool, error) { return true, nil }

type testAudit struct{}

func (testAudit) CreateEvent(context.Context, *audit.AuditEvent) error { return nil }
func fixture() (*Service, *testStore, *testProvider) {
	store := &testStore{}
	provider := &testProvider{}
	return NewService(store, provider, nil, testPolicy{}, testAudit{}), store, provider
}
func TestOffboardingBlocksBeforeExternalCleanupAndRetries(t *testing.T) {
	svc, store, provider := fixture()
	provider.logoutFail = true
	err := svc.Action(context.Background(), Actor{adminID, []string{"Portal Administrator"}}, learnerID, "offboard")
	if !errors.Is(err, ErrUnavailable) || !store.blocked || !store.pending || !provider.disabled {
		t.Fatal("offboarding failed open")
	}
	provider.logoutFail = false
	if err = svc.Reconcile(context.Background()); err != nil || store.pending {
		t.Fatal("pending cleanup was not retried")
	}
}
func TestTemporaryAccessRejectsPermanentAndProtectedRoles(t *testing.T) {
	svc, store, provider := fixture()
	actor := Actor{adminID, []string{"Portal Administrator"}}
	for _, role := range []string{"Super Administrator", "Portal Administrator", "LMS Administrator"} {
		if _, err := svc.Grant(context.Background(), actor, learnerID, role, time.Now().Add(time.Hour)); !errors.Is(err, ErrInvalid) {
			t.Fatal("protected temporary grant accepted")
		}
	}
	provider.roles = []string{"Reviewer"}
	if _, err := svc.Grant(context.Background(), actor, learnerID, "Reviewer", time.Now().Add(time.Hour)); !errors.Is(err, ErrConflict) || len(store.leases) != 0 || provider.changes != 0 {
		t.Fatal("permanent role was converted to a lease")
	}
}
func TestExpiredLeaseRemovesOnlyLeasedRole(t *testing.T) {
	svc, store, provider := fixture()
	store.leases = []Lease{{ID: "33333333-3333-4333-8333-333333333333", Subject: learnerID, Role: "Reviewer", ExpiresAt: time.Now().Add(-time.Minute), State: "active", Actor: adminID}}
	provider.roles = []string{"Learner", "Reviewer"}
	if err := svc.Reconcile(context.Background()); err != nil || provider.removed != "Reviewer" || store.leases[0].State != "revoked" || !store.revoked {
		t.Fatal("lease expiry did not revoke exactly its own role")
	}
}
func TestAccountSafetyAndEmailPrerequisite(t *testing.T) {
	svc, store, provider := fixture()
	admin := Actor{adminID, []string{"Portal Administrator"}}
	if err := svc.Action(context.Background(), admin, adminID, "offboard"); !errors.Is(err, ErrConflict) {
		t.Fatal("self offboarding allowed")
	}
	if err := svc.Action(context.Background(), Actor{learnerID, []string{"Learner"}}, adminID, "revoke"); !errors.Is(err, ErrForbidden) {
		t.Fatal("learner administration allowed")
	}
	if err := svc.Action(context.Background(), admin, learnerID, "verify_email"); !errors.Is(err, ErrUnavailable) || provider.emailCalls != 0 {
		t.Fatal("email sent without SMTP")
	}
	store.leases = []Lease{{State: "active"}}
	if err := svc.Roles(context.Background(), admin, learnerID, []string{"Learner"}); !errors.Is(err, ErrConflict) {
		t.Fatal("permanent role writes raced active leases")
	}
}
