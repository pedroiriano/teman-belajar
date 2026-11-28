package postgres

import (
	"context"
	"os"
	"teman-belajar-api/internal/domain/dashboard"
	"testing"
)

// Read-only regression against the migrated Portal schema; no fixtures or writes.
func TestDashboardRepositoryLiveAggregatesAndWorkflow(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db := getTestDB(t)
	defer db.Close()
	repo := NewDashboardRepository(db)
	ctx := context.Background()
	summary, err := repo.GetSummary(ctx, 25)
	if err != nil {
		t.Fatal(err)
	}
	var publishedNews, faq, training, totalNews int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM news WHERE status='published'),(SELECT count(*) FROM faq_items WHERE status='published'),(SELECT count(*) FROM training_programs WHERE status='published'),(SELECT count(*) FROM news)`).Scan(&publishedNews, &faq, &training, &totalNews); err != nil {
		t.Fatal(err)
	}
	if summary.ContentBreakdown.News.Published != publishedNews || summary.ContentBreakdown.FAQs.Published != faq || summary.ContentBreakdown.Training.Published != training || summary.Inventory["news"] != totalNews {
		t.Fatal("summary differs from authoritative content")
	}
	if len(summary.ActivityDaily) != 30 {
		t.Fatal("daily activity window missing")
	}
	items, err := repo.GetWorkflowItems(ctx, dashboard.WorkflowFilter{Module: "news", Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != totalNews {
		t.Fatal("news workflow missing rows")
	}
	queued, err := repo.GetWorkflowItems(ctx, dashboard.WorkflowFilter{Status: "review_queue", Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range queued {
		if item.Status != "draft" && item.Status != "in_review" && item.Status != "approved" {
			t.Fatal("published/archived content entered review queue")
		}
	}
	paths, err := repo.GetWorkflowItems(ctx, dashboard.WorkflowFilter{Module: "learning_paths", Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range paths {
		var present bool
		if err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM learning_paths WHERE id=$1)`, item.ID).Scan(&present); err != nil || !present {
			t.Fatal("workflow returned version ID instead of path ID")
		}
	}
	t.Logf("PASS published news=%d FAQ=%d training=%d, inventory and workflow valid", publishedNews, faq, training)
}
