package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"teman-belajar-api/internal/domain/learningpath"
	"teman-belajar-api/internal/transport/http/handler"
	"teman-belajar-api/internal/transport/http/middleware"
)

type lpRepoStub struct{}

func (*lpRepoStub) Create(context.Context, *learningpath.Path, string) error            { return nil }
func (*lpRepoStub) SaveDraft(context.Context, *learningpath.Path, int64, string) error  { return nil }
func (*lpRepoStub) SaveStatus(context.Context, *learningpath.Path, int64, string) error { return nil }
func (*lpRepoStub) CreateRevision(context.Context, *learningpath.Path, int64, string) error {
	return nil
}
func (*lpRepoStub) GetAdminByID(context.Context, string) (*learningpath.Path, error) {
	return nil, learningpath.ErrNotFound
}
func (*lpRepoStub) GetPublicBySlug(context.Context, string) (*learningpath.Path, error) {
	return nil, learningpath.ErrNotFound
}
func (*lpRepoStub) List(context.Context, learningpath.Filter, bool) ([]learningpath.Path, int, error) {
	return nil, 0, nil
}
func (*lpRepoStub) BindLearnerVersion(context.Context, string, string) (*learningpath.Path, error) {
	return nil, learningpath.ErrNotFound
}

type lpSourceStub struct{}

func (*lpSourceStub) Resolve(context.Context, learningpath.ItemKind, string, string) (learningpath.ResolvedSource, error) {
	return learningpath.ResolvedSource{State: learningpath.SourceAvailable}, nil
}
func (*lpSourceStub) Progress(context.Context, []learningpath.Item, string) (map[string]learningpath.ItemProgress, map[string]string) {
	return nil, nil
}
func (*lpSourceStub) Options(context.Context, string) (learningpath.Options, error) {
	return learningpath.Options{Data: []learningpath.Option{}, Provenance: map[string]string{}}, nil
}
func (*lpSourceStub) OptionsPage(_ context.Context, subject string, f learningpath.OptionFilter) (learningpath.Options, error) {
	if subject != "subject" {
		return learningpath.Options{}, learningpath.ErrForbidden
	}
	return learningpath.Options{Data: []learningpath.Option{}, Provenance: map[string]string{string(f.Kind): "fresh"}, Pagination: &learningpath.Pagination{Page: f.Page, PageSize: f.PageSize, Total: 121, TotalPages: 7}}, nil
}
func TestLearningPathOptionsPagingContract(t *testing.T) {
	for _, test := range []struct {
		query string
		want  int
	}{
		{"?kind=knowledge&q=article&page=7&page_size=20", 200},
		{"?kind=microlearning&page_size=51", 422},
		{"?kind=webinar", 422}, {"?kind=knowledge&page=0", 422},
		{"?kind=knowledge&page=100001", 422}, {"?q=missing-kind", 422},
		{"?kind=knowledge&kind=course", 422}, {"?kind=knowledge&subject=other", 422},
		{"?kind=knowledge&q=" + strings.Repeat("a", 101), 422},
		{"?kind=knowledge&q=%00", 422}, {"", 200},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/learning-paths/options"+test.query, nil)
		req = req.WithContext(context.WithValue(req.Context(), middleware.ClaimsContextKey, middleware.CustomClaims{Subject: "subject"}))
		w := httptest.NewRecorder()
		lpHandler().AdminOptions(w, req)
		if w.Code != test.want {
			t.Fatalf("%s: %d %s", test.query, w.Code, w.Body.String())
		}
		if test.want == 200 && test.query != "" && !strings.Contains(w.Body.String(), `"total":121`) {
			t.Fatalf("missing pagination: %s", w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	lpHandler().AdminOptions(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/learning-paths/options?kind=knowledge", nil))
	if w.Code != 401 {
		t.Fatal("anonymous options allowed")
	}
}
func lpHandler() *handler.LearningPathHandler {
	return handler.NewLearningPathHandler(learningpath.NewService(&lpRepoStub{}, &lpSourceStub{}, nil))
}
func TestLearningPathAdminRequiresIdentity(t *testing.T) {
	w := httptest.NewRecorder()
	lpHandler().AdminList(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/learning-paths", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", w.Code)
	}
}
func TestLearningPathCreateRejectsUnknownField(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/learning-paths", strings.NewReader(`{"unknown":true}`))
	claims := middleware.CustomClaims{Subject: "subject", RealmAccess: struct {
		Roles []string `json:"roles"`
	}{Roles: []string{"Content Editor"}}}
	req = req.WithContext(context.WithValue(req.Context(), middleware.ClaimsContextKey, claims))
	w := httptest.NewRecorder()
	lpHandler().AdminCreate(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d", w.Code)
	}
}
func TestLearningPathPublicRejectsArbitraryQuery(t *testing.T) {
	w := httptest.NewRecorder()
	lpHandler().PublicList(w, httptest.NewRequest(http.MethodGet, "/api/v1/learning-paths?raw=true", nil))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d", w.Code)
	}
}
