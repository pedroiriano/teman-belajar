package contentchange

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalid   = errors.New("invalid content change request")
	ErrForbidden = errors.New("content change access denied")
	ErrNotFound  = errors.New("content or request not found")
	ErrConflict  = errors.New("request already active or changed; reload before retrying")
)

type Actor struct {
	Subject, Name string
	Roles         []string
}

func (a Actor) Admin() bool {
	for _, role := range a.Roles {
		if role == "Portal Administrator" {
			return true
		}
	}
	return false
}
func (a Actor) Allowed() bool {
	if strings.TrimSpace(a.Subject) == "" {
		return false
	}
	for _, role := range a.Roles {
		if role == "Portal Administrator" || role == "Content Editor" || role == "Reviewer" {
			return true
		}
	}
	return false
}

type Target struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
type Request struct {
	ID               string    `json:"id"`
	EntityType       string    `json:"entity_type"`
	EntityID         string    `json:"entity_id"`
	ContentTitle     string    `json:"content_title"`
	RequestedFields  string    `json:"requested_fields"`
	ProposedChange   string    `json:"proposed_change"`
	Reason           string    `json:"reason"`
	RequesterSubject string    `json:"requester_subject"`
	RequesterName    string    `json:"requester_name"`
	Status           string    `json:"status"`
	Version          int       `json:"version"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
type Event struct {
	Action    string    `json:"action"`
	ActorName string    `json:"actor_name"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
type Input struct {
	EntityType      string `json:"entity_type"`
	EntityID        string `json:"entity_id"`
	RequestedFields string `json:"requested_fields"`
	ProposedChange  string `json:"proposed_change"`
	Reason          string `json:"reason"`
}
type Decision struct {
	Action          string `json:"action"`
	Note            string `json:"note"`
	ExpectedVersion int    `json:"expected_version"`
}
type Filter struct {
	EntityType, EntityID, Status, Owner string
	Page, PageSize                      int
}
type Page struct {
	Data          []Request `json:"data"`
	Page          int       `json:"page"`
	PageSize      int       `json:"page_size"`
	Total         int       `json:"total"`
	TotalPages    int       `json:"total_pages"`
	CanDecide     bool      `json:"can_decide"`
	ViewerSubject string    `json:"viewer_subject"`
}
type Repository interface {
	Target(context.Context, string, string) (Target, error)
	Targets(context.Context, string, string, int, int) ([]Target, error)
	Create(context.Context, Request, Actor) (Request, error)
	Get(context.Context, string) (Request, error)
	List(context.Context, Filter) (Page, error)
	Events(context.Context, string) ([]Event, error)
	Decide(context.Context, Request, Decision, Actor) (Request, error)
}
type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// This allowlist excludes identity, Moodle core, immutable storage and audit records.
func Supported(t string) bool {
	switch t {
	case "training_program", "learning_path", "microlearning", "webinar", "knowledge", "news", "announcement", "faq", "media_collection", "banner", "taxonomy_category", "taxonomy_tag", "knowledge_node", "media_asset", "platform_config":
		return true
	}
	return false
}
func validID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed != uuid.Nil && parsed.String() == strings.ToLower(id)
}
func validEntityID(t, id string) bool {
	if t == "webinar" {
		value, err := strconv.ParseUint(id, 10, 31)
		return err == nil && value > 0 && strconv.FormatUint(value, 10) == id
	}
	return validID(id)
}
func bounded(s string, max int) bool {
	return s != "" && utf8.RuneCountInString(s) <= max && !strings.ContainsRune(s, 0)
}
func (s *Service) Create(ctx context.Context, in Input, a Actor) (Request, error) {
	if !a.Allowed() {
		return Request{}, ErrForbidden
	}
	in.EntityID = strings.ToLower(strings.TrimSpace(in.EntityID))
	in.RequestedFields = strings.TrimSpace(in.RequestedFields)
	in.ProposedChange = strings.TrimSpace(in.ProposedChange)
	in.Reason = strings.TrimSpace(in.Reason)
	if !Supported(in.EntityType) || !validEntityID(in.EntityType, in.EntityID) || !bounded(in.RequestedFields, 500) || !bounded(in.ProposedChange, 4000) || !bounded(in.Reason, 2000) {
		return Request{}, ErrInvalid
	}
	target, err := s.repo.Target(ctx, in.EntityType, in.EntityID)
	if err != nil {
		return Request{}, err
	}
	return s.repo.Create(ctx, Request{EntityType: in.EntityType, EntityID: in.EntityID, ContentTitle: target.Title, RequestedFields: in.RequestedFields, ProposedChange: in.ProposedChange, Reason: in.Reason, RequesterSubject: a.Subject, RequesterName: a.Name, Status: "pending", Version: 1}, a)
}
func (s *Service) List(ctx context.Context, f Filter, a Actor) (Page, error) {
	if !a.Allowed() {
		return Page{}, ErrForbidden
	}
	f.EntityID = strings.ToLower(f.EntityID)
	if !a.Admin() {
		f.Owner = a.Subject
	}
	if f.EntityType != "" && !Supported(f.EntityType) {
		return Page{}, ErrInvalid
	}
	if f.EntityID != "" && !validEntityID(f.EntityType, f.EntityID) {
		return Page{}, ErrInvalid
	}
	switch f.Status {
	case "", "pending", "approved", "rejected", "completed", "cancelled":
	default:
		return Page{}, ErrInvalid
	}
	if f.Page < 1 || f.Page > 1000000 || f.PageSize < 1 || f.PageSize > 50 {
		return Page{}, ErrInvalid
	}
	result, err := s.repo.List(ctx, f)
	result.CanDecide = a.Admin()
	result.ViewerSubject = a.Subject
	return result, err
}
func (s *Service) Detail(ctx context.Context, id string, a Actor) (Request, []Event, error) {
	if !a.Allowed() {
		return Request{}, nil, ErrForbidden
	}
	if !validID(id) {
		return Request{}, nil, ErrInvalid
	}
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return Request{}, nil, err
	}
	if !a.Admin() && item.RequesterSubject != a.Subject {
		return Request{}, nil, ErrForbidden
	}
	events, err := s.repo.Events(ctx, id)
	return item, events, err
}
func CanDecide(item Request, d Decision, a Actor) error {
	if d.Action != "cancelled" && !a.Admin() {
		return ErrForbidden
	}
	if d.Action == "cancelled" && item.RequesterSubject != a.Subject {
		return ErrForbidden
	}
	if !a.Allowed() {
		return ErrForbidden
	}
	if d.ExpectedVersion != item.Version {
		return ErrConflict
	}
	switch d.Action {
	case "cancelled":
		if item.RequesterSubject != a.Subject {
			return ErrForbidden
		}
		if item.Status != "pending" {
			return ErrConflict
		}
	case "approved", "rejected":
		if !a.Admin() {
			return ErrForbidden
		}
		if item.Status != "pending" {
			return ErrConflict
		}
	case "completed":
		if !a.Admin() {
			return ErrForbidden
		}
		if item.Status != "approved" {
			return ErrConflict
		}
	default:
		return ErrInvalid
	}
	return nil
}
func (s *Service) Decide(ctx context.Context, id string, d Decision, a Actor) (Request, error) {
	if !a.Allowed() {
		return Request{}, ErrForbidden
	}
	if !validID(id) {
		return Request{}, ErrInvalid
	}
	d.Note = strings.TrimSpace(d.Note)
	if !bounded(d.Note, 2000) {
		return Request{}, ErrInvalid
	}
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return Request{}, err
	}
	if err = CanDecide(item, d, a); err != nil {
		return Request{}, err
	}
	return s.repo.Decide(ctx, item, d, a)
}
func (s *Service) Targets(ctx context.Context, t, q string, page int, a Actor) ([]Target, error) {
	if !a.Allowed() {
		return nil, ErrForbidden
	}
	if !Supported(t) || utf8.RuneCountInString(q) > 200 || strings.ContainsRune(q, 0) || page < 1 || page > 1000000 {
		return nil, ErrInvalid
	}
	return s.repo.Targets(ctx, t, strings.TrimSpace(q), page, 20)
}
