package main

import (
	"context"
	"teman-belajar-api/internal/domain/cms"
	"teman-belajar-api/internal/domain/faq"
	"teman-belajar-api/internal/domain/knowledge"
	"teman-belajar-api/internal/domain/learningpath"
	"teman-belajar-api/internal/domain/microlearning"
	"teman-belajar-api/internal/domain/training"
)

// Use the canonical module transitions so dates, revisions, validation, and indexes
// have exactly the same behavior as an authorized editorial publication.
// These are internal execution capabilities, never role assignments to users.
func bindSchedulePublications(p *CompositeEntityPublisher, c *cms.Service, k *knowledge.Service, f *faq.Service, t *training.Service, m *microlearning.Service, l *learningpath.Service) {
	roles := []string{"Portal Administrator", "Reviewer"}
	p.publishers["news"] = func(ctx context.Context, id string) error {
		_, err := c.TransitionNews(ctx, id, cms.StatusPublished, roles, nil)
		return err
	}
	p.publishers["announcements"] = func(ctx context.Context, id string) error {
		_, err := c.TransitionAnnouncement(ctx, id, cms.StatusPublished, roles, nil)
		return err
	}
	p.publishers["knowledge"] = func(ctx context.Context, id string) error {
		return k.TransitionStatusAuthorized(ctx, id, knowledge.StatusPublished, roles, nil)
	}
	p.publishers["faqs"] = func(ctx context.Context, id string) error {
		_, err := f.Transition(ctx, id, faq.StatusPublished, roles, "")
		return err
	}
	p.publishers["training_programs"] = func(ctx context.Context, id string) error {
		_, err := t.Transition(ctx, id, training.StatusPublished, roles, "")
		return err
	}
	p.publishers["microlearning"] = func(ctx context.Context, id string) error {
		_, err := m.Transition(ctx, id, microlearning.StatusPublished, roles, "")
		return err
	}
	p.publishers["learning_paths"] = func(ctx context.Context, id string) error {
		_, err := l.Transition(ctx, id, learningpath.StatusPublished, roles, "")
		return err
	}
}
