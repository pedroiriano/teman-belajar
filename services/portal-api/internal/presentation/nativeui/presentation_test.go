package nativeui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestPreviewPagesAndEditorValidation(t *testing.T) {
	site, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/", "/news", "/news/satu-kebiasaan-belajar", "/announcements", "/announcements/jadwal-bantuan", "/knowledge", "/knowledge/mengelola-dokumen", "/search?q=belajar", "/help", "/media-gallery", "/catalog", "/microlearning", "/learning-paths", "/training-programs", "/admin", "/admin/editor"} {
		response := httptest.NewRecorder()
		site.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Teman Belajar") {
			t.Errorf("GET %s: status %d", route, response.Code)
		}
		if response.Header().Get("X-Robots-Tag") != "noindex, nofollow" || response.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("GET %s: missing preview boundaries", route)
		}
	}
	for _, tc := range []struct {
		values url.Values
		site   string
		status int
	}{
		{url.Values{"title": {"Panduan"}, "category": {"teknologi"}, "body": {"Teks artikel."}}, "same-origin", http.StatusOK},
		{url.Values{"title": {" "}, "category": {"lainnya"}}, "same-origin", http.StatusUnprocessableEntity},
		{url.Values{}, "cross-site", http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodPost, "/admin/editor", strings.NewReader(tc.values.Encode()))
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Sec-Fetch-Site", tc.site)
		response := httptest.NewRecorder()
		site.ServeHTTP(response, request)
		if response.Code != tc.status {
			t.Errorf("POST editor: got %d, want %d", response.Code, tc.status)
		}
	}
}

type fixtureTransport func(http.ResponseWriter, *http.Request)

func (transport fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response := httptest.NewRecorder()
	transport(response, r)
	return response.Result(), nil
}

func TestPublicAPIReadThroughAndHTMLSafety(t *testing.T) {
	upstream := fixtureTransport(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("upstream must receive only anonymous GET requests")
		}
		switch r.URL.Path {
		case "/api/v1/news":
			_, _ = w.Write([]byte(`{"data":[]}`))
		case "/api/v1/banners":
			_, _ = w.Write([]byte(`{"data":[{"title":"Jangan tampilkan banner ini","is_active":false},{"title":"Banner aktif","is_active":true,"image_url":"/api/v1/media/asset-id/content","cta_href":"/catalog"}]}`))
		case "/api/v1/news/safe":
			_, _ = w.Write([]byte(`{"title":"Judul <script>alert(1)</script>","body":"<img src=x onerror=alert(1)>\n\n![Gambar](/api/v1/media/asset-id/content)"}`))
		case "/api/v1/news/old":
			w.Header().Set("Location", "/news/safe")
			w.WriteHeader(http.StatusMovedPermanently)
		case "/api/v1/search":
			_, _ = w.Write([]byte(`{"data":[{"title":"Hasil","url":"//untrusted.invalid/redirect","content_type":"news"},{"title":"Panduan","url":"/knowledge/panduan","content_type":"knowledge"}]}`))
		case "/api/v1/knowledge":
			_, _ = w.Write([]byte(`{"data":[{"title":"Panduan","slug":"panduan","summary":"Ringkasan panduan."}],"pagination":{"total":10,"total_pages":2}}`))
		case "/api/v1/knowledge/tree":
			_, _ = w.Write([]byte(`{"data":[{"id":"47000000-0000-4000-8000-000000000001","title":"Topik utama","children":[{"id":"47000000-0000-4000-8000-000000000002","title":"Anak topik","article_count":1}]}]}`))
		case "/api/v1/knowledge/panduan":
			_, _ = w.Write([]byte(`{"title":"Panduan","summary":"Ringkasan panduan.","body":"Isi panduan.\n\n## Langkah pertama"}`))
		case "/api/v1/announcements":
			_, _ = w.Write([]byte(`{"data":[{"title":"Informasi","slug":"informasi","body":"Baca informasi."}]}`))
		case "/api/v1/announcements/informasi":
			_, _ = w.Write([]byte(`{"title":"Informasi","body":"Baca informasi.","start_at":"2026-11-21","end_at":"2026-11-28"}`))
		case "/api/v1/microlearning":
			if r.URL.Query().Get("page_size") == "20" {
				_, _ = w.Write([]byte(`{"data":[],"pagination":{"total":3,"total_pages":1}}`))
				return
			}
			if r.URL.Query().Get("format") != "video" || r.URL.Query().Get("q") != "singkat" {
				t.Error("expected microlearning server-side search and format")
			}
			_, _ = w.Write([]byte(`{"data":[{"title":"Panduan video","slug":"panduan-video","duration_minutes":6,"version":3}],"pagination":{"total":10,"total_pages":2}}`))
		case "/api/v1/microlearning/panduan-video":
			_, _ = w.Write([]byte(`{"title":"Panduan video","duration_minutes":6,"format":"video","video_url":"https://example.invalid/video","body":"Isi video."}`))
		case "/api/v1/learning-paths":
			_, _ = w.Write([]byte(`{"data":[{"slug":"jalur-kms","version":{"title":"Jalur KMS","summary":"Belajar bertahap."}}]}`))
		case "/api/v1/learning-paths/jalur-kms":
			_, _ = w.Write([]byte(`{"version":{"title":"Jalur KMS","items":[{"label":"Baca panduan","kind":"knowledge","required":true,"source_state":"available","prerequisite_keys":["awal"]}]}}`))
		case "/api/v1/training-programs/program-kms":
			_, _ = w.Write([]byte(`{"program":{"title":"Pelatihan KMS","audience":"Editor","cohorts":[{"label":"Gelombang I","status":"scheduled","starts_at":"2026-11-21T03:05:00Z","capacity":25}]},"courses":[{"full_name":"Kursus tata kelola","required":true,"availability":"available"}]}`))
		case "/api/v1/media/asset-id/content":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("<script>alert(1)</script>"))
		default:
			http.NotFound(w, r)
		}
	})
	site, err := newSite("http://public-api.invalid", "http://localhost:3100", "http://localhost:3101", &http.Client{
		Transport: upstream, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		route    string
		status   int
		contains string
		forbid   string
	}{
		{"/", http.StatusOK, "Banner aktif", "Jangan tampilkan banner ini"},
		{"/news/safe", http.StatusOK, "&lt;img", "<script>alert(1)</script>"},
		{"/news/old", http.StatusPermanentRedirect, "/news/safe", ""},
		{"/search?q=tes", http.StatusOK, "Hasil", "//untrusted.invalid"},
		{"/search?q=panduan", http.StatusOK, `href="/knowledge/panduan"`, "localhost:3100/knowledge/panduan"},
		{"/knowledge", http.StatusOK, "/knowledge?page=2", ""},
		{"/knowledge/topics/47000000-0000-4000-8000-000000000002", http.StatusOK, "Anak topik", ""},
		{"/knowledge/topics/47000000-0000-4000-8000-000000000099", http.StatusNotFound, "Topik tidak ditemukan", ""},
		{"/knowledge/panduan", http.StatusOK, "Isi panduan", ""},
		{"/knowledge/panduan", http.StatusOK, `href="#bagian-1"`, ""},
		{"/announcements", http.StatusOK, `href="/announcements/informasi"`, ""},
		{"/announcements/informasi", http.StatusOK, "hingga 28 November 2026", ""},
		{"/microlearning?format=video&q=singkat", http.StatusOK, "/microlearning?format=video&amp;page=2&amp;q=singkat", ""},
		{"/microlearning/panduan-video", http.StatusOK, "Tonton dan lanjutkan", "https://example.invalid/video"},
		{"/learning-paths", http.StatusOK, "Jalur KMS", ""},
		{"/learning-paths/jalur-kms", http.StatusOK, "Belum Memenuhi Syarat", ""},
		{"/training-programs/program-kms", http.StatusOK, "21 November 2026, 10.05 WIB", ""},
		{"/preview/media/asset-id", http.StatusUnsupportedMediaType, "Format media", ""},
		{"/news/unknown", http.StatusNotFound, "tidak ditemukan", ""},
	} {
		request := httptest.NewRequest(http.MethodGet, tc.route, nil)
		request.Header.Set("Authorization", "Bearer fixture")
		request.Header.Set("Cookie", "fixture=valid")
		response := httptest.NewRecorder()
		site.ServeHTTP(response, request)
		body := response.Body.String()
		if response.Code != tc.status || !strings.Contains(body, tc.contains) || (tc.forbid != "" && strings.Contains(body, tc.forbid)) {
			t.Errorf("GET %s: status %d, expected %d or body did not meet expectations", tc.route, response.Code, tc.status)
		}
	}
}

func TestVisualAssetsHeroNavbarAndMoods(t *testing.T) {
	site, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}
	assets := []string{
		"/assets/visual.css",
		"/assets/carousel.mjs",
		"/assets/visuals/pelatihan-1536.webp",
		"/assets/visuals/pelatihan-mobile-720.webp",
		"/assets/visuals/microlearning-1536.webp",
		"/assets/visuals/pengetahuan-1536.webp",
		"/assets/visuals/berita-1536.webp",
		"/assets/visuals/artikel-1536.webp",
		"/assets/visuals/pengumuman-1536.webp",
		"/assets/visuals/pengumuman-mobile-720.webp",
		"/assets/visuals/jalur-1536.webp",
		"/assets/visuals/jalur-mobile-720.webp",
		"/assets/visuals/webinar-1536.webp",
		"/assets/visuals/webinar-mobile-720.webp",
	}
	for _, asset := range assets {
		response := httptest.NewRecorder()
		site.ServeHTTP(response, httptest.NewRequest(http.MethodGet, asset, nil))
		if response.Code != http.StatusOK || response.Body.Len() == 0 {
			t.Errorf("GET %s: status %d, len %d", asset, response.Code, response.Body.Len())
		}
	}
	checks := []struct {
		route    string
		contains []string
	}{
		{"/", []string{"data-hero", "data-slide", "data-hero-controls", "data-hero-counter", "hero-dock", "hero-tab", "hero-kicker", "data-top", "data-nav-menu", "nav-badge", `class="ico"`, "sticky-panel", "sticky-split", "sticky-kms", "data-feed-controls", `data-feed="magazine"`, `data-swatch="pagi"`, `data-swatch="teduh"`, `data-swatch="senja"`, "data-mood-label"}},
		{"/announcements", []string{"/assets/visuals/pengumuman-"}},
		{"/learning-paths", []string{"/assets/visuals/jalur-"}},
		{"/catalog", []string{"/assets/visuals/webinar-", "/assets/visuals/jalur-", "/assets/visuals/pelatihan-", "section-banner", "catalog-overview-grid"}},
		{"/news", []string{"/assets/visuals/berita-"}},
		{"/knowledge", []string{"/assets/visuals/artikel-"}},
		{"/knowledge/mengelola-dokumen", []string{"tldr-card", "passport-card", "Paspor Pengetahuan", "Kartu Ringkas 30 Detik", "data-toc", `rel="canonical"`, `property="og:type" content="article"`}},
		{"/healthz", []string{`"status":"ok"`}},
		{"/robots.txt", []string{"Sitemap:", "Disallow: /admin"}},
		{"/sitemap.xml", []string{"<urlset", "/knowledge/mengelola-dokumen", "/news/satu-kebiasaan-belajar"}},
		{"/media-gallery", []string{"dialog-media", "/assets/visuals/", "data-gallery-filter", "media-zoom-badge"}},
		{"/admin", []string{"kpi-card", "state-pill", "sidebar-mood-card", "admin-chart-panel"}},
		{"/admin/editor", []string{"editor-toolbar", "dropzone-icon", "draft-status-box", "studio-dialog"}},
	}
	for _, tc := range checks {
		response := httptest.NewRecorder()
		site.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.route, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", tc.route, response.Code)
		}
		body := response.Body.String()
		for _, want := range tc.contains {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: missing %q", tc.route, want)
			}
		}
	}
}

func TestZeroDeadEndInternalLinksAndCompleteModules(t *testing.T) {
	site, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}
	seeds := []string{
		"/", "/catalog", "/training-programs", "/microlearning", "/learning-paths", "/webinars",
		"/events", "/knowledge", "/categories", "/tags", "/media-gallery", "/news", "/announcements",
		"/certificates/verify", "/certificates/verify?code=TB-2026-DEMO01",
		"/help", "/about", "/privacy", "/terms", "/search", "/search?q=belajar",
		"/my-learning", "/dashboard", "/profile", "/profile/transcript", "/notifications",
		"/admin", "/admin/editor", "/admin/certificates", "/admin/schedules",
	}
	hrefRe := regexp.MustCompile(`href="(/[^"#]*)"`)
	visited := make(map[string]bool)
	queue := append([]string(nil), seeds...)
	for len(queue) > 0 {
		route := queue[0]
		queue = queue[1:]
		if visited[route] {
			continue
		}
		visited[route] = true
		rec := httptest.NewRecorder()
		site.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("Dead end link detected: GET %s returned %d", route, rec.Code)
			continue
		}
		body := rec.Body.String()
		if strings.Contains(body, "style=") {
			t.Errorf("GET %s: inline style attribute violates strict CSP", route)
		}
		for _, m := range hrefRe.FindAllStringSubmatch(body, -1) {
			next := strings.ReplaceAll(m[1], "&amp;", "&")
			if strings.HasPrefix(next, "/assets/") || strings.HasPrefix(next, "/preview/") || strings.HasPrefix(next, "/events.ics") {
				continue
			}
			// Avoid unbounded BFS expansion over infinite calendar month/date query permutations.
			if (strings.HasPrefix(next, "/events?") || strings.HasPrefix(next, "/admin/schedules?")) &&
				(strings.Contains(next, "month=") || strings.Contains(next, "date=")) {
				continue
			}
			if !visited[next] {
				queue = append(queue, next)
			}
		}
	}
	if len(visited) < 35 {
		t.Errorf("Expected comprehensive crawl of >=35 internal routes, got %d", len(visited))
	}
}

func TestManagedBannersSyncAndAdminThumbURL(t *testing.T) {
	upstream := fixtureTransport(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/banners":
			_, _ = w.Write([]byte(`{"data":[
				{"title":"Slide Satu","is_active":true,"sort_order":1,"image_url":"/api/v1/media/aaa-111/content","cta_href":"/catalog"},
				{"title":"Slide Dua","is_active":true,"sort_order":2,"image_url":"/api/v1/media/bbb-222/content","cta_href":"/microlearning"},
				{"title":"Slide Tiga","is_active":true,"sort_order":3,"image_url":"/api/v1/media/ccc-333/content","cta_href":"/learning-paths"},
				{"title":"Slide Nonaktif","is_active":false,"sort_order":4,"image_url":"/api/v1/media/ddd-444/content"}
			]}`))
		case "/api/v1/news", "/api/v1/knowledge", "/api/v1/knowledge/tree", "/api/v1/announcements":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			http.NotFound(w, r)
		}
	})
	s, err := newSite("http://public-api.invalid", "http://localhost:3100", "http://localhost:3101", &http.Client{Transport: upstream})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /: status %d", rec.Code)
	}
	body := rec.Body.String()
	if got := strings.Count(body, `class="hero-slide"`); got != 3 {
		t.Errorf("expected exact 3 managed hero slides, got %d", got)
	}
	if strings.Contains(body, "Ruang untuk terus belajar.") {
		t.Errorf("unexpected hardcoded fallback slide when managed banners exist")
	}
	if !strings.Contains(body, "01 / 03") || !strings.Contains(body, "<h1>Slide Satu</h1>") {
		t.Errorf("expected first managed banner as H1 and 01 / 03 counter")
	}
	for _, tc := range []struct {
		in, want string
	}{
		{"/api/v1/media/cd8bf0dc-43ea-471d-9889-d2c043b8d980/content", "/admin/media/cd8bf0dc-43ea-471d-9889-d2c043b8d980/content"},
		{"http://public-api.invalid/api/v1/media/abc-123/content", "/admin/media/abc-123/content"},
		{"/assets/visuals/pelatihan-800.webp", "/assets/visuals/pelatihan-800.webp"},
		{"https://evil.example/x.png", ""},
	} {
		if got := adminMediaThumbURL(tc.in, "http://public-api.invalid", "http://localhost:3100"); got != tc.want {
			t.Errorf("adminMediaThumbURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCertificatesAndCalendarModules(t *testing.T) {
	// 1. Example mode checks: /events, /calendar redirect, /events.ics, /certificates/verify, /admin/certificates, /admin/schedules
	exampleSite, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/events",
		"/events?month=2026-11&kind=training",
		"/certificates/verify?code=TB-2026-DEMO01",
		"/admin/certificates?code=TB-2026-DEMO01",
		"/admin/schedules?month=2026-11",
	} {
		rec := httptest.NewRecorder()
		exampleSite.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, `style="`) || strings.Contains(body, "<script>") {
			t.Errorf("GET %s violated strict CSP (inline style/script)", path)
		}
	}

	// /calendar redirects cleanly to /events preserving query
	calRedir := httptest.NewRecorder()
	exampleSite.ServeHTTP(calRedir, httptest.NewRequest(http.MethodGet, "/calendar?month=2026-12", nil))
	if calRedir.Code != http.StatusFound || calRedir.Header().Get("Location") != "/events?month=2026-12" {
		t.Fatalf("GET /calendar redirect = %d %q", calRedir.Code, calRedir.Header().Get("Location"))
	}

	// /events.ics returns valid RFC 5545 calendar and strips CRLF injection
	icsRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(icsRec, httptest.NewRequest(http.MethodGet, "/events.ics?title=Workshop%0D%0AEvil&start=2026-11-28T09:00:00%2B07:00&url=/events", nil))
	if icsRec.Code != http.StatusOK || !strings.Contains(icsRec.Header().Get("Content-Type"), "text/calendar") {
		t.Fatalf("GET /events.ics = %d %q", icsRec.Code, icsRec.Header().Get("Content-Type"))
	}
	icsBody := icsRec.Body.String()
	if !strings.Contains(icsBody, "BEGIN:VCALENDAR") || !strings.Contains(icsBody, "BEGIN:VEVENT") || strings.Contains(icsBody, "\nEvil") {
		t.Fatalf("unexpected ICS output: %q", icsBody)
	}

	// 2. Live API read-through for /certificates/verify and /events
	upstream := fixtureTransport(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/certificates/verify":
			_, _ = w.Write([]byte(`{"valid":true,"certificate":{"code":"CERT-2026-OK","recipient_name":"Siti ASN","course_name":"Tata Kelola SPBE","certificate_name":"Sertifikat Kelulusan SPBE","issued_at":1795651200,"issuer":"Teman Belajar","verification_url":"http://moodle.local/mod/customcert/verify_certificate.php?code=CERT-2026-OK"}}`))
		case "/api/v1/training-programs":
			_, _ = w.Write([]byte(`{"data":[{"slug":"spbe-dasar","title":"Pelatihan SPBE Dasar","summary":"Ringkasan SPBE"}]}`))
		case "/api/v1/training-programs/spbe-dasar":
			_, _ = w.Write([]byte(`{"program":{"title":"Pelatihan SPBE Dasar","summary":"Ringkasan SPBE","cohorts":[{"id":"c1","label":"Gelombang 1","status":"scheduled","starts_at":"2026-11-27T08:30:00+07:00","ends_at":"2026-11-27T16:00:00+07:00","capacity":30,"confirmed_count":12}]}}`))
		case "/api/v1/announcements":
			_, _ = w.Write([]byte(`{"data":[{"id":"a1","slug":"info-nov","title":"Pengumuman Evaluasi November","start_at":"2026-11-27T10:00:00+07:00","body":"Jadwal evaluasi bulanan."}]}`))
		default:
			http.NotFound(w, r)
		}
	})
	liveSite, err := newSite("http://public-api.invalid", "http://localhost:3100", "http://localhost:3101", &http.Client{Transport: upstream})
	if err != nil {
		t.Fatal(err)
	}
	vRec := httptest.NewRecorder()
	liveSite.ServeHTTP(vRec, httptest.NewRequest(http.MethodGet, "/certificates/verify?code=CERT-2026-OK", nil))
	vBody := vRec.Body.String()
	if vRec.Code != http.StatusOK || !strings.Contains(vBody, "Siti ASN") || !strings.Contains(vBody, "data-print-page") || !strings.Contains(vBody, "Verifikasi Resmi Moodle") {
		t.Fatalf("expected verified certificate details with print & moodle verify link, got %d", vRec.Code)
	}
	evRec := httptest.NewRecorder()
	liveSite.ServeHTTP(evRec, httptest.NewRequest(http.MethodGet, "/events?month=2026-11&date=2026-11-27", nil))
	evBody := evRec.Body.String()
	if evRec.Code != http.StatusOK || !strings.Contains(evBody, "Pelatihan SPBE Dasar (Gelombang 1)") || !strings.Contains(evBody, "Pengumuman Evaluasi November") || !strings.Contains(evBody, "/events.ics?") {
		t.Fatalf("expected live training cohort and announcement events on calendar, got %d", evRec.Code)
	}
}

func TestFaseAQuickWinsUXAndLinkedIn(t *testing.T) {
	// 1. Preview mode: Home renders Popular Trainings & Calendar Widget, Verify renders LinkedIn links, Training catalog supports sort=popular
	exampleSite, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}
	homeRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(homeRec, httptest.NewRequest(http.MethodGet, "/", nil))
	homeBody := homeRec.Body.String()
	if homeRec.Code != http.StatusOK ||
		!strings.Contains(homeBody, "Pelatihan paling diminati") ||
		!strings.Contains(homeBody, "/training-programs?sort=popular") ||
		!strings.Contains(homeBody, "Agenda pelatihan &amp; event terdekat") ||
		!strings.Contains(homeBody, "/events.ics?") {
		t.Fatalf("home page missing Fase A popular trainings or calendar widget (status %d)", homeRec.Code)
	}

	catRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(catRec, httptest.NewRequest(http.MethodGet, "/training-programs?sort=popular", nil))
	catBody := catRec.Body.String()
	if catRec.Code != http.StatusOK || !strings.Contains(catBody, `name="sort"`) || !strings.Contains(catBody, "Paling diminati") {
		t.Fatalf("training-programs missing popular sort selector (status %d)", catRec.Code)
	}

	// 2. Verify certificate page includes official LinkedIn Add-to-Profile & Share URLs
	vRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(vRec, httptest.NewRequest(http.MethodGet, "/certificates/verify?code=TB-2026-DEMO01", nil))
	vBody := vRec.Body.String()
	if vRec.Code != http.StatusOK ||
		!strings.Contains(vBody, "https://www.linkedin.com/profile/add?") ||
		!strings.Contains(vBody, "CERTIFICATION_NAME") ||
		!strings.Contains(vBody, "https://www.linkedin.com/sharing/share-offsite/") {
		t.Fatalf("verify page missing LinkedIn credential links (status %d)", vRec.Code)
	}

	// 3. LinkedIn URL builder produces valid encoded parameters
	addURL, shareURL := buildLinkedInCertLinks("Sertifikat SPBE", "Tata Kelola SPBE", "Teman Belajar", "TB-2026-XYZ", "http://localhost:3100/certificates/verify?code=TB-2026-XYZ", 1795651200)
	if !strings.HasPrefix(addURL, "https://www.linkedin.com/profile/add?") || !strings.Contains(addURL, "certId=TB-2026-XYZ") || !strings.Contains(addURL, "issueYear=2026") {
		t.Fatalf("unexpected LinkedIn add URL: %q", addURL)
	}
	if !strings.HasPrefix(shareURL, "https://www.linkedin.com/sharing/share-offsite/?url=") {
		t.Fatalf("unexpected LinkedIn share URL: %q", shareURL)
	}

	// 4. Desktop hover menu JS asset present & strict CSP
	jsRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(jsRec, httptest.NewRequest(http.MethodGet, "/assets/ui.mjs", nil))
	if jsRec.Code != http.StatusOK || !strings.Contains(jsRec.Body.String(), "primaryHoverMenus") {
		t.Fatalf("ui.mjs missing accessible hover menu enhancement (status %d)", jsRec.Code)
	}
}

func TestFaseBSevenFiltersAndLearningJourneys(t *testing.T) {
	exampleSite, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}

	// 1. 7-Filter bar on /training-programs
	catRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(catRec, httptest.NewRequest(http.MethodGet, "/training-programs?delivery_mode=hybrid&registration_status=open", nil))
	catBody := catRec.Body.String()
	for _, want := range []string{`name="academy"`, `name="organizer"`, `name="year"`, `name="location"`, `name="delivery_mode"`, `name="registration_status"`, "Online &amp; Offline", "Manajemen Pengetahuan Instansi Pemerintah"} {
		if !strings.Contains(catBody, want) {
			t.Errorf("GET /training-programs missing expected 7-filter element %q", want)
		}
	}

	// 2. Learning Path renders explicit "Belum Memenuhi Syarat" indicator for prerequisite steps
	lpRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(lpRec, httptest.NewRequest(http.MethodGet, "/learning-paths/menata-informasi-tim", nil))
	if lpRec.Code != http.StatusOK || !strings.Contains(lpRec.Body.String(), "Belum Memenuhi Syarat") {
		t.Fatalf("GET /learning-paths/menata-informasi-tim missing Belum Memenuhi Syarat warning (status %d)", lpRec.Code)
	}

	// 3. Learning Journeys list & detail with sequential Belum Memenuhi Syarat warning
	ljListRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(ljListRec, httptest.NewRequest(http.MethodGet, "/learning-journeys", nil))
	if ljListRec.Code != http.StatusOK || !strings.Contains(ljListRec.Body.String(), "Perjalanan Kompetensi ASN Pemerintah Digital") {
		t.Fatalf("GET /learning-journeys failed (status %d)", ljListRec.Code)
	}

	ljDetRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(ljDetRec, httptest.NewRequest(http.MethodGet, "/learning-journeys/perjalanan-kompetensi-pemerintah-digital", nil))
	ljBody := ljDetRec.Body.String()
	if ljDetRec.Code != http.StatusOK || !strings.Contains(ljBody, "Belum Memenuhi Syarat") || !strings.Contains(ljBody, "Menata informasi tim") {
		t.Fatalf("GET /learning-journeys/perjalanan-kompetensi-pemerintah-digital missing Belum Memenuhi Syarat warning (status %d)", ljDetRec.Code)
	}
	if strings.Contains(ljBody, `style="`) || strings.Contains(ljBody, "<script>") {
		t.Fatalf("Learning Journey detail violated strict CSP")
	}
}

func TestFaseCSelectionAntiSkipSurveyMentors(t *testing.T) {
	exampleSite, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Anti-Skip ES module asset served cleanly
	jsRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(jsRec, httptest.NewRequest(http.MethodGet, "/assets/antiskip.mjs", nil))
	if jsRec.Code != http.StatusOK || !strings.Contains(jsRec.Body.String(), "enhanceAntiSkip") {
		t.Fatalf("GET /assets/antiskip.mjs failed (status %d)", jsRec.Code)
	}

	// 2. Training program detail renders Mentor section & strict CSP
	tpRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(tpRec, httptest.NewRequest(http.MethodGet, "/training-programs/manajemen-pengetahuan-instansi", nil))
	tpBody := tpRec.Body.String()
	if tpRec.Code != http.StatusOK || !strings.Contains(tpBody, "Mentor &amp; Fasilitator Program") || !strings.Contains(tpBody, "Dr. Rahmat Hidayat") {
		t.Fatalf("GET /training-programs/manajemen-pengetahuan-instansi missing mentors section (status %d)", tpRec.Code)
	}
	if strings.Contains(tpBody, `style="`) || strings.Contains(tpBody, "<script>") {
		t.Fatalf("Training program detail violated strict CSP")
	}

	// 3. Admin Mentors & Admin Surveys pages render cleanly with strict CSP in example mode
	for _, path := range []string{"/admin/mentors", "/admin/surveys"} {
		rec := httptest.NewRecorder()
		exampleSite.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", path, rec.Code)
		}
		if strings.Contains(body, `style="`) || strings.Contains(body, "<script>") {
			t.Fatalf("GET %s violated strict CSP", path)
		}
	}
}

func TestFaseDAILearningAssistantAndCSP(t *testing.T) {
	exampleSite, err := New("", "http://localhost:3100", "http://localhost:3101")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Assistant ES module & Home "Tanya AI" trigger
	jsRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(jsRec, httptest.NewRequest(http.MethodGet, "/assets/assistant.mjs", nil))
	if jsRec.Code != http.StatusOK || !strings.Contains(jsRec.Body.String(), "initAssistantModal") {
		t.Fatalf("GET /assets/assistant.mjs failed (status %d)", jsRec.Code)
	}

	homeRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(homeRec, httptest.NewRequest(http.MethodGet, "/", nil))
	homeBody := homeRec.Body.String()
	if homeRec.Code != http.StatusOK || !strings.Contains(homeBody, `id="ai-assistant-modal"`) || !strings.Contains(homeBody, "data-home-ask-ai") {
		t.Fatalf("Home missing AI Assistant modal or trigger (status %d)", homeRec.Code)
	}

	// 2. Non-JS SSR /assistant page with query & citations + strict CSP
	ssrRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(ssrRec, httptest.NewRequest(http.MethodGet, "/assistant?q=Apa+syarat+pelatihan+SPBE%3F", nil))
	ssrBody := ssrRec.Body.String()
	if ssrRec.Code != http.StatusOK || !strings.Contains(ssrBody, "Sumber Referensi Resmi") || !strings.Contains(ssrBody, "/training-programs/manajemen-pengetahuan-instansi") {
		t.Fatalf("GET /assistant?q=... missing answer or citations (status %d)", ssrRec.Code)
	}
	if strings.Contains(ssrBody, `style="`) || strings.Contains(ssrBody, "<script>") {
		t.Fatalf("GET /assistant violated strict CSP")
	}

	// 3. SSE streaming endpoint /api/public/assistant/chat
	chatReq := httptest.NewRequest(http.MethodPost, "/api/public/assistant/chat", strings.NewReader(`{"question":"Pelatihan yang buka?","stream":true}`))
	chatReq.Header.Set("Content-Type", "application/json")
	chatRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(chatRec, chatReq)
	if chatRec.Code != http.StatusOK || !strings.Contains(chatRec.Body.String(), "event: done") {
		t.Fatalf("POST /api/public/assistant/chat SSE failed (status %d)", chatRec.Code)
	}

	// 4. Admin AI Studio (/admin/ai-assistant & Playground) with strict CSP
	admRec := httptest.NewRecorder()
	exampleSite.ServeHTTP(admRec, httptest.NewRequest(http.MethodGet, "/admin/ai-assistant?test_q=target+jp", nil))
	admBody := admRec.Body.String()
	if admRec.Code != http.StatusOK || !strings.Contains(admBody, "Studio Konfigurasi &amp; Pembekalan AI") || !strings.Contains(admBody, "Lihat Konteks Grounding") {
		t.Fatalf("GET /admin/ai-assistant failed (status %d)", admRec.Code)
	}
	if strings.Contains(admBody, `style="`) || strings.Contains(admBody, "<script>") {
		t.Fatalf("GET /admin/ai-assistant violated strict CSP")
	}
}
