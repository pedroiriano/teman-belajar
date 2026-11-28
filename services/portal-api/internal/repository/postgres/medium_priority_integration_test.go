package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	pathapp "teman-belajar-api/internal/application/learningpath"
	"teman-belajar-api/internal/domain/engagement"
	pathdomain "teman-belajar-api/internal/domain/learningpath"
)

func mediumDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := "tb_medium_uat_" + fmt.Sprint(time.Now().UnixNano())
	if _, e = db.Exec(`CREATE SCHEMA ` + pq.QuoteIdentifier(schema)); e != nil {
		t.Fatal(e)
	}
	isolated, e := sql.Open("postgres", dsnWithSearchPath(dsn, schema))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		isolated.Close()
		db.Exec(`DROP SCHEMA ` + pq.QuoteIdentifier(schema) + ` CASCADE`)
		db.Close()
	})
	for _, name := range []string{"003_create_knowledge_tables.sql", "004_create_media_tables.sql", "005_create_engagement_tables.sql", "019_create_training_programs.sql", "020_create_microlearning.sql", "024_create_learning_paths.sql", "032_create_webinars_table.sql", "041_create_asn_jp_tracking.sql"} {
		applyMediumMigration(t, isolated, name)
	}
	return isolated
}
func applyMediumMigration(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join("../../../migrations", name))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(strings.TrimPrefix(string(b), "\ufeff")); e != nil {
		t.Fatalf("%s: %v", name, e)
	}
}
func insertMediumArticle(t *testing.T, db *sql.DB, title, status string) string {
	t.Helper()
	id := uuid.NewString()
	_, e := db.Exec(`INSERT INTO knowledge_articles(id,slug,title,status,published_revision_no) VALUES($1,$2,$3,$4,1)`, id, "uat-"+id, title, status)
	if e != nil {
		t.Fatal(e)
	}
	return id
}

func TestMediumDurableReadRetentionOwnershipAndVersionBinding(t *testing.T) {
	db := mediumDB(t)
	ctx := context.Background()
	first := insertMediumArticle(t, db, "Original", "published")
	// Existing, traceable history retains its original timestamp; no invented dates.
	_, e := db.Exec(`INSERT INTO engagement_recent_views(id,user_subject,target_type,target_id,first_viewed_at,last_viewed_at,view_count) VALUES($1,'uat-owner','knowledge',$2,'2026-01-01','2026-01-02',1)`, uuid.NewString(), first)
	if e != nil {
		t.Fatal(e)
	}
	applyMediumMigration(t, db, "039_persistent_knowledge_read_evidence.sql")
	var stamp time.Time
	if e = db.QueryRow(`SELECT first_read_at FROM engagement_knowledge_reads WHERE article_id=$1`, first).Scan(&stamp); e != nil || stamp.Year() != 2026 || stamp.Month() != 1 || stamp.Day() != 1 {
		t.Fatalf("backfill timestamp: %v %v", stamp, e)
	}
	repo := NewEngagementRepository(db)
	for i := 0; i < 151; i++ {
		id := insertMediumArticle(t, db, fmt.Sprintf("Other %03d", i), "published")
		if _, e = repo.UpsertRecentView(ctx, "uat-owner", engagement.Target{Type: engagement.TargetKnowledge, ID: id}, 50); e != nil {
			t.Fatal(e)
		}
	}
	views, e := repo.ListRecentViews(ctx, "uat-owner", 200)
	if e != nil || len(views) != 50 {
		t.Fatalf("recent retention: %d %v", len(views), e)
	}
	for _, view := range views {
		if view.Target.ID == first {
			t.Fatal("fixture failed to evict original")
		}
	}
	adapter := pathapp.NewSourceAdapter(nil, NewKnowledgeRepository(db), NewMicrolearningRepository(db), nil, repo, "")
	svc := pathdomain.NewService(NewLearningPathRepository(db), adapter, nil)
	actor := uuid.NewString()
	second := insertMediumArticle(t, db, "Next article", "published")
	input := pathdomain.Input{Slug: "uat-durable-path", Title: "UAT Durable Path", Summary: "Persistent read evidence fixture", Description: "Verify server evidence and prerequisite unlocking after recent retention", Items: []pathdomain.ItemInput{{Key: "first", Kind: pathdomain.KindKnowledge, SourceRef: first, Label: "Original", Required: true}, {Key: "next", Kind: pathdomain.KindKnowledge, SourceRef: second, Label: "Next article", Required: true, PrerequisiteKeys: []string{"first"}}}}
	path, e := svc.Create(ctx, input, []string{"Portal Administrator"}, actor)
	if e != nil {
		t.Fatal(e)
	}
	for _, status := range []pathdomain.Status{pathdomain.StatusInReview, pathdomain.StatusApproved, pathdomain.StatusPublished} {
		path, e = svc.Transition(ctx, path.ID, status, []string{"Portal Administrator"}, actor)
		if e != nil {
			t.Fatal(e)
		}
	}
	progress, e := svc.Progress(ctx, input.Slug, "uat-owner")
	if e != nil || progress.Items[0].State != "completed" || progress.Items[1].Locked {
		t.Fatalf("lost evidence/unlock: %#v %v", progress, e)
	}
	other, e := svc.Progress(ctx, input.Slug, "uat-other")
	if e != nil || other.Items[0].State == "completed" || !other.Items[1].Locked {
		t.Fatalf("cross-user evidence: %#v %v", other, e)
	}
	// Duplicate concurrent reads never duplicate a completion or replace first_read_at.
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := repo.UpsertRecentView(ctx, "uat-owner", engagement.Target{Type: engagement.TargetKnowledge, ID: first}, 50)
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	var count int
	if e = db.QueryRow(`SELECT count(*) FROM engagement_knowledge_reads WHERE user_subject='uat-owner' AND article_id=$1 AND first_read_at='2026-01-01'`, first).Scan(&count); e != nil || count != 1 {
		t.Fatalf("duplicate evidence: %d %v", count, e)
	}
	// Bookmark alone does not grant reading; missing evidence is explicitly unknown.
	if _, e = repo.UpsertBookmark(ctx, "uat-other", engagement.Target{Type: engagement.TargetKnowledge, ID: first}); e != nil {
		t.Fatal(e)
	}
	raw, _ := adapter.Progress(ctx, []pathdomain.Item{{Key: "x", Kind: pathdomain.KindKnowledge, SourceRef: first}}, "uat-other")
	if raw["x"].State == "completed" || raw["x"].Detail != "knowledge_read_evidence_not_recorded" {
		t.Fatalf("bookmark granted completion: %#v", raw)
	}
	if _, e = db.Exec(`UPDATE knowledge_articles SET status='archived' WHERE id=$1`, first); e != nil {
		t.Fatal(e)
	}
	raw, _ = adapter.Progress(ctx, path.Version.Items, "uat-owner")
	if raw["first"].State != "unavailable" {
		t.Fatal("archive still actionable")
	}
	evidence, e := repo.KnowledgeReadEvidence(ctx, "uat-owner", []string{first, second})
	if e != nil || !evidence[first] || evidence[second] {
		t.Fatalf("archive lost evidence/new ID inherited it: %#v %v", evidence, e)
	}
	if _, e = db.Exec(`UPDATE knowledge_articles SET status='published',current_revision_no=2 WHERE id=$1`, first); e != nil {
		t.Fatal(e)
	}
	raw, _ = adapter.Progress(ctx, path.Version.Items, "uat-owner")
	if raw["first"].State != "completed" {
		t.Fatal("same source identity lost evidence")
	}
	input.Items[0].SourceRef = second
	input.Items = input.Items[:1]
	input.ExpectedRowVersion = path.RowVersion
	revision, e := svc.CreateRevision(ctx, path.ID, path.RowVersion, []string{"Portal Administrator"}, actor)
	if e != nil {
		t.Fatal(e)
	}
	input.ExpectedRowVersion = revision.RowVersion
	if _, e = svc.Update(ctx, path.ID, input, []string{"Portal Administrator"}, actor); e != nil {
		t.Fatal(e)
	}
	existing, e := svc.Progress(ctx, input.Slug, "uat-owner")
	if e != nil || existing.BoundVersion != 1 || existing.Items[0].State != "completed" {
		t.Fatalf("learner binding changed: %#v %v", existing, e)
	}
}

func TestMediumSourceSearchBeyondFirstHundred(t *testing.T) {
	db := mediumDB(t)
	ctx := context.Background()
	applyMediumMigration(t, db, "039_persistent_knowledge_read_evidence.sql")
	for i := 0; i < 125; i++ {
		title := fmt.Sprintf("Published %03d", i)
		insertMediumArticle(t, db, title, "published")
		id := uuid.NewString()
		if _, e := db.Exec(`INSERT INTO microlearning_items(id,slug,title,summary,body,format,duration_minutes,status,published_at) VALUES($1,$2,$3,'UAT summary','UAT content','article',3,'published',NOW())`, id, "uat-"+id, title); e != nil {
			t.Fatal(e)
		}
	}
	insertMediumArticle(t, db, "Published hidden draft", "draft")
	insertMediumArticle(t, db, "Published archived", "archived")
	for _, status := range []string{"draft", "archived"} {
		id := uuid.NewString()
		if _, e := db.Exec(`INSERT INTO microlearning_items(id,slug,title,summary,body,format,duration_minutes,status,published_at) VALUES($1,$2,'Published hidden','UAT','UAT','article',3,$3,NOW())`, id, "uat-"+id, status); e != nil {
			t.Fatal(e)
		}
	}
	id := uuid.NewString()
	if _, e := db.Exec(`INSERT INTO microlearning_items(id,slug,title,summary,body,format,duration_minutes,status,published_at) VALUES($1,$2,'Published future','UAT','UAT','article',3,'published',NOW()+INTERVAL '1 day')`, id, "uat-"+id); e != nil {
		t.Fatal(e)
	}
	svc := pathdomain.NewService(nil, pathapp.NewSourceAdapter(nil, NewKnowledgeRepository(db), NewMicrolearningRepository(db), nil, NewEngagementRepository(db), ""), nil)
	for _, kind := range []pathdomain.ItemKind{pathdomain.KindKnowledge, pathdomain.KindMicrolearning} {
		out, e := svc.Options(ctx, "admin", pathdomain.OptionFilter{Kind: kind, Page: 7, PageSize: 20})
		if e != nil || out.Pagination.Total != 125 || len(out.Data) != 5 {
			t.Fatalf("%s page 7: %#v %v", kind, out, e)
		}
		out, e = svc.Options(ctx, "admin", pathdomain.OptionFilter{Kind: kind, Query: "Published 124", Page: 1, PageSize: 20})
		if e != nil || out.Pagination.Total != 1 || out.Data[0].Label != "Published 124" {
			t.Fatalf("%s search beyond100: %#v %v", kind, out, e)
		}
	}
}

func TestMediumKnowledgePublicListWithdrawsArchived(t *testing.T) {
	db := mediumDB(t)
	ctx := context.Background()
	public := insertMediumArticle(t, db, "Visible published", "published")
	archived := insertMediumArticle(t, db, "Archived source", "archived")
	draft := insertMediumArticle(t, db, "Unpublished draft", "draft")
	category := uuid.NewString()
	if _, err := db.Exec(`UPDATE knowledge_articles SET category_id=$1`, category); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE knowledge_articles SET published_revision_no=NULL WHERE id=$1`, draft); err != nil {
		t.Fatal(err)
	}
	repo := NewKnowledgeRepository(db)
	for _, filter := range []*string{nil, &category} {
		items, total, err := repo.ListPublicArticles(ctx, 1, 20, filter, nil)
		if err != nil || total != 1 || len(items) != 1 || items[0].ID != public {
			t.Fatalf("archived %s leaked: %#v %d %v", archived, items, total, err)
		}
	}
}
