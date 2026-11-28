package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"teman-belajar-api/internal/domain/knowledge"
	"teman-belajar-api/internal/transport/http/handler"
	"teman-belajar-api/internal/transport/http/middleware"
)

type stubKnowledgeRepo struct {
	articles  map[string]*knowledge.Article
	revisions map[string]*knowledge.Revision
}

func (s *stubKnowledgeRepo) CreateArticle(_ context.Context, a *knowledge.Article) error {
	s.articles[a.ID] = a
	return nil
}
func (s *stubKnowledgeRepo) GetArticleByID(_ context.Context, id string) (*knowledge.Article, error) {
	if a, ok := s.articles[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, knowledge.ErrArticleNotFound
}
func (s *stubKnowledgeRepo) GetArticleBySlug(_ context.Context, slug string) (*knowledge.Article, error) {
	for _, a := range s.articles {
		if a.Slug == slug {
			cp := *a
			return &cp, nil
		}
	}
	return nil, knowledge.ErrArticleNotFound
}
func (s *stubKnowledgeRepo) UpdateArticle(_ context.Context, a *knowledge.Article) error {
	cp := *a
	s.articles[a.ID] = &cp
	return nil
}
func (s *stubKnowledgeRepo) CreateRevision(_ context.Context, r *knowledge.Revision) error {
	cp := *r
	s.revisions[r.ArticleID] = &cp
	return nil
}
func (s *stubKnowledgeRepo) CreateRevisionAtomically(_ context.Context, a *knowledge.Article, r *knowledge.Revision, _ int) error {
	cpA := *a
	cpR := *r
	s.articles[a.ID] = &cpA
	s.revisions[r.ArticleID] = &cpR
	return nil
}
func (s *stubKnowledgeRepo) GetRevision(_ context.Context, articleID string, _ int) (*knowledge.Revision, error) {
	if r, ok := s.revisions[articleID]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, knowledge.ErrRevisionNotFound
}
func (s *stubKnowledgeRepo) ListRevisions(_ context.Context, articleID string) ([]knowledge.Revision, error) {
	if r, ok := s.revisions[articleID]; ok {
		return []knowledge.Revision{*r}, nil
	}
	return nil, nil
}
func (s *stubKnowledgeRepo) ListPublicArticles(_ context.Context, _, _ int, _, _ *string) ([]knowledge.Article, int, error) {
	var out []knowledge.Article
	for _, a := range s.articles {
		if a.PublishedRevisionNo != nil && a.Status != knowledge.StatusArchived {
			out = append(out, *a)
		}
	}
	return out, len(out), nil
}
func (s *stubKnowledgeRepo) ListAdminArticles(_ context.Context, _, _ int) ([]knowledge.Article, int, error) {
	var out []knowledge.Article
	for _, a := range s.articles {
		out = append(out, *a)
	}
	return out, len(out), nil
}
func (s *stubKnowledgeRepo) AddRelatedArticle(_ context.Context, _, _ string) error    { return nil }
func (s *stubKnowledgeRepo) RemoveRelatedArticle(_ context.Context, _, _ string) error { return nil }
func (s *stubKnowledgeRepo) ListRelatedArticles(_ context.Context, _ string) ([]knowledge.Article, error) {
	return nil, nil
}

type stubPassportRepo struct {
	passports map[string]*knowledge.Passport
	logs      []knowledge.ComplianceCheckLog
}

func (s *stubPassportRepo) UpsertPassport(_ context.Context, p *knowledge.Passport) error {
	cp := *p
	s.passports[p.ArticleID] = &cp
	return nil
}
func (s *stubPassportRepo) GetPassport(_ context.Context, articleID string) (*knowledge.Passport, error) {
	if p, ok := s.passports[articleID]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, nil
}
func (s *stubPassportRepo) ListPassportsByArticleIDs(_ context.Context, ids []string) (map[string]*knowledge.Passport, error) {
	out := make(map[string]*knowledge.Passport)
	for _, id := range ids {
		if p, ok := s.passports[id]; ok {
			cp := *p
			out[id] = &cp
		}
	}
	return out, nil
}
func (s *stubPassportRepo) RecordComplianceCheck(_ context.Context, entry *knowledge.ComplianceCheckLog) error {
	s.logs = append(s.logs, *entry)
	return nil
}
func (s *stubPassportRepo) ListComplianceChecks(_ context.Context, _, entityID string, _ int) ([]knowledge.ComplianceCheckLog, error) {
	var out []knowledge.ComplianceCheckLog
	for _, l := range s.logs {
		if l.EntityID == entityID {
			out = append(out, l)
		}
	}
	return out, nil
}

func withClaims(r *http.Request, subject string, roles ...string) *http.Request {
	claims := middleware.CustomClaims{}
	claims.Subject = subject
	claims.RealmAccess.Roles = roles
	return r.WithContext(context.WithValue(r.Context(), middleware.ClaimsContextKey, claims))
}

func TestKnowledgeShieldBlocksPublicPIIAndAllowsInternalAfterPassportUpdate(t *testing.T) {
	kRepo := &stubKnowledgeRepo{articles: map[string]*knowledge.Article{}, revisions: map[string]*knowledge.Revision{}}
	pRepo := &stubPassportRepo{passports: map[string]*knowledge.Passport{}}
	kSvc := knowledge.NewService(kRepo, nil)
	gSvc := knowledge.NewGovernanceService(kRepo, pRepo, nil)
	h := handler.NewKnowledgeHandler(kSvc, nil, nil)
	h.SetGovernance(gSvc)

	actor := "editor-1"
	article, err := kSvc.CreateArticleWithRevision(context.Background(), "Panduan Uji PDP", "panduan-uji-pdp", "Data contoh NIK 3276051408920004 belum disamarkan.", nil, nil, &actor)
	if err != nil {
		t.Fatal(err)
	}
	_ = kSvc.TransitionStatus(context.Background(), article.ID, knowledge.StatusInReview, &actor)
	_ = kSvc.TransitionStatus(context.Background(), article.ID, knowledge.StatusApproved, &actor)

	// 1. Attempt to publish while KIP = public -> MUST return 422 KIP_PDP_SHIELD_BLOCKED
	pubReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/knowledge/"+article.ID+"/transition", bytes.NewBufferString(`{"status":"published"}`))
	pubReq.SetPathValue("id", article.ID)
	pubReq = withClaims(pubReq, "reviewer-1", "Reviewer")
	pubRec := httptest.NewRecorder()
	h.TransitionStatus(pubRec, pubReq)
	if pubRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when publishing PII on public KIP, got %d (%s)", pubRec.Code, pubRec.Body.String())
	}
	if !strings.Contains(pubRec.Body.String(), "KIP_PDP_SHIELD_BLOCKED") {
		t.Fatalf("expected KIP_PDP_SHIELD_BLOCKED code, got %s", pubRec.Body.String())
	}
	if strings.Contains(pubRec.Body.String(), "3276051408920004") {
		t.Fatalf("raw NIK must NEVER be echoed in response body")
	}

	// 2. Update passport to internal classification via PUT /passport
	passBody := `{"knowledge_kind":"tacit","spbe_domain":"Tata Kelola Internal","owner_opd_code":"DISKOMINFO","owner_opd_name":"Dinas Kominfo","kip_classification":"internal","review_cycle_months":6,"tldr_summary":"Khusus internal"}`
	passReq := httptest.NewRequest(http.MethodPut, "/api/v1/admin/knowledge/"+article.ID+"/passport", bytes.NewBufferString(passBody))
	passReq.SetPathValue("id", article.ID)
	passReq = withClaims(passReq, "editor-1", "Content Editor")
	passRec := httptest.NewRecorder()
	h.UpsertPassport(passRec, passReq)
	if passRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on upsert passport, got %d (%s)", passRec.Code, passRec.Body.String())
	}

	// 3. Publish now succeeds because KIP = internal (non_public_exempt)
	pubReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/knowledge/"+article.ID+"/transition", bytes.NewBufferString(`{"status":"published"}`))
	pubReq2.SetPathValue("id", article.ID)
	pubReq2 = withClaims(pubReq2, "reviewer-1", "Reviewer")
	pubRec2 := httptest.NewRecorder()
	h.TransitionStatus(pubRec2, pubReq2)
	if pubRec2.Code != http.StatusOK {
		t.Fatalf("expected 200 after switching to internal, got %d (%s)", pubRec2.Code, pubRec2.Body.String())
	}

	// 4. Anonymous public GET /api/v1/knowledge/{slug} MUST return 404 because KIP = internal
	anonReq := httptest.NewRequest(http.MethodGet, "/api/v1/knowledge/panduan-uji-pdp", nil)
	anonReq.SetPathValue("slug", "panduan-uji-pdp")
	anonRec := httptest.NewRecorder()
	h.GetPublicArticle(anonRec, anonReq)
	if anonRec.Code != http.StatusNotFound {
		t.Fatalf("internal article must not be returned on anonymous public endpoint, got %d", anonRec.Code)
	}

	// 5. Compliance logs endpoint returns 2 recorded checks (1 blocked + 1 non_public_exempt)
	logReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/knowledge/"+article.ID+"/compliance-logs", nil)
	logReq.SetPathValue("id", article.ID)
	logReq = withClaims(logReq, "reviewer-1", "Reviewer")
	logRec := httptest.NewRecorder()
	h.ListComplianceLogs(logRec, logReq)
	if logRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on compliance logs, got %d", logRec.Code)
	}
	var logResp struct {
		Data []knowledge.ComplianceCheckLog `json:"data"`
	}
	if err := json.Unmarshal(logRec.Body.Bytes(), &logResp); err != nil || len(logResp.Data) != 2 {
		t.Fatalf("expected 2 compliance logs, got %+v (err=%v)", logResp.Data, err)
	}
}
