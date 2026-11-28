package community

import (
	"context"
	"errors"
	"testing"
)

type memRepo struct {
	topics  map[string]*Topic
	replies map[string]*Reply
	votes   map[string]bool
}

func newMemRepo() *memRepo {
	return &memRepo{
		topics:  map[string]*Topic{},
		replies: map[string]*Reply{},
		votes:   map[string]bool{},
	}
}

func (m *memRepo) ListTopics(_ context.Context, f ListFilter) ([]Topic, int, error) {
	var out []Topic
	for _, t := range m.topics {
		if !f.IncludeHidden && t.Status == StatusHidden {
			continue
		}
		if f.Category != "" && t.Category != f.Category {
			continue
		}
		out = append(out, *t)
	}
	return out, len(out), nil
}

func (m *memRepo) GetTopicBySlug(_ context.Context, slug string, includeHidden bool) (*Topic, error) {
	for _, t := range m.topics {
		if t.Slug == slug && (includeHidden || t.Status != StatusHidden) {
			cp := *t
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *memRepo) GetTopicByID(_ context.Context, id string) (*Topic, error) {
	if t, ok := m.topics[id]; ok {
		cp := *t
		return &cp, nil
	}
	return nil, ErrNotFound
}

func (m *memRepo) ListReplies(_ context.Context, topicID string, includeHidden bool) ([]Reply, error) {
	var out []Reply
	for _, r := range m.replies {
		if r.TopicID == topicID && (includeHidden || r.Status != StatusHidden) {
			out = append(out, *r)
		}
	}
	return out, nil
}

func (m *memRepo) CreateTopic(_ context.Context, t *Topic) error {
	cp := *t
	m.topics[t.ID] = &cp
	return nil
}

func (m *memRepo) CreateReply(_ context.Context, r *Reply) error {
	cp := *r
	m.replies[r.ID] = &cp
	if t, ok := m.topics[r.TopicID]; ok {
		t.ReplyCount++
	}
	return nil
}

func (m *memRepo) ToggleVote(_ context.Context, userSubject, targetType, targetID string) (VoteResult, error) {
	key := userSubject + ":" + targetType + ":" + targetID
	if m.votes[key] {
		delete(m.votes, key)
		return VoteResult{Voted: false, HelpfulCount: 0}, nil
	}
	m.votes[key] = true
	return VoteResult{Voted: true, HelpfulCount: 1}, nil
}

func (m *memRepo) ModerateTopic(_ context.Context, id, status, note, moderator string) (*Topic, error) {
	t, ok := m.topics[id]
	if !ok {
		return nil, ErrNotFound
	}
	t.Status = status
	t.ModerationNote = note
	t.ModeratedBy = moderator
	cp := *t
	return &cp, nil
}

func (m *memRepo) ModerateReply(_ context.Context, id, status string, verified *bool, moderator string) (*Reply, error) {
	r, ok := m.replies[id]
	if !ok {
		return nil, ErrNotFound
	}
	if status != "" {
		r.Status = status
	}
	if verified != nil {
		r.IsVerifiedAnswer = *verified
	}
	r.ModeratedBy = moderator
	cp := *r
	return &cp, nil
}

func (m *memRepo) AdminSummary(_ context.Context) (AdminSummary, error) {
	var s AdminSummary
	for _, t := range m.topics {
		s.TotalTopics++
		switch t.Status {
		case StatusPinned:
			s.PinnedTopics++
		case StatusLocked:
			s.LockedTopics++
		case StatusHidden:
			s.HiddenTopics++
		}
	}
	for _, r := range m.replies {
		s.TotalReplies++
		if r.IsVerifiedAnswer {
			s.VerifiedCount++
		}
	}
	return s, nil
}

func TestCommunityLifecycleAndModeration(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newMemRepo())
	actor := Actor{Subject: "sub-asn-1", Name: "Budi ASN", OPD: "Diskominfo"}

	// Validation rejects short title and invalid category
	if _, err := svc.CreateTopic(ctx, CreateTopicInput{Title: "Hi", Body: "Isi terlalu singkat", Category: "spbe"}, actor); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error for short title, got %v", err)
	}
	if _, err := svc.CreateTopic(ctx, CreateTopicInput{Title: "Diskusi Valid SPBE", Body: "Isi diskusi yang cukup panjang untuk validasi", Category: "invalid-cat"}, actor); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error for invalid category, got %v", err)
	}

	// Unauthenticated create fails
	if _, err := svc.CreateTopic(ctx, CreateTopicInput{Title: "Diskusi Valid SPBE", Body: "Isi diskusi yang cukup panjang untuk validasi", Category: "spbe"}, Actor{}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized error, got %v", err)
	}

	// Create valid topic + reply + verify answer + lock topic
	created, err := svc.CreateTopic(ctx, CreateTopicInput{
		Title:    "Praktik Baik Integrasi Arsitektur SPBE Daerah",
		Body:     "Bagaimana tahapan inventarisasi proses bisnis dan layanan digital di perangkat daerah?",
		Category: "spbe",
	}, actor)
	if err != nil {
		t.Fatalf("CreateTopic failed: %v", err)
	}
	if created.Status != StatusPublished || created.Slug == "" {
		t.Fatalf("unexpected topic state: %+v", created)
	}

	reply, err := svc.CreateReply(ctx, created.Slug, CreateReplyInput{Body: "Mulai dari peta proses bisnis level 1-3 sesuai Perpres 95/2018."}, actor)
	if err != nil {
		t.Fatalf("CreateReply failed: %v", err)
	}

	verTrue := true
	modReply, err := svc.AdminModerateReply(ctx, reply.ID, ModerateReplyInput{IsVerifiedAnswer: &verTrue}, "admin-1")
	if err != nil || !modReply.IsVerifiedAnswer {
		t.Fatalf("expected verified reply, got %+v err=%v", modReply, err)
	}

	// Lock topic and verify new replies are rejected
	if _, err := svc.AdminModerateTopic(ctx, created.ID, ModerateTopicInput{Status: StatusLocked, ModerationNote: "Diskusi selesai"}, "admin-1"); err != nil {
		t.Fatalf("AdminModerateTopic lock failed: %v", err)
	}
	if _, err := svc.CreateReply(ctx, created.Slug, CreateReplyInput{Body: "Balasan setelah dikunci"}, actor); !errors.Is(err, ErrTopicLocked) {
		t.Fatalf("expected ErrTopicLocked, got %v", err)
	}

	// Public listing hides author_subject and hidden topics
	if _, err := svc.AdminModerateTopic(ctx, created.ID, ModerateTopicInput{Status: StatusHidden}, "admin-1"); err != nil {
		t.Fatalf("hide topic failed: %v", err)
	}
	list, err := svc.ListPublicTopics(ctx, ListFilter{})
	if err != nil || list.Total != 0 {
		t.Fatalf("expected 0 visible topics after hide, got total=%d err=%v", list.Total, err)
	}
}
