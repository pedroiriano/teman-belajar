package cms_test

import (
	"context"
	"teman-belajar-api/internal/domain/cms"
	"testing"
	"time"
)

func TestScheduleNewsPublicationWindow(t *testing.T) {
	for _, state := range []string{"past", "future", "missing", "draft"} {
		t.Run(state, func(t *testing.T) {
			r := newRollbackMockRepo()
			at := time.Now().Add(-time.Hour)
			n := &cms.News{ID: "window", Slug: "window", Status: cms.StatusPublished, PublishedAt: &at}
			if state == "future" {
				future := time.Now().Add(time.Hour)
				n.PublishedAt = &future
			}
			if state == "missing" {
				n.PublishedAt = nil
			}
			if state == "draft" {
				n.Status = cms.StatusDraft
			}
			r.news[n.ID] = n
			_, err := cms.NewService(r, nil).GetPublicNewsBySlug(context.Background(), n.Slug)
			if (err == nil) != (state == "past") {
				t.Fatalf("unexpected visibility for %s: %v", state, err)
			}
		})
	}
}
