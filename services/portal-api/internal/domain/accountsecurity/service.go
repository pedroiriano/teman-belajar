package accountsecurity

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"teman-belajar-api/internal/domain/audit"
	"time"
)

var (
	ErrInvalid     = errors.New("invalid account security input")
	ErrForbidden   = errors.New("account security access denied")
	ErrConflict    = errors.New("account security conflict")
	ErrUnavailable = errors.New("account provider unavailable")
	ErrRevoked     = errors.New("account session revoked")
)

type Actor struct {
	Subject string
	Roles   []string
}
type User struct {
	ID              string   `json:"id"`
	Username        string   `json:"username"`
	Enabled         bool     `json:"enabled"`
	EmailVerified   bool     `json:"email_verified"`
	RequiredActions []string `json:"required_actions"`
	Roles           []string `json:"roles"`
	DirectRoles     []string `json:"direct_roles"`
}
type Credential struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}
type Features struct {
	OTP           bool `json:"otp"`
	Passkey       bool `json:"passkey"`
	Email         bool `json:"email"`
	ResetPassword bool `json:"reset_password"`
}
type Lease struct {
	ID        string    `json:"id"`
	Subject   string    `json:"subject"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
	State     string    `json:"state"`
	Actor     string    `json:"actor"`
}
type Revocation struct {
	Subject string
	Blocked bool
}
type State struct {
	User              User         `json:"user"`
	Credentials       []Credential `json:"credentials"`
	Leases            []Lease      `json:"leases"`
	RevocationPending bool         `json:"revocation_pending"`
	Features          Features     `json:"features"`
}
type Provider interface {
	User(context.Context, string) (User, error)
	Credentials(context.Context, string) ([]Credential, error)
	Features(context.Context) (Features, error)
	SetEnabled(context.Context, string, bool) error
	Logout(context.Context, string) error
	RequiredAction(context.Context, string, string) error
	SendEmail(context.Context, string, string) error
	ChangeRole(context.Context, string, string, bool) error
}
type MoodleSessions interface {
	RevokeAccountSessions(context.Context, string, string) error
}
type Policies interface {
	Allows(context.Context, []string, string, string) (bool, error)
}
type Store interface {
	Lock(context.Context, string, func() error) error
	Leases(context.Context, string) ([]Lease, error)
	AddLease(context.Context, Lease) error
	SetLeaseState(context.Context, string, string) error
	DueLeases(context.Context) ([]Lease, error)
	Revoke(context.Context, string, bool, string) error
	SetBlocked(context.Context, string, bool) error
	CompleteRevocation(context.Context, string) error
	CurrentRevocation(context.Context, string) (Revocation, bool, error)
	PendingRevocations(context.Context) ([]Revocation, error)
	RevocationPending(context.Context, string) (bool, error)
	CheckSession(context.Context, string, int64, []string) ([]string, error)
}
type Service struct {
	store    Store
	provider Provider
	moodle   MoodleSessions
	policies Policies
	audit    audit.Repository
	now      func() time.Time
}

func NewService(store Store, provider Provider, moodle MoodleSessions, policies Policies, audits audit.Repository) *Service {
	return &Service{store: store, provider: provider, moodle: moodle, policies: policies, audit: audits, now: func() time.Time { return time.Now().UTC() }}
}

var Roles = []string{"Guest", "Learner", "Instructor", "Content Editor", "Reviewer", "Course Manager", "Portal Administrator", "LMS Administrator", "Auditor", "Super Administrator"}
var TemporaryRoles = []string{"Learner", "Instructor", "Content Editor", "Reviewer", "Course Manager", "Auditor"}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
func validID(id string) bool {
	u, e := uuid.Parse(id)
	return e == nil && u.String() == id && u != uuid.Nil
}
func administrator(roles []string) bool {
	return contains(roles, "Portal Administrator") || contains(roles, "Super Administrator")
}
func (s *Service) authorize(ctx context.Context, a Actor, action string) error {
	if !validID(a.Subject) || !administrator(a.Roles) {
		return ErrForbidden
	}
	user, err := s.provider.User(ctx, a.Subject)
	if err != nil {
		return err
	}
	if !user.Enabled || !administrator(user.Roles) {
		return ErrForbidden
	}
	allowed, err := s.policies.Allows(ctx, user.Roles, "users", action)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}
func (s *Service) record(ctx context.Context, actor, target, event, result string) error {
	return s.audit.CreateEvent(ctx, &audit.AuditEvent{ID: uuid.NewString(), ActorUserID: actor, Action: event, Module: "users", TargetType: "account", TargetID: target, Result: result, OccurredAt: s.now()})
}
func (s *Service) Features(ctx context.Context) (Features, error) { return s.provider.Features(ctx) }
func (s *Service) State(ctx context.Context, a Actor, target string) (State, error) {
	if !validID(target) {
		return State{}, ErrInvalid
	}
	if a.Subject != target {
		if err := s.authorize(ctx, a, "read"); err != nil {
			return State{}, err
		}
	}
	user, err := s.provider.User(ctx, target)
	if err != nil {
		return State{}, err
	}
	credentials, err := s.provider.Credentials(ctx, target)
	if err != nil {
		return State{}, err
	}
	leases, err := s.store.Leases(ctx, target)
	if err != nil {
		return State{}, err
	}
	pending, err := s.store.RevocationPending(ctx, target)
	if err != nil {
		return State{}, err
	}
	features, err := s.provider.Features(ctx)
	if err != nil {
		return State{}, err
	}
	return State{user, credentials, leases, pending, features}, nil
}
func (s *Service) Action(ctx context.Context, a Actor, target, action string) error {
	if !validID(target) {
		return ErrInvalid
	}
	if err := s.authorize(ctx, a, "edit"); err != nil {
		return err
	}
	if action == "offboard" && target == a.Subject {
		return ErrConflict
	}
	switch action {
	case "revoke", "offboard", "enable", "require_mfa", "verify_email", "reset_password":
	default:
		return ErrInvalid
	}
	if err := s.record(ctx, a.Subject, target, "account."+action+"_requested", "attempt"); err != nil {
		return err
	}
	return s.store.Lock(ctx, target, func() error {
		switch action {
		case "verify_email", "reset_password":
			features, err := s.provider.Features(ctx)
			if err != nil {
				return err
			}
			if !features.Email || action == "reset_password" && !features.ResetPassword {
				return ErrUnavailable
			}
			return s.provider.SendEmail(ctx, target, action)
		case "require_mfa":
			if err := s.provider.RequiredAction(ctx, target, "CONFIGURE_TOTP"); err != nil {
				return err
			}
			fallthrough
		case "revoke", "offboard":
			if err := s.store.Revoke(ctx, target, action == "offboard", action); err != nil {
				return err
			}
			return s.completeRevocation(ctx, Revocation{target, action == "offboard"})
		case "enable":
			if err := s.provider.SetEnabled(ctx, target, true); err != nil {
				return err
			}
			return s.store.SetBlocked(ctx, target, false)
		}
		return ErrInvalid
	})
}
func (s *Service) completeRevocation(ctx context.Context, item Revocation) error {
	var pending bool
	var err error
	item, pending, err = s.store.CurrentRevocation(ctx, item.Subject)
	if err != nil {
		return err
	}
	if !pending {
		return nil
	}
	user, err := s.provider.User(ctx, item.Subject)
	if err != nil {
		return err
	}
	if item.Blocked {
		if err = s.provider.SetEnabled(ctx, item.Subject, false); err != nil {
			return err
		}
	}
	if err = s.provider.Logout(ctx, item.Subject); err != nil {
		return err
	}
	if s.moodle != nil {
		if err = s.moodle.RevokeAccountSessions(ctx, item.Subject, user.Username); err != nil {
			return err
		}
	}
	return s.store.CompleteRevocation(ctx, item.Subject)
}
func (s *Service) Grant(ctx context.Context, a Actor, target, role string, expires time.Time) (Lease, error) {
	if !validID(target) || !contains(TemporaryRoles, role) || !expires.After(s.now().Add(15*time.Minute)) || expires.After(s.now().Add(90*24*time.Hour)) {
		return Lease{}, ErrInvalid
	}
	if target == a.Subject {
		return Lease{}, ErrConflict
	}
	if err := s.authorize(ctx, a, "edit"); err != nil {
		return Lease{}, err
	}
	lease := Lease{uuid.NewString(), target, role, expires.UTC(), "pending", a.Subject}
	err := s.store.Lock(ctx, target, func() error {
		user, err := s.provider.User(ctx, target)
		if err != nil {
			return err
		}
		if !user.Enabled || contains(user.Roles, role) {
			return ErrConflict
		}
		current, err := s.store.Leases(ctx, target)
		if err != nil {
			return err
		}
		for _, item := range current {
			if item.Role == role && item.State != "revoked" {
				return ErrConflict
			}
		}
		if err = s.record(ctx, a.Subject, target, "account.temporary_access_requested", "attempt"); err != nil {
			return err
		}
		if err = s.store.AddLease(ctx, lease); err != nil {
			return err
		}
		if err = s.processLease(ctx, lease); err != nil {
			return err
		}
		lease.State = "active"
		return nil
	})
	return lease, err
}
func (s *Service) CancelGrant(ctx context.Context, a Actor, target, id string) error {
	if !validID(target) || !validID(id) {
		return ErrInvalid
	}
	if err := s.authorize(ctx, a, "edit"); err != nil {
		return err
	}
	return s.store.Lock(ctx, target, func() error {
		leases, err := s.store.Leases(ctx, target)
		if err != nil {
			return err
		}
		for _, item := range leases {
			if item.ID == id && item.State != "revoked" {
				if err = s.record(ctx, a.Subject, target, "account.temporary_access_revoke_requested", "attempt"); err != nil {
					return err
				}
				if err = s.store.SetLeaseState(ctx, item.ID, "revoking"); err != nil {
					return err
				}
				item.State = "revoking"
				return s.processLease(ctx, item)
			}
		}
		return ErrConflict
	})
}
func (s *Service) processLease(ctx context.Context, item Lease) error {
	revoke := item.State == "revoking" || !item.ExpiresAt.After(s.now())
	if revoke {
		if err := s.store.SetLeaseState(ctx, item.ID, "revoking"); err != nil {
			return err
		}
	}
	if err := s.provider.ChangeRole(ctx, item.Subject, item.Role, !revoke); err != nil {
		return err
	}
	if err := s.store.Revoke(ctx, item.Subject, false, "access_changed"); err != nil {
		return err
	}
	if err := s.completeRevocation(ctx, Revocation{item.Subject, false}); err != nil {
		return err
	}
	state := "active"
	if revoke {
		state = "revoked"
	}
	return s.store.SetLeaseState(ctx, item.ID, state)
}
func (s *Service) Roles(ctx context.Context, a Actor, target string, roles []string) error {
	if !validID(target) || len(roles) > len(Roles) {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for _, role := range roles {
		if !contains(Roles, role) || seen[role] {
			return ErrInvalid
		}
		seen[role] = true
	}
	if target == a.Subject && !administrator(roles) {
		return ErrConflict
	}
	if err := s.authorize(ctx, a, "edit"); err != nil {
		return err
	}
	return s.store.Lock(ctx, target, func() error {
		leases, err := s.store.Leases(ctx, target)
		if err != nil {
			return err
		}
		for _, item := range leases {
			if item.State != "revoked" {
				return ErrConflict
			}
		}
		user, err := s.provider.User(ctx, target)
		if err != nil {
			return err
		}
		if err = s.record(ctx, a.Subject, target, "account.roles_change_requested", "attempt"); err != nil {
			return err
		}
		// Add before remove to preserve recovery authority through partial failures.
		for _, role := range roles {
			if !contains(user.DirectRoles, role) {
				if err = s.provider.ChangeRole(ctx, target, role, true); err != nil {
					return err
				}
			}
		}
		for _, role := range user.DirectRoles {
			if contains(Roles, role) && !contains(roles, role) {
				if err = s.provider.ChangeRole(ctx, target, role, false); err != nil {
					return err
				}
			}
		}
		if err = s.store.Revoke(ctx, target, false, "access_changed"); err != nil {
			return err
		}
		return s.completeRevocation(ctx, Revocation{target, false})
	})
}
func (s *Service) CheckSession(ctx context.Context, subject string, issued int64, roles []string) ([]string, error) {
	if !validID(subject) || issued <= 0 {
		return nil, ErrRevoked
	}
	return s.store.CheckSession(ctx, subject, issued, roles)
}
func (s *Service) Reconcile(ctx context.Context) error {
	var failures []error
	revocations, err := s.store.PendingRevocations(ctx)
	if err != nil {
		return err
	}
	for _, item := range revocations {
		if err = s.store.Lock(ctx, item.Subject, func() error { return s.completeRevocation(ctx, item) }); err != nil {
			failures = append(failures, err)
		}
	}
	leases, err := s.store.DueLeases(ctx)
	if err != nil {
		return err
	}
	for _, item := range leases {
		if err = s.store.Lock(ctx, item.Subject, func() error {
			fresh, e := s.store.Leases(ctx, item.Subject)
			if e != nil {
				return e
			}
			for _, v := range fresh {
				if v.ID == item.ID && v.State != "revoked" {
					return s.processLease(ctx, v)
				}
			}
			return nil
		}); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
