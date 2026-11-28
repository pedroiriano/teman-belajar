package community

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("topik atau balasan komunitas tidak ditemukan")
	ErrValidation    = errors.New("masukan komunitas tidak valid")
	ErrTopicLocked   = errors.New("topik diskusi ini sedang dikunci oleh moderator")
	ErrUnauthorized  = errors.New("autentikasi diperlukan")
)

const (
	StatusPublished = "published"
	StatusPinned    = "pinned"
	StatusLocked    = "locked"
	StatusHidden    = "hidden"
)

type CategoryMeta struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

var AllowedCategories = []CategoryMeta{
	{Slug: "spbe", Label: "SPBE & Arsitektur Digital"},
	{Slug: "keamanan-informasi", Label: "Keamanan Informasi & UU PDP"},
	{Slug: "manajemen-pengetahuan", Label: "Manajemen Pengetahuan (KMS)"},
	{Slug: "pelayanan-publik", Label: "Inovasi Pelayanan Publik"},
	{Slug: "praktik-baik", Label: "Berbagi Praktik Baik"},
	{Slug: "tanya-jawab", Label: "Tanya Jawab Pembelajaran"},
}

var allowedCategorySet = func() map[string]string {
	m := make(map[string]string, len(AllowedCategories))
	for _, c := range AllowedCategories {
		m[c.Slug] = c.Label
	}
	return m
}()

func CategoryLabel(slug string) string {
	if lbl, ok := allowedCategorySet[slug]; ok {
		return lbl
	}
	return "Komunitas Belajar"
}

func IsValidCategory(slug string) bool {
	_, ok := allowedCategorySet[slug]
	return ok
}

type Topic struct {
	ID             string    `json:"id"`
	Slug           string    `json:"slug"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Category       string    `json:"category"`
	CategoryLabel  string    `json:"category_label"`
	AuthorSubject  string    `json:"author_subject,omitempty"`
	AuthorName     string    `json:"author_name"`
	AuthorOPD      string    `json:"author_opd"`
	Status         string    `json:"status"`
	ReplyCount     int       `json:"reply_count"`
	HelpfulCount   int       `json:"helpful_count"`
	LastActivityAt time.Time `json:"last_activity_at"`
	ModeratedBy    string    `json:"moderated_by,omitempty"`
	ModerationNote string    `json:"moderation_note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Reply struct {
	ID               string    `json:"id"`
	TopicID          string    `json:"topic_id"`
	AuthorSubject    string    `json:"author_subject,omitempty"`
	AuthorName       string    `json:"author_name"`
	AuthorOPD        string    `json:"author_opd"`
	Body             string    `json:"body"`
	Status           string    `json:"status"`
	IsVerifiedAnswer bool      `json:"is_verified_answer"`
	HelpfulCount     int       `json:"helpful_count"`
	ModeratedBy      string    `json:"moderated_by,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type TopicDetail struct {
	Topic   Topic   `json:"topic"`
	Replies []Reply `json:"replies"`
}

type ListFilter struct {
	Category      string
	Query         string
	Status        string
	Sort          string
	IncludeHidden bool
	Page          int
	PageSize      int
}

type TopicList struct {
	Items      []Topic        `json:"items"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
	Categories []CategoryMeta `json:"categories"`
}

type AdminSummary struct {
	TotalTopics   int `json:"total_topics"`
	PinnedTopics  int `json:"pinned_topics"`
	LockedTopics  int `json:"locked_topics"`
	HiddenTopics  int `json:"hidden_topics"`
	TotalReplies  int `json:"total_replies"`
	VerifiedCount int `json:"verified_answers"`
}

type AdminTopicList struct {
	Summary AdminSummary `json:"summary"`
	List    TopicList    `json:"list"`
}

type CreateTopicInput struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Category  string `json:"category"`
	AuthorOPD string `json:"author_opd"`
}

type CreateReplyInput struct {
	Body      string `json:"body"`
	AuthorOPD string `json:"author_opd"`
}

type VoteInput struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type VoteResult struct {
	Voted        bool `json:"voted"`
	HelpfulCount int  `json:"helpful_count"`
}

type ModerateTopicInput struct {
	Status         string `json:"status"`
	ModerationNote string `json:"moderation_note"`
}

type ModerateReplyInput struct {
	Status           string `json:"status"`
	IsVerifiedAnswer *bool  `json:"is_verified_answer,omitempty"`
}

type Actor struct {
	Subject string
	Name    string
	OPD     string
}

type Repository interface {
	ListTopics(ctx context.Context, f ListFilter) ([]Topic, int, error)
	GetTopicBySlug(ctx context.Context, slug string, includeHidden bool) (*Topic, error)
	GetTopicByID(ctx context.Context, id string) (*Topic, error)
	ListReplies(ctx context.Context, topicID string, includeHidden bool) ([]Reply, error)
	CreateTopic(ctx context.Context, t *Topic) error
	CreateReply(ctx context.Context, r *Reply) error
	ToggleVote(ctx context.Context, userSubject, targetType, targetID string) (VoteResult, error)
	ModerateTopic(ctx context.Context, id, status, note, moderator string) (*Topic, error)
	ModerateReply(ctx context.Context, id, status string, verified *bool, moderator string) (*Reply, error)
	AdminSummary(ctx context.Context) (AdminSummary, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func makeSlug(title string) string {
	base := strings.ToLower(strings.TrimSpace(title))
	base = nonSlugChars.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if len(base) > 90 {
		base = strings.Trim(base[:90], "-")
	}
	if base == "" {
		base = "diskusi"
	}
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	return fmt.Sprintf("%s-%s", base, suffix)
}

func normalizeListFilter(f ListFilter) ListFilter {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 50 {
		f.PageSize = 15
	}
	f.Category = strings.TrimSpace(strings.ToLower(f.Category))
	if f.Category != "" && !IsValidCategory(f.Category) {
		f.Category = ""
	}
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 120 {
		f.Query = string([]rune(f.Query)[:120])
	}
	switch strings.TrimSpace(strings.ToLower(f.Sort)) {
	case "popular", "newest":
		f.Sort = strings.ToLower(strings.TrimSpace(f.Sort))
	default:
		f.Sort = "latest"
	}
	return f
}

func (s *Service) ListPublicTopics(ctx context.Context, f ListFilter) (TopicList, error) {
	f = normalizeListFilter(f)
	f.IncludeHidden = false
	items, total, err := s.repo.ListTopics(ctx, f)
	if err != nil {
		return TopicList{}, err
	}
	for i := range items {
		items[i].CategoryLabel = CategoryLabel(items[i].Category)
		items[i].AuthorSubject = ""
	}
	totalPages := (total + f.PageSize - 1) / f.PageSize
	if totalPages < 1 {
		totalPages = 1
	}
	return TopicList{
		Items:      items,
		Total:      total,
		Page:       f.Page,
		PageSize:   f.PageSize,
		TotalPages: totalPages,
		Categories: AllowedCategories,
	}, nil
}

func (s *Service) GetPublicTopicDetail(ctx context.Context, slug string) (TopicDetail, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" || len(slug) > 180 {
		return TopicDetail{}, ErrNotFound
	}
	topic, err := s.repo.GetTopicBySlug(ctx, slug, false)
	if err != nil {
		return TopicDetail{}, err
	}
	topic.CategoryLabel = CategoryLabel(topic.Category)
	topic.AuthorSubject = ""

	replies, err := s.repo.ListReplies(ctx, topic.ID, false)
	if err != nil {
		return TopicDetail{}, err
	}
	for i := range replies {
		replies[i].AuthorSubject = ""
	}
	return TopicDetail{Topic: *topic, Replies: replies}, nil
}

func (s *Service) CreateTopic(ctx context.Context, in CreateTopicInput, actor Actor) (*Topic, error) {
	if strings.TrimSpace(actor.Subject) == "" {
		return nil, ErrUnauthorized
	}
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	cat := strings.TrimSpace(strings.ToLower(in.Category))
	opd := strings.TrimSpace(in.AuthorOPD)
	if opd == "" {
		opd = strings.TrimSpace(actor.OPD)
	}
	if utf8.RuneCountInString(title) < 5 || utf8.RuneCountInString(title) > 200 {
		return nil, fmt.Errorf("%w: judul topik harus 5–200 karakter", ErrValidation)
	}
	if utf8.RuneCountInString(body) < 15 || utf8.RuneCountInString(body) > 5000 {
		return nil, fmt.Errorf("%w: isi diskusi harus 15–5000 karakter", ErrValidation)
	}
	if !IsValidCategory(cat) {
		return nil, fmt.Errorf("%w: kategori diskusi tidak valid", ErrValidation)
	}
	if utf8.RuneCountInString(opd) > 180 {
		opd = string([]rune(opd)[:180])
	}
	authorName := strings.TrimSpace(actor.Name)
	if authorName == "" {
		authorName = "Pembelajar ASN"
	}
	now := time.Now().UTC()
	topic := &Topic{
		ID:             uuid.NewString(),
		Slug:           makeSlug(title),
		Title:          title,
		Body:           body,
		Category:       cat,
		CategoryLabel:  CategoryLabel(cat),
		AuthorSubject:  actor.Subject,
		AuthorName:     authorName,
		AuthorOPD:      opd,
		Status:         StatusPublished,
		LastActivityAt: now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateTopic(ctx, topic); err != nil {
		return nil, err
	}
	return topic, nil
}

func (s *Service) CreateReply(ctx context.Context, slug string, in CreateReplyInput, actor Actor) (*Reply, error) {
	if strings.TrimSpace(actor.Subject) == "" {
		return nil, ErrUnauthorized
	}
	body := strings.TrimSpace(in.Body)
	if utf8.RuneCountInString(body) < 3 || utf8.RuneCountInString(body) > 3000 {
		return nil, fmt.Errorf("%w: balasan harus 3–3000 karakter", ErrValidation)
	}
	topic, err := s.repo.GetTopicBySlug(ctx, strings.TrimSpace(slug), false)
	if err != nil {
		return nil, err
	}
	if topic.Status == StatusLocked {
		return nil, ErrTopicLocked
	}
	opd := strings.TrimSpace(in.AuthorOPD)
	if opd == "" {
		opd = strings.TrimSpace(actor.OPD)
	}
	if utf8.RuneCountInString(opd) > 180 {
		opd = string([]rune(opd)[:180])
	}
	authorName := strings.TrimSpace(actor.Name)
	if authorName == "" {
		authorName = "Pembelajar ASN"
	}
	now := time.Now().UTC()
	reply := &Reply{
		ID:            uuid.NewString(),
		TopicID:       topic.ID,
		AuthorSubject: actor.Subject,
		AuthorName:    authorName,
		AuthorOPD:     opd,
		Body:          body,
		Status:        StatusPublished,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.CreateReply(ctx, reply); err != nil {
		return nil, err
	}
	return reply, nil
}

func (s *Service) ToggleVote(ctx context.Context, in VoteInput, actor Actor) (VoteResult, error) {
	if strings.TrimSpace(actor.Subject) == "" {
		return VoteResult{}, ErrUnauthorized
	}
	tt := strings.TrimSpace(strings.ToLower(in.TargetType))
	if tt != "topic" && tt != "reply" {
		return VoteResult{}, fmt.Errorf("%w: target_type harus topic atau reply", ErrValidation)
	}
	if _, err := uuid.Parse(strings.TrimSpace(in.TargetID)); err != nil {
		return VoteResult{}, fmt.Errorf("%w: target_id tidak valid", ErrValidation)
	}
	return s.repo.ToggleVote(ctx, actor.Subject, tt, strings.TrimSpace(in.TargetID))
}

func (s *Service) AdminListTopics(ctx context.Context, f ListFilter) (AdminTopicList, error) {
	f = normalizeListFilter(f)
	f.IncludeHidden = true
	f.Status = strings.TrimSpace(strings.ToLower(f.Status))
	if f.Status != "" && f.Status != StatusPublished && f.Status != StatusPinned && f.Status != StatusLocked && f.Status != StatusHidden {
		f.Status = ""
	}
	items, total, err := s.repo.ListTopics(ctx, f)
	if err != nil {
		return AdminTopicList{}, err
	}
	for i := range items {
		items[i].CategoryLabel = CategoryLabel(items[i].Category)
	}
	sum, err := s.repo.AdminSummary(ctx)
	if err != nil {
		return AdminTopicList{}, err
	}
	totalPages := (total + f.PageSize - 1) / f.PageSize
	if totalPages < 1 {
		totalPages = 1
	}
	return AdminTopicList{
		Summary: sum,
		List: TopicList{
			Items:      items,
			Total:      total,
			Page:       f.Page,
			PageSize:   f.PageSize,
			TotalPages: totalPages,
			Categories: AllowedCategories,
		},
	}, nil
}

func (s *Service) AdminGetTopicDetail(ctx context.Context, id string) (TopicDetail, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return TopicDetail{}, ErrNotFound
	}
	topic, err := s.repo.GetTopicByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return TopicDetail{}, err
	}
	topic.CategoryLabel = CategoryLabel(topic.Category)
	replies, err := s.repo.ListReplies(ctx, topic.ID, true)
	if err != nil {
		return TopicDetail{}, err
	}
	return TopicDetail{Topic: *topic, Replies: replies}, nil
}

func (s *Service) AdminModerateTopic(ctx context.Context, id string, in ModerateTopicInput, moderator string) (*Topic, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrNotFound
	}
	st := strings.TrimSpace(strings.ToLower(in.Status))
	if st != StatusPublished && st != StatusPinned && st != StatusLocked && st != StatusHidden {
		return nil, fmt.Errorf("%w: status moderasi topik tidak valid", ErrValidation)
	}
	note := strings.TrimSpace(in.ModerationNote)
	if utf8.RuneCountInString(note) > 500 {
		note = string([]rune(note)[:500])
	}
	return s.repo.ModerateTopic(ctx, strings.TrimSpace(id), st, note, strings.TrimSpace(moderator))
}

func (s *Service) AdminModerateReply(ctx context.Context, id string, in ModerateReplyInput, moderator string) (*Reply, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrNotFound
	}
	st := strings.TrimSpace(strings.ToLower(in.Status))
	if st != "" && st != StatusPublished && st != StatusHidden {
		return nil, fmt.Errorf("%w: status moderasi balasan tidak valid", ErrValidation)
	}
	return s.repo.ModerateReply(ctx, strings.TrimSpace(id), st, in.IsVerifiedAnswer, strings.TrimSpace(moderator))
}
