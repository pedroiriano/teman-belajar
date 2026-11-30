// Package nativeui serves the native presentation pilot using only the Go standard library.
package nativeui

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed templates/*.html assets/*
var files embed.FS

type site struct {
	api, portal, admin string
	auth               AuthConfig
	sessions           *sessionStore
	client             *http.Client
	templates          map[string]*template.Template
	cfgMu              sync.RWMutex
	cfgCache           *publicPlatformConfig
	cfgExpires         time.Time
}

type renderResponseWriter struct {
	http.ResponseWriter
	req *http.Request
}

type option struct {
	Value, Label string
}

type content struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Excerpt     string `json:"excerpt"`
	Summary     string `json:"summary"`
	Snippet     string `json:"snippet"`
	Body        string `json:"body"`
	Type        string `json:"content_type"`
	URL         string `json:"url"`
	PublishedAt string `json:"published_at"`
	StartAt     string `json:"start_at"`
	EndAt       string `json:"end_at"`
	Description string `json:"description"`
	Format          string   `json:"format"`
	Minutes         int      `json:"duration_minutes"`
	JPCredits       *float64 `json:"jp_credits,omitempty"`
	JPChannel       string   `json:"jp_channel,omitempty"`
	JPMode          string   `json:"jp_mode,omitempty"`
	JPLabel                  string   `json:"-"`
	JPChannelLabel           string   `json:"-"`
	AcademyName              string   `json:"academy_name,omitempty"`
	OrganizerName            string   `json:"organizer_name,omitempty"`
	ProgramYear              int      `json:"program_year,omitempty"`
	LocationName             string   `json:"location_name,omitempty"`
	DeliveryMode             string   `json:"delivery_mode,omitempty"`
	DeliveryLabel            string   `json:"-"`
	RegistrationOpen         bool     `json:"registration_open,omitempty"`
	PrerequisiteProgramSlugs []string `json:"prerequisite_program_slugs,omitempty"`
	EnrollmentCount          int      `json:"enrollment_count,omitempty"`
	WishlistCount   int      `json:"wishlist_count,omitempty"`
	ReviewCount     int      `json:"review_count,omitempty"`
	AverageRating   float64  `json:"average_rating,omitempty"`
	RatingLabel     string   `json:"-"`
	FeaturedMediaID string   `json:"featured_media_id"`
	Image           string `json:"-"`
	Alt         string `json:"-"`
	Artwork     string `json:"-"`
	Meta        string `json:"-"`
	SEO         struct {
		Title         string         `json:"seo_title"`
		Description   string         `json:"meta_description"`
		CanonicalPath string         `json:"canonical_path"`
		Image         string         `json:"open_graph_image_url"`
		Category      *taxonomyTerm  `json:"category,omitempty"`
		Tags          []taxonomyTerm `json:"tags,omitempty"`
	} `json:"seo"`
	Passport *apiPassport `json:"passport,omitempty"`
}

type apiPassport struct {
	KnowledgeKind     string   `json:"knowledge_kind"`
	SPBEDomain        string   `json:"spbe_domain"`
	OwnerOPDCode      string   `json:"owner_opd_code"`
	OwnerOPDName      string   `json:"owner_opd_name"`
	KIPClassification string   `json:"kip_classification"`
	ValidityStatus    string   `json:"validity_status"`
	ReviewCycleMonths int      `json:"review_cycle_months"`
	ReviewDueAt       string   `json:"review_due_at"`
	TLDRSummary       string   `json:"tldr_summary"`
	TLDRPoints        []string `json:"tldr_points"`
}

type page struct {
	Title, Description, Active, Query, Category, Sort, Error, Next, Previous string
	Section, SectionPath                                                     string
	Portal, Admin                                                            string
	Canonical, OGType, OGImage                                               string
	IsAdmin, Example, Live                                                   bool
	Total                                                                    int
	Items, Cards, Knowledge, Announcements, Related, PopularTrainings        []content
	HomeEvents                                                               []calendarEventItem
	HeroSlides                                                         []banner
	Article                                                            content
	Blocks                                                             []block
	Headings                                                           []block
	Passport                                                           *knowledgePassport
	ReadMinutes                                                        int
	Categories                                                         []option
	Queue                                                              []queueItem
	Trends                                                             []trend
	FAQ                                                                []faqGroup
	Learning                                                           *learningDetail
	Topics                                                             []topicNode
	Trail                                                              []topicNode
	Topic                                                              string
	Terms                                                              []taxonomyTerm
	Term                                                               *taxonomyTerm
	GalleryDetail                                                      *galleryDetailView
	Certificate                                                        *certificateView
	Webinars                                                           []webinarItem
	Reviews                                                            *reviewSummaryView
	StaticDoc                                                          *staticDocView
	LearnerPortal                                                      *learnerPortalView
	User                                                               *userView
	CSRFToken, CurrentPath, FlashKind, FlashMessage                    string
	AuthEnabled                                                        bool
	MyLearning                                                         *myLearningData
	Dashboard                                                          *dashboardData
	Profile                                                            *profileData
	Transcript                                                         *transcriptData
	Notifications                                                      *notificationsData
	LiveWebinars                                                       []liveWebinarView
	LiveWebinar                                                        *liveWebinarView
	Engagement                                                         *engagementState
	Enrollment                                                         *enrollmentStateView
	MyReview                                                           *myReviewView
	MicroProgress                                                      *microProgressView
	AdminMode                                                          bool
	StandaloneLogin                                                    bool
	AdminDash                                                          *adminDashData
	AdminOps                                                           *adminOpsData
	AdminKnowledge                                                     *adminKnowledgeData
	AdminEditorial      *adminEditorialData
	AdminLearning       *adminLearningData
	AdminSearch         *adminSearchData
	AdminHierarchy      *adminHierarchyData
	AdminSchedules      *adminSchedulesData
	AdminChangeRequests *adminChangeRequestsData
	AdminCertificates   *adminCertificatesData
	AdminWorkflow       *adminWorkflowData
	AdminReports        *adminReportsData
	AdminMoodleEvents   *adminMoodleEventsPageData
	AdminJP             *adminJPPageData
	JPProfile           *jpProfilePageData
	JPSummary           *jpSummaryView
	Calendar            *calendarMonthView
	PublicConfig        *publicPlatformConfig
	TrainingFilter      *trainingCatalogFilter
	Journeys            []learningJourneyView
	Journey             *learningJourneyView
	Mentors             []mentorView
	MySurvey            *surveyView
	MyMentorFeedbacks   []mentorFeedbackView
	AdminMentors        *adminMentorsPageData
	AdminSurveys        *adminSurveysPageData
	Assistant           *assistantPageData
	AdminAssistant      *adminAssistantPageData
	Community           *communityPageData
	CommunityDetail     *communityDetailPageData
	AdminCommunity      *adminCommunityPageData
}

type publicPlatformConfig struct {
	Tagline        string
	LogoURL        string
	BannerEnabled  bool
	BannerTitle    string
	BannerBody     string
	BannerHref     string
	FooterSummary  string
	ContactEmail   string
	ContactLabel   string
	ContactHref    string
	SEODefaultTitle string
	SEODefaultDesc  string
}

type knowledgePassport struct {
	Kind           string
	Domain         string
	Owner          string
	Classification string
	Validity       string
	ReviewCycle    string
	Takeaways      []string
}

type block struct {
	Kind, Text, URL, ID string
	HTML                template.HTML
}
type queueItem struct{ ID, Title, Type, State, Date string }
type trend struct {
	Label string
	Count int
}

var categories = []option{
	{"", "Semua"}, {"training_program", "Pelatihan penuh"}, {"course", "Kursus Moodle"},
	{"learning_journey", "Learning Journey"}, {"learning_path", "Jalur belajar"}, {"microlearning", "Pembelajaran singkat"},
	{"webinar", "Webinar & Live"}, {"knowledge", "Pengetahuan"},
	{"news", "Berita"}, {"announcement", "Pengumuman"}, {"faq", "FAQ"},
	{"media_collection", "Galeri media"}, {"community", "Komunitas Belajar"},
}

// New creates a preview server. The optional API origin is used for public GET requests.
func New(apiOrigin, portalOrigin, adminOrigin string) (http.Handler, error) {
	return NewWithAuth(apiOrigin, portalOrigin, adminOrigin, AuthConfig{})
}

// NewWithAuth creates the Native UI server with optional Keycloak OIDC BFF authentication (ADR-023 Phase 2).
func NewWithAuth(apiOrigin, portalOrigin, adminOrigin string, auth AuthConfig) (http.Handler, error) {
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return newSiteWithAuth(apiOrigin, portalOrigin, adminOrigin, auth, client)
}

func newSite(apiOrigin, portalOrigin, adminOrigin string, client *http.Client) (http.Handler, error) {
	return newSiteWithAuth(apiOrigin, portalOrigin, adminOrigin, AuthConfig{}, client)
}

func newSiteWithAuth(apiOrigin, portalOrigin, adminOrigin string, auth AuthConfig, client *http.Client) (http.Handler, error) {
	for _, origin := range []string{apiOrigin, portalOrigin, adminOrigin} {
		if origin != "" && !validOrigin(origin) {
			return nil, errors.New("origin preview harus berupa URL HTTP(S) tanpa path, query, atau kredensial")
		}
	}
	if portalOrigin == "" || adminOrigin == "" {
		return nil, errors.New("origin Portal dan Admin wajib ditetapkan")
	}
	s := &site{
		api: strings.TrimRight(apiOrigin, "/"), portal: strings.TrimRight(portalOrigin, "/"),
		admin:     strings.TrimRight(adminOrigin, "/"),
		auth:      auth,
		sessions:  newSessionStore(),
		client:    client,
		templates: make(map[string]*template.Template),
	}
	functions := template.FuncMap{
		"typeLabel":   typeLabel,
		"dateLabel":   dateLabel,
		"timeLabel":   timeLabel,
		"adminStatus":         adminStatusLabel,
		"adminModule":         adminModuleLabel,
		"adminModuleHref":     adminModuleHref,
		"adminItemHref":       adminItemHref,
		"isAdminUser": func(u *userView) bool {
			return u != nil && isAdminRoleList(u.Roles)
		},
		"enrollmentDonutJSON": enrollmentDonutJSON,
		"jpFmt":               jpFmt,
		"jpASNCategory":       jpASNCategoryLabel,
		"derefFloat": func(p *float64) float64 {
			if p == nil {
				return 0
			}
			return *p
		},
		"mdBlocks": articleBlocks,
		"displayRoles": func(roles []string) []string {
			var out []string
			for _, role := range roles {
				r := strings.TrimSpace(role)
				low := strings.ToLower(r)
				if r == "" || low == "offline_access" || low == "uma_authorization" || strings.HasPrefix(low, "default-roles-") {
					continue
				}
				out = append(out, r)
			}
			if len(out) == 0 {
				return []string{"Pembelajar"}
			}
			return out
		},
		"adminBreadcrumb": adminBreadcrumbInfo,
		"joinLines":   func(xs []string) string { return strings.Join(xs, "\n") },
		"joinComma":   func(xs []string) string { return strings.Join(xs, ", ") },
		"slideNum":    func(i int) string { return fmt.Sprintf("%02d", i+1) },
		"pctInt":      func(v float64) int { return int(v + 0.5) },
		"toJSON": func(v any) string {
			b, err := json.Marshal(v)
			if err != nil {
				return "{}"
			}
			return string(b)
		},
		"dict": func(pairs ...any) map[string]any {
			m := make(map[string]any, len(pairs)/2)
			for i := 0; i+1 < len(pairs); i += 2 {
				if k, ok := pairs[i].(string); ok {
					m[k] = pairs[i+1]
				}
			}
			return m
		},
		"dashBarJSON": func(rows []adminBreakdownRow) string {
			type item struct {
				Label      string `json:"label"`
				ShortLabel string `json:"shortLabel"`
				Value      int    `json:"value"`
				Detail     string `json:"detail"`
				Href       string `json:"href"`
				Tone       string `json:"tone"`
			}
			shortMap := map[string]string{
				"Pusat Pengetahuan":    "Pengetahuan",
				"Berita":               "Berita",
				"Pengumuman":           "Pengumuman",
				"FAQ & Bantuan":        "FAQ",
				"Pelatihan Penuh":      "Pelatihan",
				"Pembelajaran Singkat": "Micro",
				"Jalur Belajar":        "Jalur",
			}
			var items []item
			for _, r := range rows {
				short := shortMap[r.Module]
				if short == "" {
					short = r.Module
					if len(short) > 11 {
						short = short[:11]
					}
				}
				items = append(items, item{
					Label: r.Module, ShortLabel: short, Value: r.Published,
					Detail: fmt.Sprintf("Draf %d · Tinjau %d · Terbit %d", r.Draft, r.InReview, r.Published),
					Href: r.Href, Tone: "primary",
				})
			}
			b, _ := json.Marshal(map[string]any{"type": "bar", "title": "Publikasi per Modul", "items": items})
			return string(b)
		},
		"slaDonutJSON": func(d *adminDashData) string {
			if d == nil {
				return "{}"
			}
			total := len(d.ReviewQueue)
			okCnt := total - d.SLAWarning - d.SLABreached
			if okCnt < 0 {
				okCnt = 0
			}
			if total == 0 {
				okCnt = 1
			}
			items := []map[string]any{
				{"label": "Aman (<36 jam)", "value": okCnt, "tone": "primary", "href": "/admin/review-queue"},
				{"label": "Peringatan (36-48j)", "value": d.SLAWarning, "tone": "warn", "href": "/admin/review-queue"},
				{"label": "Lewat SLA (>48j)", "value": d.SLABreached, "tone": "danger", "href": "/admin/review-queue"},
			}
			b, _ := json.Marshal(map[string]any{
				"type": "donut", "title": "Kepatuhan SLA 48 Jam",
				"centerLabel": fmt.Sprintf("%d%%", d.SLACompliance), "centerSub": "Patuh SLA",
				"items": items,
			})
			return string(b)
		},
		"healthDonutJSON": func(o *adminOpsData) string {
			if o == nil {
				return "{}"
			}
			met := o.MetCount
			if met == 0 && o.WarningCount == 0 && o.BreachedCount == 0 {
				met = 1
			}
			items := []map[string]any{
				{"label": "Terpenuhi (Met)", "value": met, "tone": "primary"},
				{"label": "Peringatan", "value": o.WarningCount, "tone": "warn"},
				{"label": "Terlampaui", "value": o.BreachedCount, "tone": "danger"},
			}
			b, _ := json.Marshal(map[string]any{
				"type": "donut", "title": "SLA Integrasi",
				"centerLabel": o.SLAComplianceText, "centerSub": "SLA Integrasi",
				"items": items,
			})
			return string(b)
		},
	}
	for _, name := range []string{
		"home", "news", "article", "search", "help", "gallery", "gallery_detail", "taxonomy",
		"verify", "webinars", "events", "static_doc", "learner_space", "my_learning", "learner_dashboard",
		"profile", "transcript", "notifications", "catalog", "learning", "journey_list", "journey_detail", "admin", "editor", "error",
		"admin_login", "admin_dashboard", "admin_review_queue", "admin_knowledge", "admin_knowledge_detail",
		"admin_editorial_list", "admin_learning_list", "admin_ops", "admin_search",
		"admin_hierarchy", "admin_schedules", "admin_change_requests", "admin_certificates",
		"admin_workflow", "admin_reports", "admin_moodle_events", "admin_jp", "jp_profile", "admin_mentors", "admin_surveys", "assistant", "admin_assistant", "community", "community_detail", "admin_community",
	} {
		parsed, err := template.New("shell").Funcs(functions).ParseFS(files, "templates/shell.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		s.templates[name] = parsed
	}
	assets, err := fs.Sub(files, "assets")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /robots.txt", s.robotsTxt)
	mux.HandleFunc("GET /sitemap.xml", s.sitemapXML)
	mux.HandleFunc("GET /manifest.webmanifest", s.manifestWebApp)
	mux.HandleFunc("GET /sw.js", s.serviceWorkerJS)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(assets)))
	mux.HandleFunc("GET /auth/login", s.authLogin)
	mux.HandleFunc("GET /auth/callback", s.authCallback)
	mux.HandleFunc("POST /auth/logout", s.authLogout)
	mux.HandleFunc("GET /auth/logout", s.authLogout)
	if s.auth.AdminMode {
		mux.HandleFunc("GET /{$}", s.adminLanding)
	} else {
		mux.HandleFunc("GET /{$}", s.home)
	}
	mux.HandleFunc("GET /news", s.news)
	mux.HandleFunc("GET /news/{slug}", s.editorialDetail(newsSection))
	mux.HandleFunc("GET /announcements", s.editorialList(announcementsSection))
	mux.HandleFunc("GET /announcements/{slug}", s.editorialDetail(announcementsSection))
	mux.HandleFunc("GET /knowledge", s.knowledge)
	mux.HandleFunc("GET /knowledge/{slug}", s.editorialDetail(knowledgeSection))
	mux.HandleFunc("GET /knowledge/topics/{id}", s.knowledge)
	mux.HandleFunc("GET /categories", s.taxonomyList("categories"))
	mux.HandleFunc("GET /categories/{slug}", s.taxonomyDetail("categories"))
	mux.HandleFunc("GET /tags", s.taxonomyList("tags"))
	mux.HandleFunc("GET /tags/{slug}", s.taxonomyDetail("tags"))
	mux.HandleFunc("GET /catalog", s.catalog)
	for _, section := range learningSections {
		mux.HandleFunc("GET "+section.Path, s.learningList(section))
		mux.HandleFunc("GET "+section.Path+"/{slug}", s.learningDetail(section))
	}
	mux.HandleFunc("GET /learning-journeys", s.learningJourneysList)
	mux.HandleFunc("GET /learning-journeys/{slug}", s.learningJourneyDetail)
	mux.HandleFunc("GET /webinars", s.webinars)
	mux.HandleFunc("GET /webinars/{id}", s.webinars)
	mux.HandleFunc("POST /webinars/{id}/register", s.webinarAction(true))
	mux.HandleFunc("POST /webinars/{id}/cancel", s.webinarAction(false))
	mux.HandleFunc("GET /events", s.publicEventsPage)
	mux.HandleFunc("GET /calendar", func(w http.ResponseWriter, r *http.Request) {
		target := "/events"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusFound) // #nosec G710 -- hardcoded relative internal /events path
	})
	mux.HandleFunc("GET /events.ics", s.eventICSExport)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /assistant", s.publicAssistantPage)
	mux.HandleFunc("GET /community", s.communityListPage)
	mux.HandleFunc("POST /community", s.communityCreateTopic)
	mux.HandleFunc("POST /community/votes", s.communityToggleVote)
	mux.HandleFunc("GET /community/{slug}", s.communityDetailPage)
	mux.HandleFunc("POST /community/{slug}/replies", s.communityCreateReply)
	mux.HandleFunc("GET /api/public/assistant/status", s.publicAssistantStatusAPI)
	mux.HandleFunc("POST /api/public/assistant/chat", s.publicAssistantChatAPI)
	mux.HandleFunc("GET /api/public/global-search", s.publicGlobalSearchAPI)
	mux.HandleFunc("POST /api/telemetry/event", s.publicTelemetryProxy)
	mux.HandleFunc("GET /preview/suggestions", s.suggestions)
	mux.HandleFunc("GET /preview/media/{id}", s.media)
	mux.HandleFunc("GET /media/{id}", s.media)
	mux.HandleFunc("GET /api/v1/media/{id}/content", s.media)
	mux.HandleFunc("GET /help", s.help)
	mux.HandleFunc("GET /certificates/verify", s.verifyCertificate)
	mux.HandleFunc("GET /about", s.aboutPage)
	mux.HandleFunc("GET /privacy", s.privacyPage)
	mux.HandleFunc("GET /terms", s.termsPage)
	mux.HandleFunc("GET /media-gallery", s.gallery)
	mux.HandleFunc("GET /media-gallery/{slug}", s.galleryDetail)
	mux.HandleFunc("GET /my-learning", s.myLearningPage)
	if s.auth.AdminMode {
		mux.HandleFunc("GET /dashboard", s.dashboard)
		mux.HandleFunc("GET /dashboard/{rest...}", func(w http.ResponseWriter, r *http.Request) {
			rest := strings.TrimLeft(r.PathValue("rest"), "/")
			target := "/admin"
			if rest != "" {
				target = "/admin/" + rest
			}
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusFound) // #nosec G710 -- hardcoded relative internal /admin prefix
		})
	} else {
		mux.HandleFunc("GET /dashboard", s.learnerDashboardPage)
	}
	mux.HandleFunc("GET /profile", s.profilePage)
	mux.HandleFunc("GET /profile/transcript", s.transcriptPage)
	mux.HandleFunc("GET /profile/jp", s.jpProfilePage)
	mux.HandleFunc("POST /profile/jp/sync", s.jpLearnerSync)
	mux.HandleFunc("POST /profile/jp/profile", s.jpLearnerProfileSave)
	mux.HandleFunc("POST /profile/jp/claims", s.jpLearnerClaimSubmit)
	mux.HandleFunc("GET /profile/jp/export", s.jpLearnerExportCSV)
	mux.HandleFunc("GET /notifications", s.notificationsPage)
	mux.HandleFunc("POST /notifications/read", s.notifMarkRead)
	mux.HandleFunc("POST /notifications/read-all", s.notifMarkAllRead)
	mux.HandleFunc("POST /notifications/preferences", s.notifSavePreference)
	mux.HandleFunc("POST /notifications/preferences/bulk", s.notifSaveAllPreferences(false))
	mux.HandleFunc("GET /api/notifications/preview", s.notifPreviewAPI)
	mux.HandleFunc("POST /api/notifications/read-all", s.notifMarkAllReadAPI)
	mux.HandleFunc("POST /api/notifications/{id}/read", s.notifMarkReadAPI)
	mux.HandleFunc("GET /admin/notifications", s.adminNotificationsPage)
	mux.HandleFunc("POST /admin/notifications/read", s.adminNotifMarkRead)
	mux.HandleFunc("POST /admin/notifications/read-all", s.adminNotifMarkAllRead)
	mux.HandleFunc("POST /admin/notifications/preferences", s.adminNotifSavePreference)
	mux.HandleFunc("POST /admin/notifications/preferences/bulk", s.notifSaveAllPreferences(true))
	mux.HandleFunc("GET /admin/api/sidebar-badges", s.adminSidebarBadgesAPI)
	mux.HandleFunc("POST /actions/bookmark", s.actionBookmark)
	mux.HandleFunc("POST /actions/rating", s.actionRating)
	mux.HandleFunc("POST /actions/enroll/{slug}", s.actionEnroll)
	mux.HandleFunc("POST /actions/enroll/{slug}/document", s.actionSubmitEnrollmentDoc)
	mux.HandleFunc("POST /actions/survey/{slug}", s.actionSubmitSurvey)
	mux.HandleFunc("POST /actions/mentor-feedback/{slug}", s.actionSubmitMentorFeedback)
	mux.HandleFunc("GET /api/media-progress/{targetType}/{targetId}", s.mediaProgressGetAPI)
	mux.HandleFunc("POST /api/media-progress/heartbeat", s.mediaProgressHeartbeatAPI)
	mux.HandleFunc("POST /actions/reviews/{slug}", s.actionSubmitReview)
	mux.HandleFunc("POST /actions/reviews/{slug}/delete", s.actionDeleteReview)
	mux.HandleFunc("POST /actions/microlearning/{id}/progress", s.actionMicroProgress)
	// Admin Operational Workspace (ADR-023 Phase 3 & Full Management Studio)
	mux.HandleFunc("GET /admin", s.dashboard)
	mux.HandleFunc("GET /admin/search", s.adminGlobalSearchPage)
	mux.HandleFunc("GET /admin/api/search", s.adminGlobalSearchAPI)
	mux.HandleFunc("GET /admin/api/media/policy", s.adminMediaPolicyAPI)
	mux.HandleFunc("POST /admin/api/media/upload", s.adminMediaUploadAPI)
	mux.HandleFunc("GET /admin/api/learning-paths/options", s.adminJSONProxy(func(*http.Request) string { return "/api/v1/admin/learning-paths/options" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/learning-paths/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/learning-paths/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/training-programs/course-options", s.adminJSONProxy(func(*http.Request) string { return "/api/v1/admin/training-programs/course-options" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/training-programs/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/training-programs/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/media-library/options", s.adminJSONProxy(func(*http.Request) string { return "/api/v1/admin/media?page=1&page_size=50" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/media-gallery/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/media-collections/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/media/{id}/usages", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/media/" + url.PathEscape(r.PathValue("id")) + "/usages" }, `{"usages":[]}`))
	mux.HandleFunc("GET /admin/api/microlearning/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/microlearning/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/webinars/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/webinars/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/enrollments/{id}/progress", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/enrollments/" + url.PathEscape(r.PathValue("id")) + "/progress" }, `{}`))
	mux.HandleFunc("GET /admin/api/news/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/news/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/news/{id}/revisions", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/news/" + url.PathEscape(r.PathValue("id")) + "/revisions" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/announcements/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/announcements/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/announcements/{id}/revisions", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/announcements/" + url.PathEscape(r.PathValue("id")) + "/revisions" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/discoverability/{contentType}/{id}", s.adminJSONProxy(func(r *http.Request) string {
		return "/api/v1/admin/discoverability/" + url.PathEscape(r.PathValue("contentType")) + "/" + url.PathEscape(r.PathValue("id"))
	}, `{}`))
	mux.HandleFunc("GET /admin/api/taxonomy/categories", s.adminJSONProxy(func(*http.Request) string { return "/api/v1/admin/taxonomy/categories?include_archived=false" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/taxonomy/tags", s.adminJSONProxy(func(*http.Request) string { return "/api/v1/admin/taxonomy/tags?include_archived=false" }, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/audit/{id}", s.adminJSONProxy(func(r *http.Request) string { return "/api/v1/admin/audit-events/" + url.PathEscape(r.PathValue("id")) }, `{}`))
	mux.HandleFunc("GET /admin/api/review-notes/{entityType}/{entityId}", s.adminJSONProxy(func(r *http.Request) string {
		return "/api/v1/admin/review-notes/" + url.PathEscape(r.PathValue("entityType")) + "/" + url.PathEscape(r.PathValue("entityId")) + "?limit=50"
	}, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/moodle/events/{id}", s.adminJSONProxy(func(r *http.Request) string {
		return "/api/v1/admin/moodle/events/" + url.PathEscape(r.PathValue("id"))
	}, `{}`))
	mux.HandleFunc("GET /admin/api/change-requests/targets", s.adminJSONProxy(func(r *http.Request) string {
		return "/api/v1/admin/content-change-requests/targets?entity_type=" + url.QueryEscape(r.URL.Query().Get("entity_type")) + "&q=" + url.QueryEscape(r.URL.Query().Get("q"))
	}, `{"data":[]}`))
	mux.HandleFunc("GET /admin/api/drafts/{key}", s.adminDraftProxy)
	mux.HandleFunc("PUT /admin/api/drafts/{key}", s.adminDraftProxy)
	mux.HandleFunc("DELETE /admin/api/drafts/{key}", s.adminDraftProxy)
	mux.HandleFunc("POST /admin/bulk-transition", s.adminBulkTransition)
	mux.HandleFunc("POST /admin/discoverability/{contentType}/{id}", s.adminDiscoverabilitySave)
	mux.HandleFunc("GET /admin/editor", func(w http.ResponseWriter, r *http.Request) {
		if s.auth.Enabled() {
			if _, handled := s.requireAdmin(w, r); handled {
				return
			}
		}
		s.editor(w, r)
	})
	mux.HandleFunc("POST /admin/editor", s.validateEditor)
	mux.HandleFunc("GET /admin/review-queue", s.adminReviewQueue)
	mux.HandleFunc("POST /admin/review-queue/transition", s.adminReviewTransition)
	mux.HandleFunc("GET /admin/workflow", s.adminWorkflowKanban)
	mux.HandleFunc("POST /admin/review-notes", s.adminReviewNotesCreate)
	mux.HandleFunc("GET /admin/knowledge", s.adminKnowledgeList)
	mux.HandleFunc("POST /admin/knowledge", s.adminKnowledgeCreate)
	mux.HandleFunc("GET /admin/knowledge/{id}", s.adminKnowledgeDetail)
	mux.HandleFunc("POST /admin/knowledge/{id}/revision", s.adminKnowledgeRevision)
	mux.HandleFunc("POST /admin/knowledge/{id}/passport", s.adminKnowledgePassport)
	mux.HandleFunc("POST /admin/knowledge/{id}/primary-node", s.adminKnowledgePrimaryNode)
	mux.HandleFunc("POST /admin/knowledge/{id}/scan", s.adminKnowledgeScan)
	mux.HandleFunc("POST /admin/knowledge/{id}/transition", s.adminKnowledgeTransition)
	mux.HandleFunc("GET /admin/knowledge-hierarchy", s.adminKnowledgeHierarchy)
	mux.HandleFunc("POST /admin/knowledge-hierarchy/nodes", s.adminKnowledgeHierarchyCreate)
	mux.HandleFunc("POST /admin/knowledge-hierarchy/nodes/{id}/update", s.adminKnowledgeHierarchyUpdate)
	mux.HandleFunc("POST /admin/knowledge-hierarchy/nodes/{id}/move", s.adminKnowledgeHierarchyMove)
	mux.HandleFunc("POST /admin/knowledge-hierarchy/nodes/{id}/reorder", s.adminKnowledgeHierarchyReorder)
	mux.HandleFunc("POST /admin/knowledge-hierarchy/nodes/{id}/archive", s.adminKnowledgeHierarchyArchive)
	mux.HandleFunc("GET /admin/schedules", s.adminSchedulesPage)
	mux.HandleFunc("POST /admin/schedules", s.adminScheduleCreate)
	mux.HandleFunc("POST /admin/schedules/{id}/cancel", s.adminScheduleAction("cancel"))
	mux.HandleFunc("POST /admin/schedules/{id}/publish-now", s.adminScheduleAction("publish-now"))
	mux.HandleFunc("POST /admin/recommendations/pins", s.adminPinCreate)
	mux.HandleFunc("POST /admin/recommendations/pins/{id}/delete", s.adminPinDelete)
	mux.HandleFunc("GET /admin/change-requests", s.adminChangeRequestsPage)
	mux.HandleFunc("POST /admin/change-requests", s.adminChangeRequestCreate)
	mux.HandleFunc("POST /admin/change-requests/{id}/decision", s.adminChangeRequestDecision)
	mux.HandleFunc("GET /admin/news", s.adminEditorialList("news", "Berita", "Kelola berita resmi Teman Belajar, draf artikel, dan alur publikasi.", "/api/v1/admin/news?page=1&page_size=50", "/admin/news"))
	mux.HandleFunc("POST /admin/news", s.adminNewsCreate)
	mux.HandleFunc("POST /admin/news/{id}/update", s.adminNewsUpdate)
	mux.HandleFunc("POST /admin/news/{id}/rollback", s.adminCMSRollback("news"))
	mux.HandleFunc("POST /admin/news/{id}/transition", s.adminSimpleTransition("/api/v1/admin/news", "/admin/news"))
	mux.HandleFunc("GET /admin/announcements", s.adminEditorialList("announcements", "Pengumuman", "Kelola pengumuman resmi dan pemberitahuan jadwal operasional.", "/api/v1/admin/announcements?page=1&page_size=50", "/admin/announcements"))
	mux.HandleFunc("POST /admin/announcements", s.adminAnnouncementCreate)
	mux.HandleFunc("POST /admin/announcements/{id}/update", s.adminAnnouncementUpdate)
	mux.HandleFunc("POST /admin/announcements/{id}/rollback", s.adminCMSRollback("announcements"))
	mux.HandleFunc("POST /admin/announcements/{id}/transition", s.adminSimpleTransition("/api/v1/admin/announcements", "/admin/announcements"))
	mux.HandleFunc("GET /admin/faqs", s.adminEditorialList("faqs", "FAQ & Bantuan", "Kelola kategori dan daftar pertanyaan Pusat Bantuan dengan tampilan akordeon eksklusif.", "/api/v1/admin/faqs/items?page=1&page_size=50", "/admin/faqs/items"))
	mux.HandleFunc("POST /admin/faqs/categories", s.adminFAQCategoryCreate)
	mux.HandleFunc("POST /admin/faqs/categories/{id}/archive", s.adminFAQCategoryArchive)
	mux.HandleFunc("POST /admin/faqs/items", s.adminFAQItemCreate)
	mux.HandleFunc("POST /admin/faqs/items/{id}/update", s.adminFAQItemUpdate)
	mux.HandleFunc("POST /admin/faqs/items/{id}/transition", s.adminSimpleTransition("/api/v1/admin/faqs/items", "/admin/faqs"))
	mux.HandleFunc("GET /admin/banners", s.adminEditorialList("banners", "Banner Beranda", "Kelola slide utama halaman beranda portal, tautan CTA, dan status penayangannya.", "/api/v1/admin/banners?page=1&page_size=50", "/admin/banners"))
	mux.HandleFunc("POST /admin/banners", s.adminBannerCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/banners/{id}/update", s.adminBannerCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/banners/{id}/move", s.adminBannerMove)
	mux.HandleFunc("POST /admin/banners/{id}/toggle", s.adminBannerToggle)
	mux.HandleFunc("POST /admin/banners/{id}/delete", s.adminBannerDelete)
	mux.HandleFunc("GET /admin/taxonomy", s.adminEditorialList("taxonomy", "Kategori & Tag (Taksonomi)", "Kelola struktur kategori dan tag topik untuk konsistensi katalog.", "/api/v1/admin/taxonomy/categories?page=1&page_size=50", "/admin/taxonomy"))
	mux.HandleFunc("POST /admin/taxonomy", s.adminTaxonomyCreate)
	mux.HandleFunc("POST /admin/taxonomy/{kind}/{id}/archive", s.adminTaxonomyArchive)
	mux.HandleFunc("GET /admin/media-gallery", s.adminEditorialList("media_gallery", "Galeri Media", "Kelola koleksi dokumentasi foto dan video beserta pemilih aset Pustaka Media.", "/api/v1/admin/media-collections?page=1&page_size=50", "/admin/media-gallery"))
	mux.HandleFunc("POST /admin/media-gallery", s.adminMediaGalleryCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/media-gallery/{id}/update", s.adminMediaGalleryCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/media-gallery/{id}/transition", s.adminMediaGalleryTransition)
	mux.HandleFunc("GET /admin/media", s.adminEditorialList("media", "Pustaka Media", "Unggah via Dropzone, ubah metadata tampilan, dan jelajahi aset dalam tampilan Simetris, Bento Grid, atau Daftar.", "/api/v1/admin/media?page=1&page_size=50", "/admin/media/upload"))
	mux.HandleFunc("POST /admin/media/upload", s.adminMediaUpload)
	mux.HandleFunc("GET /admin/media/{id}/content", s.adminMediaContentProxy)
	mux.HandleFunc("POST /admin/media/{id}/rename", s.adminMediaRename)
	mux.HandleFunc("POST /admin/media/{id}/detach", s.adminMediaDetach)
	mux.HandleFunc("POST /admin/media/{id}/archive", s.adminMediaArchive)
	mux.HandleFunc("GET /admin/training-programs", s.adminLearningList("training_programs", "Pelatihan Penuh", "Kelola program pelatihan terstruktur, gelombang jadwal, dan publikasi.", "/api/v1/admin/training-programs?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/training-programs", s.adminTrainingCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/training-programs/{id}/update", s.adminTrainingCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/training-programs/{id}/transition", s.adminSimpleTransition("/api/v1/admin/training-programs", "/admin/training-programs"))
	mux.HandleFunc("GET /admin/enrollments", s.adminLearningList("enrollments", "Pendaftaran Peserta", "Verifikasi, konfirmasi, tolak, atau daftarkan peserta pelatihan secara manual.", "/api/v1/admin/enrollments?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/enrollments/manual", s.adminEnrollmentManual)
	mux.HandleFunc("POST /admin/enrollments/{id}/confirm", s.adminEnrollmentDecision(true))
	mux.HandleFunc("POST /admin/enrollments/{id}/reject", s.adminEnrollmentDecision(false))
	mux.HandleFunc("POST /admin/enrollments/{id}/verify-document", s.adminEnrollmentVerifyDoc)
	mux.HandleFunc("POST /admin/enrollments/{id}/substance-test", s.adminEnrollmentSubstanceTest)
	mux.HandleFunc("POST /admin/enrollments/{id}/promote-waitlist", s.adminEnrollmentPromoteWaitlist)
	mux.HandleFunc("GET /admin/mentors", s.adminMentorsPage)
	mux.HandleFunc("POST /admin/mentors", s.adminMentorCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/mentors/{id}/update", s.adminMentorCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/mentors/{id}/assign", s.adminMentorAssign)
	mux.HandleFunc("GET /admin/mentors/feedbacks/export", s.adminMentorFeedbackExportCSV)
	mux.HandleFunc("GET /admin/surveys", s.adminSurveysPage)
	mux.HandleFunc("GET /admin/course-reviews", s.adminLearningList("course_reviews", "Moderasi Ulasan Peserta", "Tinjau ulasan peserta pelatihan dan kelola status penayangannya.", "/api/v1/admin/training-programs/reviews?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/course-reviews/{id}/status", s.adminCourseReviewStatus)
	mux.HandleFunc("GET /admin/microlearning", s.adminLearningList("microlearning", "Pembelajaran Singkat", "Buat dan kelola modul microlearning ringkas berdurasi 5–15 menit.", "/api/v1/admin/microlearning?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/microlearning", s.adminMicrolearningCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/microlearning/{id}/update", s.adminMicrolearningCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/microlearning/{id}/transition", s.adminSimpleTransition("/api/v1/admin/microlearning", "/admin/microlearning"))
	mux.HandleFunc("GET /admin/learning-paths", s.adminLearningList("learning_paths", "Jalur Belajar", "Susun, ubah, dan publikasikan rangkaian kompetensi bertahap.", "/api/v1/admin/learning-paths?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/learning-paths", s.adminLearningPathCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/learning-paths/{id}/update", s.adminLearningPathCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/learning-paths/{id}/revisions", s.adminLearningPathNewRevision)
	mux.HandleFunc("POST /admin/learning-paths/{id}/transition", s.adminSimpleTransition("/api/v1/admin/learning-paths", "/admin/learning-paths"))
	mux.HandleFunc("GET /admin/learning-journeys", s.adminLearningList("learning_journeys", "Learning Journey", "Gabungkan beberapa Learning Path berjenjang menjadi satu peta pengembangan kompetensi.", "/api/v1/admin/learning-journeys?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/learning-journeys", s.adminLearningJourneyCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/learning-journeys/{id}/update", s.adminLearningJourneyCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/learning-journeys/{id}/transition", s.adminSimpleTransition("/api/v1/admin/learning-journeys", "/admin/learning-journeys"))
	mux.HandleFunc("GET /admin/webinars", s.adminLearningList("webinars", "Webinar & Sesi Live", "Kelola jadwal webinar interaktif, narasumber, kehadiran peserta, tautan sesi, dan rekaman.", "/api/v1/admin/webinars?page=1&page_size=50"))
	mux.HandleFunc("POST /admin/webinars", s.adminWebinarCreateOrUpdate(false))
	mux.HandleFunc("POST /admin/webinars/{id}/update", s.adminWebinarCreateOrUpdate(true))
	mux.HandleFunc("POST /admin/webinars/{id}/attendance", s.adminWebinarAttendance)
	mux.HandleFunc("POST /admin/api/webinars/{id}/attendance", s.adminWebinarAttendanceAPI)
	mux.HandleFunc("POST /admin/webinars/{id}/delete", s.adminWebinarDelete)
	mux.HandleFunc("GET /admin/certificates", s.adminCertificatesPage)
	mux.HandleFunc("GET /admin/community", s.adminCommunityPage)
	mux.HandleFunc("POST /admin/community/topics/{id}/moderate", s.adminCommunityModerateTopic)
	mux.HandleFunc("POST /admin/community/replies/{id}/moderate", s.adminCommunityModerateReply)
	mux.HandleFunc("GET /admin/jp", s.adminJPPage)
	mux.HandleFunc("POST /admin/jp/claims/{id}/review", s.adminJPClaimReview)
	mux.HandleFunc("POST /admin/jp/ledger/revoke", s.adminJPLedgerRevoke)
	mux.HandleFunc("POST /admin/jp/ledger/{id}/revoke", s.adminJPLedgerRevoke)
	mux.HandleFunc("POST /admin/jp/profiles/{userSubject}", s.adminJPProfileUpdate)
	mux.HandleFunc("POST /admin/jp/policies/{year}", s.adminJPPolicySave)
	mux.HandleFunc("GET /admin/jp/export", s.adminJPExportCSV)
	mux.HandleFunc("GET /admin/statistics", s.adminStatistics)
	mux.HandleFunc("GET /admin/reports", s.adminReportsPage)
	mux.HandleFunc("GET /admin/integration-health", s.adminIntegrationHealth)
	mux.HandleFunc("GET /admin/moodle-events", s.adminMoodleEventsPage)
	mux.HandleFunc("POST /admin/moodle/events/{id}/requeue", s.adminMoodleEventRequeue)
	mux.HandleFunc("GET /admin/audit", s.adminAudit)
	mux.HandleFunc("GET /admin/audit/export", s.adminAuditExport)
	mux.HandleFunc("GET /admin/settings", s.adminSettings)
	mux.HandleFunc("POST /admin/settings/save", s.adminSettingsSave)
	mux.HandleFunc("POST /admin/settings/rollback", s.adminSettingsRollback)
	mux.HandleFunc("GET /admin/ai-assistant", s.adminAssistantPage)
	mux.HandleFunc("POST /admin/ai-assistant/settings", s.adminAssistantSaveSettings)
	mux.HandleFunc("POST /admin/ai-assistant/knowledge", s.adminAssistantKnowledgeSave(false))
	mux.HandleFunc("POST /admin/ai-assistant/knowledge/{id}/update", s.adminAssistantKnowledgeSave(true))
	mux.HandleFunc("POST /admin/ai-assistant/knowledge/{id}/delete", s.adminAssistantKnowledgeDelete)
	mux.HandleFunc("POST /admin/ai-assistant/pull-model", s.adminAssistantPullModel)
	mux.HandleFunc("POST /admin/ai-assistant/clear-cache", s.adminAssistantClearCache)
	mux.HandleFunc("GET /admin/roles", s.adminRoles)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		s.render(w, http.StatusNotFound, "error", page{Title: "Halaman tidak ditemukan", Error: "Alamat yang Anda tuju tidak tersedia atau telah berpindah. Pilih salah satu pintu masuk di bawah untuk melanjutkan."})
	})
	csp := "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; manifest-src 'self'; worker-src 'self'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'; form-action 'self'"
	if s.auth.Enabled() {
		if u, err := url.Parse(s.auth.IssuerBrowserURL); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
			csp += " " + u.Scheme + "://" + u.Host
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := w.Header()
		isStaticAsset := strings.HasPrefix(r.URL.Path, "/assets/")
		isPrivatePath := s.api == "" || s.auth.AdminMode ||
			strings.HasPrefix(r.URL.Path, "/admin") ||
			strings.HasPrefix(r.URL.Path, "/dashboard") ||
			strings.HasPrefix(r.URL.Path, "/profile") ||
			strings.HasPrefix(r.URL.Path, "/my-learning") ||
			strings.HasPrefix(r.URL.Path, "/notifications") ||
			strings.HasPrefix(r.URL.Path, "/auth") ||
			strings.HasPrefix(r.URL.Path, "/search") ||
			strings.HasPrefix(r.URL.Path, "/api/")
		if isPrivatePath && !isStaticAsset {
			headers.Set("X-Robots-Tag", "noindex, nofollow")
		} else if !isStaticAsset {
			headers.Set("X-Robots-Tag", "index, follow")
		}
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if isStaticAsset {
			headers.Set("Cache-Control", "public, max-age=60, must-revalidate")
		} else {
			headers.Set("Cache-Control", "no-store")
		}
		headers.Set("Content-Security-Policy", csp)
		mux.ServeHTTP(&renderResponseWriter{ResponseWriter: w, req: r}, r)
	}), nil
}

func validOrigin(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" &&
		u.User == nil && (u.Path == "" || u.Path == "/") && u.RawQuery == "" && u.Fragment == ""
}

func (s *site) render(w http.ResponseWriter, status int, name string, data page) {
	data.Portal, data.Admin, data.Live, data.AuthEnabled, data.AdminMode = s.portal, s.admin, s.api != "", s.auth.Enabled(), s.auth.AdminMode
	if rw, ok := w.(*renderResponseWriter); ok && rw.req != nil {
		data.CurrentPath = rw.req.URL.RequestURI()
		if data.User == nil {
			if sess := s.currentSession(rw.req); sess != nil {
				data.User = s.toUserView(sess)
				data.CSRFToken = sess.CSRFToken
				if s.api != "" && !data.StandaloneLogin {
					audience := "portal"
					if data.IsAdmin && isAdminRoleList(sess.Roles) {
						audience = "admin"
					}
					ctx, cancel := context.WithTimeout(rw.req.Context(), 1500*time.Millisecond)
					var summary struct {
						UnreadCount int `json:"unread_count"`
					}
					if _, _, err := s.fetchAuth(ctx, sess, http.MethodGet, "/api/v1/me/notifications/summary?audience="+audience, nil, &summary); err == nil {
						data.User.UnreadCount = summary.UnreadCount
					}
					cancel()
				}
			}
		}
		if data.FlashMessage == "" {
			data.FlashKind, data.FlashMessage = s.popFlash(w, rw.req)
		}
	}
	if !data.IsAdmin {
		if data.OGType == "" {
			data.OGType = "website"
		}
		if data.Canonical == "" {
			path := data.SectionPath
			if data.Active == "home" {
				path = "/"
			} else if path == "" {
				switch data.Active {
				case "catalog":
					path = "/catalog"
				case "search":
					path = "/search"
				case "help":
					path = "/help"
				case "gallery":
					path = "/media-gallery"
				default:
					path = "/"
				}
			}
			data.Canonical = s.portal + path
		}
		if data.OGImage == "" {
			data.OGImage = s.portal + "/assets/visuals/pelatihan-1536.webp"
		}
		if data.PublicConfig == nil && s.api != "" {
			data.PublicConfig = s.loadPublicPlatformConfig()
		}
		if data.PublicConfig != nil {
			if data.Description == "" && data.PublicConfig.SEODefaultDesc != "" {
				data.Description = data.PublicConfig.SEODefaultDesc
			}
			if data.Title == "" && data.PublicConfig.SEODefaultTitle != "" {
				data.Title = data.PublicConfig.SEODefaultTitle
			}
		}
	}
	var body bytes.Buffer
	if err := s.templates[name].ExecuteTemplate(&body, "shell", data); err != nil {
		http.Error(w, "Halaman belum dapat ditampilkan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}

func (s *site) loadPublicPlatformConfig() *publicPlatformConfig {
	s.cfgMu.RLock()
	if s.cfgCache != nil && time.Now().Before(s.cfgExpires) {
		cached := s.cfgCache
		s.cfgMu.RUnlock()
		return cached
	}
	s.cfgMu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var snap struct {
		Config struct {
			Identity struct {
				Tagline     string `json:"tagline"`
				LogoMediaID string `json:"logo_media_id"`
			} `json:"identity"`
			Banner struct {
				Enabled bool   `json:"enabled"`
				Title   string `json:"title"`
				Body    string `json:"body"`
				Href    string `json:"href"`
			} `json:"banner"`
			Footer struct {
				Summary string `json:"summary"`
			} `json:"footer"`
			Contact struct {
				HelpLabel string `json:"help_label"`
				HelpHref  string `json:"help_href"`
				Email     string `json:"email"`
			} `json:"contact"`
			SEO struct {
				DefaultTitle       string `json:"default_title"`
				DefaultDescription string `json:"default_description"`
			} `json:"seo"`
		} `json:"config"`
	}
	status, _, err := s.fetch(ctx, "/api/v1/platform-configuration", &snap)
	if err != nil || status != http.StatusOK {
		return nil
	}
	logoURL := ""
	if lid := strings.TrimSpace(snap.Config.Identity.LogoMediaID); slugPattern.MatchString(lid) {
		logoURL = "/preview/media/" + lid
	}
	cfg := &publicPlatformConfig{
		Tagline:         snap.Config.Identity.Tagline,
		LogoURL:         logoURL,
		BannerEnabled:   snap.Config.Banner.Enabled,
		BannerTitle:     snap.Config.Banner.Title,
		BannerBody:      snap.Config.Banner.Body,
		BannerHref:      snap.Config.Banner.Href,
		FooterSummary:   snap.Config.Footer.Summary,
		ContactEmail:    snap.Config.Contact.Email,
		ContactLabel:    snap.Config.Contact.HelpLabel,
		ContactHref:     snap.Config.Contact.HelpHref,
		SEODefaultTitle: snap.Config.SEO.DefaultTitle,
		SEODefaultDesc:  snap.Config.SEO.DefaultDescription,
	}
	s.cfgMu.Lock()
	s.cfgCache = cfg
	s.cfgExpires = time.Now().Add(20 * time.Second)
	s.cfgMu.Unlock()
	return cfg
}

func (s *site) healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","service":"teman-belajar-native-ui"}`))
}

func (s *site) robotsTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "User-agent: *\nDisallow: /admin\nSitemap: %s/sitemap.xml\n", s.portal)
}

func (s *site) sitemapXML(w http.ResponseWriter, r *http.Request) {
	paths := []string{"/", "/catalog", "/training-programs", "/microlearning", "/learning-paths", "/learning-journeys", "/webinars", "/events", "/knowledge", "/categories", "/tags", "/news", "/announcements", "/help", "/certificates/verify", "/media-gallery", "/about", "/privacy", "/terms"}
	seen := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		seen[p] = struct{}{}
	}
	addPath := func(p string) {
		if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		paths = append(paths, p)
	}
	if s.api == "" {
		for _, item := range newsFixtures {
			addPath("/news/" + item.Slug)
		}
		for _, item := range knowledgeFixtures {
			addPath("/knowledge/" + item.Slug)
		}
		for _, item := range announcementFixtures {
			addPath("/announcements/" + item.Slug)
		}
		for _, item := range galleryFixtures {
			if item.Slug != "" {
				addPath("/media-gallery/" + item.Slug)
			}
		}
	} else {
		// 1. Canonical backend discovery sitemap (knowledge, news, announcements, categories, tags)
		var discSitemap struct {
			Data []struct {
				Path string `json:"path"`
				URL  string `json:"url"`
			} `json:"data"`
		}
		if _, _, err := s.fetch(r.Context(), "/api/v1/discovery/sitemap", &discSitemap); err == nil {
			for _, entry := range discSitemap.Data {
				p := strings.TrimSpace(entry.Path)
				if p == "" {
					p = strings.TrimSpace(entry.URL)
				}
				if strings.HasPrefix(p, "/") {
					addPath(p)
				}
			}
		}
		// 2. Learning catalog, editorial, media collections & public webinars
		for _, ep := range []struct{ apiPath, prefix string }{
			{"/api/v1/news?page_size=50&page=1", "/news/"},
			{"/api/v1/knowledge?page_size=50&page=1", "/knowledge/"},
			{"/api/v1/announcements", "/announcements/"},
			{"/api/v1/media-collections?page_size=50&page=1", "/media-gallery/"},
			{"/api/v1/training-programs?page_size=50&page=1", "/training-programs/"},
			{"/api/v1/microlearning?page_size=50&page=1", "/microlearning/"},
			{"/api/v1/learning-paths?page_size=50&page=1", "/learning-paths/"},
			{"/api/v1/learning-journeys?page_size=50&page=1", "/learning-journeys/"},
			{"/api/v1/discovery/categories", "/categories/"},
			{"/api/v1/discovery/tags", "/tags/"},
		} {
			var res result
			if _, _, err := s.fetch(r.Context(), ep.apiPath, &res); err == nil {
				for _, item := range res.Data {
					if slugPattern.MatchString(item.Slug) {
						addPath(ep.prefix + item.Slug)
					}
				}
			}
		}
		var webRes struct {
			Data []struct {
				ID int `json:"id"`
			} `json:"data"`
		}
		if _, _, err := s.fetch(r.Context(), "/api/v1/public/webinars?page=1&page_size=50", &webRes); err == nil {
			for _, wb := range webRes.Data {
				if wb.ID > 0 {
					addPath("/webinars/" + strconv.Itoa(wb.ID))
				}
			}
		}
	}
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range paths {
		buf.WriteString("  <url><loc>")
		template.HTMLEscape(&buf, []byte(s.portal+p))
		buf.WriteString("</loc></url>\n")
	}
	buf.WriteString("</urlset>\n")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = buf.WriteTo(w)
}

func (s *site) home(w http.ResponseWriter, r *http.Request) {
	p := page{Title: "Ruang untuk terus belajar", Description: "Temukan materi, program, dan pengetahuan yang membantu pekerjaan Anda.", Active: "home", Example: s.api == ""}
	ctx := r.Context()
	var (
		wg     sync.WaitGroup
		items  result
		newsEr error
	)
	wg.Add(8)
	go func() { defer wg.Done(); p.Cards = s.homeFormatCards(ctx) }()
	go func() { defer wg.Done(); items, newsEr = s.listNews(ctx, 1) }()
	go func() { defer wg.Done(); p.Knowledge, p.Topics = s.homeKnowledge(ctx) }()
	go func() { defer wg.Done(); p.Announcements = s.homeAnnouncements(ctx) }()
	go func() { defer wg.Done(); p.FAQ = s.homeFAQs(ctx) }()
	go func() { defer wg.Done(); p.HeroSlides = s.heroSlides(ctx) }()
	go func() { defer wg.Done(); p.PopularTrainings = s.homePopularTrainings(ctx) }()
	go func() { defer wg.Done(); p.HomeEvents = s.homeUpcomingEvents(r) }()
	wg.Wait()

	switch {
	case newsEr != nil:
		p.Error = "Berita belum dapat dimuat. Buka daftar berita untuk mencoba kembali."
	case len(items.Data) > 3:
		p.Items = items.Data[:3]
	default:
		p.Items = items.Data
	}
	s.render(w, http.StatusOK, "home", p)
}

func (s *site) homeFormatCards(ctx context.Context) []content {
	cards := []content{
		{Title: "Pelatihan penuh", Type: "training", Meta: "Program Terstruktur · Gelombang WIB", Excerpt: "Ikuti program kompetensi lengkap dengan jadwal gelombang, kelas formal Moodle, dan sertifikat terverifikasi.", URL: "/training-programs", Artwork: "pelatihan"},
		{Title: "Pembelajaran singkat", Type: "microlearning", Meta: "5–15 Menit · Siap Praktik", Excerpt: "Pelajari satu keterampilan praktis di sela pekerjaan tanpa mengganggu rutinitas harian Anda.", URL: "/microlearning", Artwork: "microlearning"},
		{Title: "Jalur belajar", Type: "learning_path", Meta: "Bertahap · Prasyarat Terukur", Excerpt: "Susun penguasaan kompetensi langkah demi langkah dari materi dasar hingga tonggak lanjutan.", URL: "/learning-paths", Artwork: "jalur"},
		{Title: "Webinar & Live", Type: "webinar", Meta: "Interaktif · Narasumber & Rekaman", Excerpt: "Bergabung pada sesi berbagi langsung bersama praktisi dan akses rekaman kapan pun dibutuhkan.", URL: "/webinars", Artwork: "webinar"},
	}
	if s.api == "" {
		return cards
	}
	countOf := func(ep string) int {
		var res struct {
			Data       []json.RawMessage `json:"data"`
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		}
		if _, _, err := s.fetch(ctx, ep, &res); err != nil {
			return 0
		}
		if res.Pagination.Total > 0 {
			return res.Pagination.Total
		}
		return len(res.Data)
	}
	var cwg sync.WaitGroup
	var nTP, nMicro, nLP int
	cwg.Add(3)
	go func() { defer cwg.Done(); nTP = countOf("/api/v1/training-programs?page=1&page_size=20") }()
	go func() { defer cwg.Done(); nMicro = countOf("/api/v1/microlearning?page=1&page_size=20") }()
	go func() { defer cwg.Done(); nLP = countOf("/api/v1/learning-paths?page=1&page_size=20") }()
	cwg.Wait()
	if nTP > 0 {
		cards[0].Meta = strconv.Itoa(nTP) + " Program Aktif · Gelombang WIB"
	}
	if nMicro > 0 {
		cards[1].Meta = strconv.Itoa(nMicro) + " Modul Singkat · 5–15 Menit"
	}
	if nLP > 0 {
		cards[2].Meta = strconv.Itoa(nLP) + " Jalur Aktif · Prasyarat Terukur"
	}
	return cards
}

func (s *site) homePopularTrainings(ctx context.Context) []content {
	if s.api == "" {
		items := make([]content, 0, len(learningSections[2].Fixtures))
		for i, sample := range learningSections[2].Fixtures {
			sample.URL = "/training-programs/" + sample.Slug
			sample.Excerpt = editorialSummary(sample)
			sample.Artwork = "pelatihan"
			sample.JPLabel, sample.JPChannelLabel = formatCatalogJPLabels(sample.JPCredits, sample.JPChannel, "/training-programs", sample.Minutes)
			sample.EnrollmentCount = 24 - i*6
			sample.RatingLabel = "4,8"
			sample.ReviewCount = 12 - i*4
			items = append(items, sample)
		}
		return items
	}
	var res result
	if _, _, err := s.fetch(ctx, "/api/v1/training-programs?sort=popular&page=1&page_size=4", &res); err != nil {
		return nil
	}
	items := make([]content, 0, len(res.Data))
	for _, item := range res.Data {
		if item.Title == "" || !slugPattern.MatchString(item.Slug) {
			continue
		}
		item.URL = "/training-programs/" + item.Slug
		item.Excerpt = editorialSummary(item)
		if item.Excerpt == "" {
			item.Excerpt = item.Description
		}
		item.Artwork = "pelatihan"
		item.Image = bannerPreviewImage(item.SEO.Image, s.api, s.portal)
		item.JPLabel, item.JPChannelLabel = formatCatalogJPLabels(item.JPCredits, item.JPChannel, "/training-programs", item.Minutes)
		if item.AverageRating > 0 {
			item.RatingLabel = strings.ReplaceAll(strconv.FormatFloat(item.AverageRating, 'f', 1, 64), ".", ",")
		}
		items = append(items, item)
	}
	return items
}

func (s *site) homeKnowledge(ctx context.Context) ([]content, []topicNode) {
	if s.api == "" {
		items := make([]content, 0, len(knowledgeFixtures))
		for i, item := range knowledgeFixtures {
			item.URL = "/knowledge/" + item.Slug
			item.Excerpt = editorialSummary(item)
			item.Artwork = knowledgeArtwork(i)
			if item.Meta == "" {
				item.Meta = "Panduan Terverifikasi · KMS"
			}
			items = append(items, item)
		}
		topics := []topicNode{
			{ID: "47000000-0000-4000-8000-000000000001", Title: "Pengelolaan informasi", ArticleCount: len(items)},
		}
		return items, topics
	}
	var articles result
	var tree struct {
		Data []topicNode `json:"data"`
	}
	_, _, _ = s.fetch(ctx, "/api/v1/knowledge?page_size=4&page=1", &articles)
	_, _, _ = s.fetch(ctx, "/api/v1/knowledge/tree", &tree)
	items := make([]content, 0, len(articles.Data))
	for i, item := range articles.Data {
		if item.Title == "" || !slugPattern.MatchString(item.Slug) {
			continue
		}
		item.URL = "/knowledge/" + item.Slug
		item.Excerpt = editorialSummary(item)
		item.Artwork = knowledgeArtwork(i)
		item.Image = contentPreviewImage(item, s.api, s.portal)
		item.Meta = "Pusat Pengetahuan · Terbit"
		items = append(items, item)
		if len(items) == 4 {
			break
		}
	}
	s.hydrateKnowledgeImages(ctx, items)
	return items, tree.Data
}

func knowledgeArtwork(index int) string {
	keys := [...]string{"artikel", "pengetahuan", "pengumuman", "jalur"}
	return keys[index%len(keys)]
}

func (s *site) editor(w http.ResponseWriter, r *http.Request) {
	if _, handled := s.requireAdmin(w, r); handled {
		return
	}
	s.render(w, http.StatusOK, "editor", page{Title: "Buat artikel", Description: "Tulis, periksa pratinjau, dan simpan draf pada perangkat ini.", Active: "editor", IsAdmin: true, Example: s.api == ""})
}

func typeLabel(value string) string {
	if value == "training" {
		return "Pelatihan penuh"
	}
	for _, category := range categories {
		if category.Value == value {
			return category.Label
		}
	}
	return "Materi"
}

func dateLabel(value string) string {
	if date, err := time.Parse(time.RFC3339, value); err == nil {
		value = date.In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
	}
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return ""
	}
	months := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	return fmt.Sprintf("%d %s %d", date.Day(), months[date.Month()-1], date.Year())
}

func timeLabel(value string) string {
	when, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return dateLabel(value)
	}
	when = when.In(time.FixedZone("WIB", 7*60*60))
	return dateLabel(value) + ", " + when.Format("15.04") + " WIB"
}
