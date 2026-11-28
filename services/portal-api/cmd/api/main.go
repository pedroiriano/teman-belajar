package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"teman-belajar-api/internal/adapters/keycloak"
	"teman-belajar-api/internal/adapters/minio"
	"teman-belajar-api/internal/adapters/moodle"
	redisadapter "teman-belajar-api/internal/adapters/redis"
	searchadapter "teman-belajar-api/internal/adapters/search"
	auditcenterapplication "teman-belajar-api/internal/application/auditcenter"
	engagementapplication "teman-belajar-api/internal/application/engagement"
	integrationapplication "teman-belajar-api/internal/application/integration"
	learningpathapplication "teman-belajar-api/internal/application/learningpath"
	notificationapplication "teman-belajar-api/internal/application/notification"
	platformconfigapplication "teman-belajar-api/internal/application/platformconfig"
	searchapplication "teman-belajar-api/internal/application/search"
	"teman-belajar-api/internal/domain/accountsecurity"
	"teman-belajar-api/internal/domain/analytics"
	"teman-belajar-api/internal/domain/antiskip"
	"teman-belajar-api/internal/domain/assistant"
	"teman-belajar-api/internal/domain/banner"
	"teman-belajar-api/internal/domain/cms"
	"teman-belajar-api/internal/domain/community"
	"teman-belajar-api/internal/domain/contentchange"
	"teman-belajar-api/internal/domain/coursereview"
	"teman-belajar-api/internal/domain/dashboard"
	"teman-belajar-api/internal/domain/discoverability"
	"teman-belajar-api/internal/domain/draft"
	engagementdomain "teman-belajar-api/internal/domain/engagement"
	"teman-belajar-api/internal/domain/enrollment"
	"teman-belajar-api/internal/domain/evaluation"
	"teman-belajar-api/internal/domain/faq"
	"teman-belajar-api/internal/domain/jp"
	"teman-belajar-api/internal/domain/knowledge"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/learningjourney"
	"teman-belajar-api/internal/domain/learningpath"
	"teman-belajar-api/internal/domain/media"
	"teman-belajar-api/internal/domain/mediagallery"
	"teman-belajar-api/internal/domain/microlearning"
	"teman-belajar-api/internal/domain/rbac"
	"teman-belajar-api/internal/domain/recommendationpin"
	"teman-belajar-api/internal/domain/reviewnote"
	"teman-belajar-api/internal/domain/schedule"
	domainsearch "teman-belajar-api/internal/domain/search"
	"teman-belajar-api/internal/domain/training"
	"teman-belajar-api/internal/domain/webinar"
	"teman-belajar-api/internal/observability"
	"teman-belajar-api/internal/repository/postgres"
	"teman-belajar-api/internal/transport/http/handler"
	"teman-belajar-api/internal/transport/http/middleware"
)

func main() {
	ctx := context.Background()
	shutdown, err := observability.InitTracer(ctx, "teman-belajar-api")
	if err != nil {
		log.Printf("Failed to init tracer (non-critical): %v", err)
	} else {
		defer shutdown(ctx)
	}

	mux := http.NewServeMux()

	// Database Connection
	dbConnString := os.Getenv("DATABASE_URL")
	if dbConnString == "" {
		log.Fatal("Missing required environment variable: DATABASE_URL")
	}

	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		log.Fatalf("Failed to open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	observability.InitDBMetrics(db, "portal")

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	log.Println("Database connection established")

	redisClient, redisErr := redisadapter.NewFromURL(os.Getenv("REDIS_URL"))
	if redisErr != nil {
		log.Printf("Redis cache disabled (invalid REDIS_URL): %v", redisErr)
	} else if redisClient != nil {
		pctx, pcancel := context.WithTimeout(ctx, 2*time.Second)
		if pingErr := redisClient.Ping(pctx); pingErr != nil {
			log.Printf("Redis cache degraded at startup (will retry per request): %v", pingErr)
		} else {
			log.Println("Redis read-through cache connected")
		}
		pcancel()
	}

	// Repositories & Services
	cmsRepo := postgres.NewCMSRepository(db)
	auditRepo := postgres.NewAuditRepository(db)
	auditCenterSvc := auditcenterapplication.NewService(auditRepo)
	mediaRepo := postgres.NewMediaRepository(db)
	mediaGalleryRepo := postgres.NewMediaGalleryRepository(db)
	mediaGallerySvc := mediagallery.NewService(mediaGalleryRepo, mediaRepo, auditRepo)
	platformConfigRepo := postgres.NewPlatformConfigRepository(db)
	platformConfigSvc := platformconfigapplication.NewService(platformConfigRepo, mediaRepo, strings.Split(os.Getenv("PLATFORM_CONFIG_EXTERNAL_HOST_ALLOWLIST"), ","))
	cmsSvc := cms.NewService(cmsRepo, auditRepo)

	knowledgeRepo := postgres.NewKnowledgeRepository(db)
	knowledgePassportRepo := postgres.NewKnowledgePassportRepository(db)
	knowledgeSvc := knowledge.NewService(knowledgeRepo, auditRepo)
	knowledgeGovernanceSvc := knowledge.NewGovernanceService(knowledgeRepo, knowledgePassportRepo, auditRepo)
	hierarchySvc := knowledge.NewHierarchyService(knowledgeRepo, auditRepo)
	draftRetentionDays := 30
	if configured := strings.TrimSpace(os.Getenv("FORM_DRAFT_RETENTION_DAYS")); configured != "" {
		parsed, parseErr := strconv.Atoi(configured)
		if parseErr != nil || parsed < 1 || parsed > 365 {
			log.Fatal("FORM_DRAFT_RETENTION_DAYS must be an integer from 1 to 365")
		}
		draftRetentionDays = parsed
	}
	draftRepo := postgres.NewDraftRepository(db)
	draftSvc := draft.NewService(draftRepo, auditRepo, draftRetentionDays)
	engagementRepo := postgres.NewEngagementRepository(db)
	microlearningRepo := postgres.NewMicrolearningRepository(db)
	microlearningSvc := microlearning.NewService(microlearningRepo, auditRepo)
	engagementResolver := engagementapplication.NewTargetResolver(knowledgeRepo, microlearningRepo)
	discoveryRepo := postgres.NewDiscoverabilityRepository(db)
	discoverySvc := discoverability.NewService(discoveryRepo, auditRepo)
	faqRepo := postgres.NewFAQRepository(db)
	faqSvc := faq.NewService(faqRepo, auditRepo)
	notificationRepo := postgres.NewNotificationRepository(db)
	notificationSvc := notificationapplication.NewService(notificationRepo, auditRepo, 90)
	bannerRepo := postgres.NewBannerRepository(db)
	bannerSvc := banner.NewService(bannerRepo, auditRepo)

	moodleToken := os.Getenv("TB_MOODLE_WEBSERVICE_TOKEN")
	moodleBaseURL := os.Getenv("MOODLE_INTERNAL_BASE_URL")
	moodlePublicBaseURL := os.Getenv("MOODLE_PUBLIC_BASE_URL")
	if moodleBaseURL == "" {
		moodleBaseURL = "http://moodle"
	}

	if moodleToken == "" {
		log.Fatal("Missing required environment variable: TB_MOODLE_WEBSERVICE_TOKEN")
	}
	if _, err := url.ParseRequestURI(moodleBaseURL); err != nil {
		log.Fatalf("Invalid MOODLE_INTERNAL_BASE_URL: %v", err)
	}
	if moodlePublicBaseURL == "" {
		log.Fatal("Missing required environment variable: MOODLE_PUBLIC_BASE_URL")
	}
	if _, err := url.ParseRequestURI(moodlePublicBaseURL); err != nil {
		log.Fatalf("Invalid MOODLE_PUBLIC_BASE_URL: %v", err)
	}

	moodleClient := moodle.NewClient(moodle.Config{
		BaseURL:       moodleBaseURL,
		PublicBaseURL: moodlePublicBaseURL,
		Token:         moodleToken,
		Timeout:       10 * time.Second,
	})
	learningSvc := learning.NewService(moodleClient)
	trainingRepo := postgres.NewTrainingRepository(db)
	engagementResolver.SetTrainingReader(trainingRepo)
	trainingSvc := training.NewService(trainingRepo, moodleClient, auditRepo, moodlePublicBaseURL)
	enrollmentRepo := postgres.NewEnrollmentRepository(db)
	enrollmentSvc := enrollment.NewService(enrollmentRepo, trainingRepo, moodleClient, trainingSvc)
	courseReviewRepo := postgres.NewCourseReviewRepository(db)
	courseReviewSvc := coursereview.NewService(courseReviewRepo, enrollmentRepo)

	// Handlers
	cmsHandler := handler.NewCMSHandler(cmsSvc, discoverySvc)
	knowledgeHandler := handler.NewKnowledgeHandler(knowledgeSvc, hierarchySvc, discoverySvc)
	knowledgeHandler.SetGovernance(knowledgeGovernanceSvc)
	hierarchyHandler := handler.NewKnowledgeHierarchyHandler(hierarchySvc)
	discoveryHandler := handler.NewDiscoverabilityHandler(discoverySvc)
	faqHandler := handler.NewFAQHandler(faqSvc)
	draftHandler := handler.NewDraftHandler(draftSvc)
	learningHandler := handler.NewLearningHandler(learningSvc, auditRepo)
	trainingHandler := handler.NewTrainingHandler(trainingSvc)
	courseReviewHandler := handler.NewCourseReviewHandler(courseReviewSvc, auditRepo)
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentSvc, auditRepo)
	microlearningHandler := handler.NewMicrolearningHandler(microlearningSvc)
	notificationHandler := handler.NewNotificationHandler(notificationSvc)
	notificationHandler.SetActivityProjector(notificationapplication.NewActivityProjector(notificationRepo, notificationSvc))
	webinarRepo := postgres.NewWebinarRepository(db)
	webinarSvc := webinar.NewService(webinarRepo, notificationSvc)
	webinarHandler := handler.NewWebinarHandler(webinarSvc, auditRepo)
	jpRepo := postgres.NewJPRepository(db)
	jpSvc := jp.NewService(jpRepo, learningSvc, notificationSvc, auditRepo)
	jpHandler := handler.NewJPHandler(jpSvc)
	learningPathRepo := postgres.NewLearningPathRepository(db)
	learningPathSources := learningpathapplication.NewSourceAdapter(moodleClient, knowledgeRepo, microlearningRepo, webinarSvc, engagementRepo, moodlePublicBaseURL)
	learningPathSvc := learningpath.NewService(learningPathRepo, learningPathSources, auditRepo)
	learningPathHandler := handler.NewLearningPathHandler(learningPathSvc)
	learningJourneyRepo := postgres.NewLearningJourneyRepository(db)
	learningJourneySvc := learningjourney.NewService(learningJourneyRepo, learningPathSvc, auditRepo)
	learningJourneyHandler := handler.NewLearningJourneyHandler(learningJourneySvc)
	antiSkipRepo := postgres.NewAntiSkipRepository(db)
	antiSkipSvc := antiskip.NewService(antiSkipRepo)
	antiSkipHandler := handler.NewAntiSkipHandler(antiSkipSvc)
	evaluationRepo := postgres.NewEvaluationRepository(db)
	evaluationSvc := evaluation.NewService(evaluationRepo, auditRepo)
	evaluationHandler := handler.NewEvaluationHandler(evaluationSvc)
	communityRepo := postgres.NewCommunityRepository(db)
	communitySvc := community.NewService(communityRepo)
	communityHandler := handler.NewCommunityHandler(communitySvc, auditRepo)

	// Media Storage & Services
	minioEndpoint := os.Getenv("MINIO_ENDPOINT")
	minioAccessKey := os.Getenv("MINIO_ACCESS_KEY")
	minioSecretKey := os.Getenv("MINIO_SECRET_KEY")
	minioBucket := os.Getenv("MINIO_BUCKET")
	minioUseSSL := os.Getenv("MINIO_USE_SSL") == "true"

	var mediaSvc *media.Service
	if minioEndpoint != "" {
		minioStorage, err := minio.NewStorage(minioEndpoint, minioAccessKey, minioSecretKey, minioUseSSL)
		if err != nil {
			log.Fatalf("Failed to initialize MinIO storage: %v", err)
		}

		if err := minioStorage.EnsureBucket(context.Background(), minioBucket); err != nil {
			log.Fatalf("Failed to ensure MinIO bucket %q: %v", minioBucket, err) // #nosec G706 -- startup operator env config
		}

		mediaSvc = media.NewService(mediaRepo, minioStorage, auditRepo, minioBucket, media.MaxObjectBytes)
	}

	var mediaHandler *handler.MediaHandler
	if mediaSvc != nil {
		mediaHandler = handler.NewMediaHandler(mediaSvc)
	}

	meiliURL := os.Getenv("MEILI_URL")
	meiliKey := os.Getenv("MEILI_SEARCH_KEY")
	meiliIndexName := os.Getenv("MEILI_INDEX_NAME")
	if rawQueryCapture := os.Getenv("SEARCH_CAPTURE_RAW_QUERY"); rawQueryCapture != "" && rawQueryCapture != "false" {
		log.Fatal("SEARCH_CAPTURE_RAW_QUERY must be false; raw query capture is disabled by policy")
	}
	var searchHandler *handler.SearchHandler
	var searchService *searchapplication.Service
	if meiliURL != "" {
		if _, err := url.ParseRequestURI(meiliURL); err != nil {
			log.Fatalf("Invalid MEILI_URL: %v", err)
		}
		if meiliKey == "" {
			log.Fatal("Missing required environment variable: MEILI_SEARCH_KEY")
		}
		if meiliIndexName == "" {
			log.Fatal("Missing required environment variable: MEILI_INDEX_NAME")
		}
		meiliClient := searchadapter.NewMeilisearchClient(meiliURL, meiliKey, meiliIndexName)
		searchService = searchapplication.NewService(meiliClient)
		searchHandler = handler.NewSearchHandler(searchService)
	}

	analyticsRepo := analytics.NewPostgresRepository(db)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsRepo, moodleClient)

	dashboardRepo := postgres.NewDashboardRepository(db)
	dashboardSvc := dashboard.NewService(dashboardRepo)
	dashboardSvc.SetCourseSource(moodleClient)
	dashboardHandler := handler.NewDashboardHandler(dashboardSvc)

	scheduleRepo := postgres.NewScheduleRepository(db)
	compositePublisher := NewCompositeEntityPublisher(db)
	bindSchedulePublications(compositePublisher, cmsSvc, knowledgeSvc, faqSvc, trainingSvc, microlearningSvc, learningPathSvc)
	scheduleSvc := schedule.NewService(scheduleRepo, compositePublisher)
	scheduleSvc.SetAuditRepo(auditRepo)
	scheduleSvc.SetNotificationRepo(notificationRepo)
	scheduleHandler := handler.NewScheduleHandler(scheduleSvc)

	rbacRepo := postgres.NewRBACRepository(db)
	rbacSvc := rbac.NewService(rbacRepo, auditRepo)
	rbacHandler := handler.NewRBACHandler(rbacSvc)
	accountProvider := keycloak.NewAccountClient(os.Getenv("KEYCLOAK_INTERNAL_URL"), "teman-belajar", "teman-belajar-admin-management", os.Getenv("KEYCLOAK_MANAGEMENT_CLIENT_SECRET"))
	accountSvc := accountsecurity.NewService(postgres.NewAccountSecurityRepository(db), accountProvider, moodleClient, rbacSvc, auditRepo)
	accountHandler := handler.NewAccountSecurityHandler(accountSvc)
	scheduleSvc.SetPublicationAuthorization(func(ctx context.Context, entityType string) error {
		claims, ok := middleware.ClaimsFromContext(ctx)
		if !ok {
			return schedule.ErrForbidden
		}
		allowed, err := rbacSvc.Allows(ctx, claims.RealmAccess.Roles, middleware.ContentPermissionModule(entityType), "publish")
		if err != nil {
			return err
		}
		if !allowed {
			return schedule.ErrForbidden
		}
		return nil
	})

	reviewNoteRepo := postgres.NewReviewNoteRepository(db)
	reviewNoteSvc := reviewnote.NewService(reviewNoteRepo)
	reviewNoteHandler := handler.NewReviewNoteHandler(reviewNoteSvc)
	contentChangeHandler := handler.NewContentChangeHandler(contentchange.NewService(postgres.NewContentChangeRepository(db)))

	engagementService := engagementapplication.NewService(engagementRepo, engagementResolver, searchService)
	engagementHandler := handler.NewEngagementHandler(engagementService)

	batchHandler := handler.NewBatchHandler(
		knowledgeSvc,
		cmsSvc,
		faqSvc,
		trainingSvc,
		microlearningSvc,
		learningPathSvc,
		reviewNoteSvc,
		auditRepo,
	)

	recommendationPinRepo := postgres.NewRecommendationPinRepository(db)
	recommendationPinSvc := recommendationpin.NewService(recommendationPinRepo)
	recommendationPinHandler := handler.NewRecommendationPinHandler(recommendationPinSvc, auditRepo)
	engagementService.SetPinProvider(&recommendationPinAdapter{repo: recommendationPinRepo})

	issuerURL := os.Getenv("KEYCLOAK_ISSUER_URL")
	if issuerURL == "" {
		log.Fatal("Missing required environment variable: KEYCLOAK_ISSUER_URL")
	}
	audience := os.Getenv("KEYCLOAK_AUDIENCE")
	if audience == "" {
		audience = "teman-belajar-api"
	}

	log.Printf("Initializing OIDC Verifier for issuer %q", issuerURL) // #nosec G706 -- startup operator env config
	verifier, err := middleware.InitVerifier(context.Background(), issuerURL, audience)
	if err != nil {
		log.Fatalf("Failed to initialize OIDC verifier: %v", err)
	}

	authConfig := middleware.AuthConfig{
		IssuerURL: issuerURL,
		Audience:  audience,
	}

	authConfig.SessionGuard = accountSvc
	authMiddleware := middleware.AuthMiddleware(verifier, authConfig)
	adminRoleMiddleware := middleware.AuthMiddleware(verifier, middleware.AuthConfig{
		SessionGuard: accountSvc,
		IssuerURL:    issuerURL,
		Audience:     audience,
		RequiredRoles: []string{
			"Portal Administrator",
			"Content Editor",
			"Reviewer",
			"Super Administrator",
			"Administrator",
		},
	})
	permissionMiddleware := middleware.PermissionMiddleware(rbacSvc)
	adminAuthMiddleware := func(next http.Handler) http.Handler { return adminRoleMiddleware(permissionMiddleware(next)) }
	integrationHealthSvc := buildIntegrationHealthService(db, integrationHealthConfig{
		MoodleURL: moodleBaseURL, KeycloakIssuerURL: issuerURL, MeilisearchURL: meiliURL,
		RedisURL: os.Getenv("REDIS_URL"), MinioEndpoint: minioEndpoint, MinioUseSSL: minioUseSSL,
		PrometheusURL:      envOrDefault("PROMETHEUS_INTERNAL_URL", "http://prometheus:9090"),
		GrafanaURL:         envOrDefault("GRAFANA_INTERNAL_URL", "http://grafana:3000"),
		OTelCollectorURL:   envOrDefault("OTEL_HEALTH_INTERNAL_URL", "http://otel-collector:13133"),
		LokiURL:            envOrDefault("LOKI_INTERNAL_URL", "http://loki:3100"),
		TempoURL:           envOrDefault("TEMPO_INTERNAL_URL", "http://tempo:3200"),
		SearchWorkerURL:    envOrDefault("SEARCH_WORKER_HEALTH_URL", "http://search-worker:8081"),
		AnalyticsWorkerURL: envOrDefault("ANALYTICS_WORKER_HEALTH_URL", "http://analytics-worker:8081"),
	})
	integrationHealthHandler := handler.NewIntegrationHealthHandler(integrationHealthSvc, auditRepo)
	auditCenterHandler := handler.NewAuditCenterHandler(auditCenterSvc, auditRepo)
	platformConfigHandler := handler.NewPlatformConfigHandler(platformConfigSvc, auditRepo)
	mediaGalleryHandler := handler.NewMediaGalleryHandler(mediaGallerySvc, auditRepo)
	bannerHandler := handler.NewBannerHandler(bannerSvc)

	mux.HandleFunc("/api/v1/health", handler.HealthCheck)
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		rctx, rcancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer rcancel()
		w.Header().Set("Content-Type", "application/json")
		dbStatus := "ok"
		ready := true
		if err := db.PingContext(rctx); err != nil {
			dbStatus = "unavailable"
			ready = false
		}
		redisStatus := "disabled"
		if redisClient != nil {
			if err := redisClient.Ping(rctx); err != nil {
				redisStatus = "degraded"
			} else {
				redisStatus = "ok"
			}
		}
		statusCode := http.StatusOK
		overall := "ready"
		if !ready {
			statusCode = http.StatusServiceUnavailable
			overall = "not_ready"
		}
		w.WriteHeader(statusCode)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": overall,
			"db":     dbStatus,
			"redis":  redisStatus,
		})
	})
	mux.Handle("GET /api/v1/account/security-features", http.HandlerFunc(accountHandler.Features))
	mux.Handle("GET /api/v1/account/session", authMiddleware(http.HandlerFunc(accountHandler.Session)))
	mux.Handle("GET /api/v1/account/security", authMiddleware(http.HandlerFunc(accountHandler.State)))
	mux.Handle("GET /api/v1/admin/accounts/{id}/security", adminAuthMiddleware(http.HandlerFunc(accountHandler.State)))
	mux.Handle("POST /api/v1/admin/accounts/{id}/security", adminAuthMiddleware(http.HandlerFunc(accountHandler.Mutate)))
	mux.HandleFunc("GET /api/v1/banners", bannerHandler.PublicList)
	mux.Handle("GET /api/v1/admin/banners", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/banners", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/banners/{id}", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminGet)))
	mux.Handle("PUT /api/v1/admin/banners/{id}", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminUpdate)))
	mux.Handle("PATCH /api/v1/admin/banners/{id}/toggle-active", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminToggleActive)))
	mux.Handle("DELETE /api/v1/admin/banners/{id}", adminAuthMiddleware(http.HandlerFunc(bannerHandler.AdminDelete)))
	mux.Handle("GET /api/v1/platform-configuration", http.HandlerFunc(platformConfigHandler.Public))
	mux.Handle("GET /api/v1/admin/integration-health", authMiddleware(http.HandlerFunc(integrationHealthHandler.Summary)))
	mux.Handle("GET /api/v1/admin/audit-events", authMiddleware(http.HandlerFunc(auditCenterHandler.List)))
	mux.Handle("GET /api/v1/admin/audit-events/export", authMiddleware(http.HandlerFunc(auditCenterHandler.Export)))
	mux.Handle("GET /api/v1/admin/audit-events/{id}", authMiddleware(http.HandlerFunc(auditCenterHandler.Detail)))
	mux.Handle("GET /api/v1/admin/platform-configuration", authMiddleware(http.HandlerFunc(platformConfigHandler.State)))
	mux.Handle("GET /api/v1/admin/platform-configuration/preview", authMiddleware(http.HandlerFunc(platformConfigHandler.Preview)))
	mux.Handle("PUT /api/v1/admin/platform-configuration/draft", authMiddleware(http.HandlerFunc(platformConfigHandler.SaveDraft)))
	mux.Handle("POST /api/v1/admin/platform-configuration/publish", authMiddleware(http.HandlerFunc(platformConfigHandler.Publish)))
	mux.Handle("POST /api/v1/admin/platform-configuration/rollback", authMiddleware(http.HandlerFunc(platformConfigHandler.Rollback)))
	mux.HandleFunc("GET /api/v1/media-collections", mediaGalleryHandler.PublicList)
	mux.HandleFunc("GET /api/v1/media-collections/{slug}", mediaGalleryHandler.PublicDetail)
	mux.Handle("GET /api/v1/admin/media-collections", adminAuthMiddleware(http.HandlerFunc(mediaGalleryHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/media-collections", adminAuthMiddleware(http.HandlerFunc(mediaGalleryHandler.Create)))
	mux.Handle("GET /api/v1/admin/media-collections/{id}", adminAuthMiddleware(http.HandlerFunc(mediaGalleryHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/media-collections/{id}", adminAuthMiddleware(http.HandlerFunc(mediaGalleryHandler.Update)))
	mux.Handle("POST /api/v1/admin/media-collections/{id}/transition", adminAuthMiddleware(http.HandlerFunc(mediaGalleryHandler.Transition)))
	// Analytics endpoints
	mux.Handle("POST /api/v1/analytics/events", http.HandlerFunc(analyticsHandler.HandlePublicIngest))
	mux.Handle("POST /api/v1/internal/analytics/events", http.HandlerFunc(analyticsHandler.HandleInternalIngest))
	mux.Handle("GET /api/v1/admin/analytics/statistics", adminAuthMiddleware(http.HandlerFunc(analyticsHandler.HandleGetStatistics)))
	mux.Handle("GET /api/v1/admin/dashboard/summary", adminAuthMiddleware(http.HandlerFunc(dashboardHandler.GetSummary)))
	mux.Handle("GET /api/v1/admin/workflow", adminAuthMiddleware(http.HandlerFunc(dashboardHandler.GetWorkflow)))
	mux.Handle("GET /api/v1/admin/schedules", adminAuthMiddleware(http.HandlerFunc(scheduleHandler.List)))
	mux.Handle("GET /api/v1/admin/schedules/candidates", adminAuthMiddleware(http.HandlerFunc(scheduleHandler.Candidates)))
	mux.Handle("POST /api/v1/admin/schedules", adminAuthMiddleware(http.HandlerFunc(scheduleHandler.Create)))
	mux.Handle("POST /api/v1/admin/schedules/{id}/cancel", adminAuthMiddleware(http.HandlerFunc(scheduleHandler.Cancel)))
	mux.Handle("POST /api/v1/admin/schedules/{id}/publish-now", adminAuthMiddleware(http.HandlerFunc(scheduleHandler.PublishNow)))
	mux.Handle("GET /api/v1/admin/rbac/roles", adminAuthMiddleware(http.HandlerFunc(rbacHandler.List)))
	mux.Handle("GET /api/v1/admin/rbac/roles/{id}", adminAuthMiddleware(http.HandlerFunc(rbacHandler.Get)))
	mux.Handle("PUT /api/v1/admin/rbac/roles/{id}", adminAuthMiddleware(http.HandlerFunc(rbacHandler.Update)))
	mux.Handle("POST /api/v1/admin/rbac/roles", adminAuthMiddleware(http.HandlerFunc(rbacHandler.Create)))
	mux.Handle("DELETE /api/v1/admin/rbac/roles/{id}", adminAuthMiddleware(http.HandlerFunc(rbacHandler.Delete)))
	mux.Handle("GET /api/v1/admin/review-notes/{entityType}/{entityId}", adminAuthMiddleware(http.HandlerFunc(reviewNoteHandler.List)))
	mux.Handle("POST /api/v1/admin/review-notes", adminAuthMiddleware(http.HandlerFunc(reviewNoteHandler.Create)))
	mux.Handle("GET /api/v1/admin/content-change-requests", adminAuthMiddleware(http.HandlerFunc(contentChangeHandler.List)))
	mux.Handle("GET /api/v1/admin/content-change-requests/targets", adminAuthMiddleware(http.HandlerFunc(contentChangeHandler.Targets)))
	mux.Handle("POST /api/v1/admin/content-change-requests", adminAuthMiddleware(http.HandlerFunc(contentChangeHandler.Create)))
	mux.Handle("GET /api/v1/admin/content-change-requests/{id}", adminAuthMiddleware(http.HandlerFunc(contentChangeHandler.Detail)))
	mux.Handle("POST /api/v1/admin/content-change-requests/{id}/decision", adminAuthMiddleware(http.HandlerFunc(contentChangeHandler.Decide)))
	mux.Handle("POST /api/v1/admin/batch-transitions", adminAuthMiddleware(http.HandlerFunc(batchHandler.HandleBatchTransitions)))
	mux.Handle("GET /api/v1/admin/news/{id}/revisions", adminAuthMiddleware(http.HandlerFunc(cmsHandler.ListNewsRevisions)))
	mux.Handle("POST /api/v1/admin/news/{id}/rollback", adminAuthMiddleware(http.HandlerFunc(cmsHandler.RollbackNews)))
	mux.Handle("GET /api/v1/admin/announcements/{id}/revisions", adminAuthMiddleware(http.HandlerFunc(cmsHandler.ListAnnouncementRevisions)))
	mux.Handle("POST /api/v1/admin/announcements/{id}/rollback", adminAuthMiddleware(http.HandlerFunc(cmsHandler.RollbackAnnouncement)))
	mux.Handle("GET /api/v1/admin/recommendations/pins", adminAuthMiddleware(http.HandlerFunc(recommendationPinHandler.List)))
	mux.Handle("POST /api/v1/admin/recommendations/pins", adminAuthMiddleware(http.HandlerFunc(recommendationPinHandler.Create)))
	mux.Handle("DELETE /api/v1/admin/recommendations/pins/{id}", adminAuthMiddleware(http.HandlerFunc(recommendationPinHandler.Delete)))
	mux.Handle("GET /api/v1/admin/webinars", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/webinars", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/webinars/{id}", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/webinars/{id}", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminUpdate)))
	mux.Handle("DELETE /api/v1/admin/webinars/{id}", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminDelete)))
	mux.Handle("POST /api/v1/admin/webinars/{id}/attendance", adminAuthMiddleware(http.HandlerFunc(webinarHandler.AdminUpdateAttendance)))
	// Admin ASN JP Tracking & Compliance Endpoints (Fase 3A.2)
	mux.Handle("GET /api/v1/admin/jp/overview", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminOverview)))
	mux.Handle("GET /api/v1/admin/jp/learners", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminLearners)))
	mux.Handle("PUT /api/v1/admin/jp/profiles/{userSubject}", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminUpdateProfile)))
	mux.Handle("GET /api/v1/admin/jp/claims", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminListClaims)))
	mux.Handle("POST /api/v1/admin/jp/claims/{id}/review", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminReviewClaim)))
	mux.Handle("POST /api/v1/admin/jp/ledger/{id}/revoke", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminRevokeLedger)))
	mux.Handle("GET /api/v1/admin/jp/policies/{year}", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminGetPolicy)))
	mux.Handle("PUT /api/v1/admin/jp/policies/{year}", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminUpdatePolicy)))
	mux.Handle("GET /api/v1/admin/jp/export", adminAuthMiddleware(http.HandlerFunc(jpHandler.AdminExportCSV)))
	mux.Handle("/metrics", promhttp.Handler())

	// Public CMS Endpoints
	mux.HandleFunc("/api/v1/news", cmsHandler.ListPublicNews)
	mux.HandleFunc("/api/v1/news/", func(w http.ResponseWriter, r *http.Request) {
		// Basic router
		if r.URL.Path == "/api/v1/news" || r.URL.Path == "/api/v1/news/" {
			cmsHandler.ListPublicNews(w, r)
			return
		}
		cmsHandler.GetPublicNews(w, r)
	})
	mux.HandleFunc("/api/v1/announcements", cmsHandler.ListActiveAnnouncements)
	mux.HandleFunc("GET /api/v1/announcements/{slug}", cmsHandler.GetPublicAnnouncement)
	mux.HandleFunc("GET /api/v1/faqs", faqHandler.PublicList)
	mux.HandleFunc("GET /api/v1/training-programs", trainingHandler.PublicList)
	mux.HandleFunc("GET /api/v1/training-programs/facets", trainingHandler.PublicFacets)
	mux.HandleFunc("GET /api/v1/training-programs/{slug}", trainingHandler.PublicDetail)
	mux.HandleFunc("GET /api/v1/training-programs/{slug}/reviews", courseReviewHandler.PublicList)
	mux.HandleFunc("GET /api/v1/training-programs/{slug}/mentors", evaluationHandler.PublicProgramMentors)
	mux.HandleFunc("GET /api/v1/learning-paths", learningPathHandler.PublicList)
	mux.HandleFunc("GET /api/v1/learning-paths/{slug}", learningPathHandler.PublicDetail)
	mux.HandleFunc("GET /api/v1/learning-journeys", learningJourneyHandler.PublicList)
	mux.HandleFunc("GET /api/v1/learning-journeys/{slug}", learningJourneyHandler.PublicDetail)
	mux.HandleFunc("GET /api/v1/microlearning", microlearningHandler.PublicList)
	mux.HandleFunc("GET /api/v1/microlearning/{slug}", microlearningHandler.PublicDetail)
	mux.HandleFunc("GET /api/v1/public/webinars", webinarHandler.PublicList)
	mux.HandleFunc("GET /api/v1/public/webinars/{id}", webinarHandler.PublicGet)
	mux.HandleFunc("GET /api/v1/discovery/sitemap", discoveryHandler.Sitemap)
	mux.HandleFunc("GET /api/v1/discovery/{kind}", discoveryHandler.PublicTerms)
	mux.HandleFunc("GET /api/v1/discovery/{kind}/{slug}", discoveryHandler.Landing)
	mux.HandleFunc("GET /api/v1/recommendations", engagementHandler.PublicRecommendations)
	mux.HandleFunc("GET /api/v1/certificates/verify", learningHandler.VerifyCertificate)
	// Komunitas Belajar (Learning Community Forum)
	mux.HandleFunc("GET /api/v1/community/topics", communityHandler.PublicList)
	mux.HandleFunc("GET /api/v1/community/topics/{slug}", communityHandler.PublicDetail)
	mux.Handle("POST /api/v1/community/topics", authMiddleware(http.HandlerFunc(communityHandler.CreateTopic)))
	mux.Handle("POST /api/v1/community/topics/{slug}/replies", authMiddleware(http.HandlerFunc(communityHandler.CreateReply)))
	mux.Handle("POST /api/v1/community/votes", authMiddleware(http.HandlerFunc(communityHandler.ToggleVote)))
	mux.Handle("GET /api/v1/admin/community/topics", adminAuthMiddleware(http.HandlerFunc(communityHandler.AdminList)))
	mux.Handle("GET /api/v1/admin/community/topics/{id}", adminAuthMiddleware(http.HandlerFunc(communityHandler.AdminDetail)))
	mux.Handle("PATCH /api/v1/admin/community/topics/{id}/moderate", adminAuthMiddleware(http.HandlerFunc(communityHandler.AdminModerateTopic)))
	mux.Handle("PATCH /api/v1/admin/community/replies/{id}/moderate", adminAuthMiddleware(http.HandlerFunc(communityHandler.AdminModerateReply)))

	if searchHandler != nil {
		mux.HandleFunc("GET /api/v1/search", searchHandler.Search)
	}

	// Protected endpoints
	mux.Handle("/api/v1/me", authMiddleware(http.HandlerFunc(handler.GetMe)))
	mux.Handle("GET /api/v1/me/bookmarks", authMiddleware(http.HandlerFunc(engagementHandler.ListBookmarks)))
	mux.Handle("PUT /api/v1/me/bookmarks/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.Bookmark)))
	mux.Handle("DELETE /api/v1/me/bookmarks/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.Bookmark)))
	mux.Handle("GET /api/v1/me/ratings/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.Rating)))
	mux.Handle("PUT /api/v1/me/ratings/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.Rating)))
	mux.Handle("DELETE /api/v1/me/ratings/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.Rating)))
	mux.Handle("GET /api/v1/me/recent-views", authMiddleware(http.HandlerFunc(engagementHandler.ListRecentViews)))
	mux.Handle("PUT /api/v1/me/recent-views/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(engagementHandler.RecentView)))
	mux.Handle("GET /api/v1/me/recommendations", authMiddleware(http.HandlerFunc(engagementHandler.Recommendations)))
	mux.Handle("GET /api/v1/me/notifications", authMiddleware(http.HandlerFunc(notificationHandler.List)))
	mux.Handle("GET /api/v1/me/notifications/summary", authMiddleware(http.HandlerFunc(notificationHandler.Summary)))
	mux.Handle("PATCH /api/v1/me/notifications/{id}/read", authMiddleware(http.HandlerFunc(notificationHandler.MarkRead)))
	mux.Handle("POST /api/v1/me/notifications/read-all", authMiddleware(http.HandlerFunc(notificationHandler.MarkAllRead)))
	mux.Handle("GET /api/v1/me/notification-preferences", authMiddleware(http.HandlerFunc(notificationHandler.Preferences)))
	mux.Handle("PUT /api/v1/me/notification-preferences/{eventType}", authMiddleware(http.HandlerFunc(notificationHandler.SetPreference)))
	mux.HandleFunc("GET /api/v1/ratings/{targetType}/{targetId}", engagementHandler.RatingSummary)

	// Learning endpoints
	mux.Handle("GET /api/v1/learning/courses", authMiddleware(http.HandlerFunc(learningHandler.ListCourses)))
	mux.Handle("GET /api/v1/learning/me", authMiddleware(http.HandlerFunc(learningHandler.GetMe)))
	mux.Handle("GET /api/v1/learning/me/courses", authMiddleware(http.HandlerFunc(learningHandler.ListMyCourses)))
	mux.Handle("GET /api/v1/learning/me/certificates", authMiddleware(http.HandlerFunc(learningHandler.ListMyCertificates)))
	mux.Handle("GET /api/v1/learning/me/transcript", authMiddleware(http.HandlerFunc(learningHandler.GetMyTranscript)))
	mux.Handle("GET /api/v1/learning/me/courses/{courseId}/completion", authMiddleware(http.HandlerFunc(learningHandler.GetMyCourseCompletion)))
	mux.Handle("GET /api/v1/learning/me/courses/{courseId}/grades", authMiddleware(http.HandlerFunc(learningHandler.GetMyCourseGrades)))
	mux.Handle("GET /api/v1/learning/me/training-programs/{slug}", authMiddleware(http.HandlerFunc(trainingHandler.MyProgress)))
	mux.Handle("POST /api/v1/learning/me/training-programs/{slug}/enroll", authMiddleware(http.HandlerFunc(enrollmentHandler.Apply)))
	mux.Handle("GET /api/v1/learning/me/training-programs/{slug}/enrollment-status", authMiddleware(http.HandlerFunc(enrollmentHandler.MyStatus)))
	mux.Handle("POST /api/v1/learning/me/training-programs/{slug}/document", authMiddleware(http.HandlerFunc(enrollmentHandler.SubmitDocument)))
	mux.Handle("GET /api/v1/learning/me/training-programs/{slug}/survey", authMiddleware(http.HandlerFunc(evaluationHandler.GetMySurvey)))
	mux.Handle("POST /api/v1/learning/me/training-programs/{slug}/survey", authMiddleware(http.HandlerFunc(evaluationHandler.SubmitSurvey)))
	mux.Handle("POST /api/v1/learning/me/mentors/{mentorId}/feedback", authMiddleware(http.HandlerFunc(evaluationHandler.SubmitMentorFeedback)))
	mux.Handle("GET /api/v1/learning/me/mentor-feedbacks", authMiddleware(http.HandlerFunc(evaluationHandler.ListMyMentorFeedbacks)))
	mux.Handle("GET /api/v1/me/media-progress/{targetType}/{targetId}", authMiddleware(http.HandlerFunc(antiSkipHandler.GetState)))
	mux.Handle("POST /api/v1/me/media-progress/heartbeat", authMiddleware(http.HandlerFunc(antiSkipHandler.Heartbeat)))
	mux.Handle("GET /api/v1/training-programs/{slug}/reviews/my", authMiddleware(http.HandlerFunc(courseReviewHandler.GetMyReview)))
	mux.Handle("POST /api/v1/training-programs/{slug}/reviews", authMiddleware(http.HandlerFunc(courseReviewHandler.SubmitReview)))
	mux.Handle("DELETE /api/v1/training-programs/{slug}/reviews/my", authMiddleware(http.HandlerFunc(courseReviewHandler.DeleteMyReview)))
	mux.Handle("GET /api/v1/learning/me/learning-paths/{slug}", authMiddleware(http.HandlerFunc(learningPathHandler.Progress)))
	mux.Handle("GET /api/v1/learning/me/learning-journeys/{slug}", authMiddleware(http.HandlerFunc(learningJourneyHandler.MyProgress)))
	mux.Handle("GET /api/v1/webinars", authMiddleware(http.HandlerFunc(webinarHandler.List)))
	mux.Handle("GET /api/v1/webinars/{id}", authMiddleware(http.HandlerFunc(webinarHandler.Get)))
	mux.Handle("POST /api/v1/webinars/{id}/registrations", authMiddleware(http.HandlerFunc(webinarHandler.Register)))
	mux.Handle("DELETE /api/v1/webinars/{id}/registrations", authMiddleware(http.HandlerFunc(webinarHandler.Cancel)))
	mux.Handle("GET /api/v1/me/microlearning/{id}/progress", authMiddleware(http.HandlerFunc(microlearningHandler.Progress)))
	mux.Handle("PUT /api/v1/me/microlearning/{id}/progress", authMiddleware(http.HandlerFunc(microlearningHandler.Progress)))
	// Learner ASN JP Tracking Endpoints (Fase 3A.2)
	mux.Handle("GET /api/v1/me/jp/summary", authMiddleware(http.HandlerFunc(jpHandler.GetMySummary)))
	mux.Handle("POST /api/v1/me/jp/sync", authMiddleware(http.HandlerFunc(jpHandler.SyncMyJP)))
	mux.Handle("GET /api/v1/me/jp/ledger", authMiddleware(http.HandlerFunc(jpHandler.ListMyLedger)))
	mux.Handle("PUT /api/v1/me/jp/profile", authMiddleware(http.HandlerFunc(jpHandler.UpdateMyProfile)))
	mux.Handle("GET /api/v1/me/jp/claims", authMiddleware(http.HandlerFunc(jpHandler.ListMyClaims)))
	mux.Handle("POST /api/v1/me/jp/claims", authMiddleware(http.HandlerFunc(jpHandler.SubmitClaim)))
	mux.Handle("GET /api/v1/me/jp/export", authMiddleware(http.HandlerFunc(jpHandler.ExportMyCSV)))

	// Admin CMS Endpoints
	mux.Handle("GET /api/v1/admin/news", adminAuthMiddleware(http.HandlerFunc(cmsHandler.ListAdminNews)))
	mux.Handle("POST /api/v1/admin/news", adminAuthMiddleware(http.HandlerFunc(cmsHandler.CreateNews)))
	mux.Handle("GET /api/v1/admin/news/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.GetAdminNews)))
	mux.Handle("PATCH /api/v1/admin/news/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.UpdateNews)))
	mux.Handle("PUT /api/v1/admin/news/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionNews)))
	mux.Handle("POST /api/v1/admin/news/{id}/status", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionNews)))
	mux.Handle("POST /api/v1/admin/news/{id}/transition", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionNews)))

	mux.Handle("GET /api/v1/admin/announcements", adminAuthMiddleware(http.HandlerFunc(cmsHandler.ListAdminAnnouncements)))
	mux.Handle("POST /api/v1/admin/announcements", adminAuthMiddleware(http.HandlerFunc(cmsHandler.CreateAnnouncement)))
	mux.Handle("GET /api/v1/admin/announcements/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.GetAdminAnnouncement)))
	mux.Handle("PATCH /api/v1/admin/announcements/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.UpdateAnnouncement)))
	mux.Handle("PUT /api/v1/admin/announcements/{id}", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionAnnouncement)))
	mux.Handle("POST /api/v1/admin/announcements/{id}/status", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionAnnouncement)))
	mux.Handle("POST /api/v1/admin/announcements/{id}/transition", adminAuthMiddleware(http.HandlerFunc(cmsHandler.TransitionAnnouncement)))
	mux.Handle("GET /api/v1/admin/taxonomy/{kind}", adminAuthMiddleware(http.HandlerFunc(discoveryHandler.AdminTerms)))
	mux.Handle("POST /api/v1/admin/taxonomy/{kind}", adminAuthMiddleware(http.HandlerFunc(discoveryHandler.AdminTerms)))
	mux.Handle("POST /api/v1/admin/taxonomy/{kind}/{id}/archive", adminAuthMiddleware(http.HandlerFunc(discoveryHandler.ArchiveTerm)))
	mux.Handle("GET /api/v1/admin/discoverability/{contentType}/{contentId}", adminAuthMiddleware(http.HandlerFunc(discoveryHandler.AdminProfile)))
	mux.Handle("PUT /api/v1/admin/discoverability/{contentType}/{contentId}", adminAuthMiddleware(http.HandlerFunc(discoveryHandler.AdminProfile)))
	mux.Handle("GET /api/v1/admin/faqs/categories", adminAuthMiddleware(http.HandlerFunc(faqHandler.Categories)))
	mux.Handle("POST /api/v1/admin/faqs/categories", adminAuthMiddleware(http.HandlerFunc(faqHandler.Categories)))
	mux.Handle("POST /api/v1/admin/faqs/categories/{id}/archive", adminAuthMiddleware(http.HandlerFunc(faqHandler.ArchiveCategory)))
	mux.Handle("GET /api/v1/admin/faqs/items", adminAuthMiddleware(http.HandlerFunc(faqHandler.Items)))
	mux.Handle("POST /api/v1/admin/faqs/items", adminAuthMiddleware(http.HandlerFunc(faqHandler.Items)))
	mux.Handle("GET /api/v1/admin/faqs/items/{id}", adminAuthMiddleware(http.HandlerFunc(faqHandler.GetItem)))
	mux.Handle("PATCH /api/v1/admin/faqs/items/{id}", adminAuthMiddleware(http.HandlerFunc(faqHandler.UpdateItem)))
	mux.Handle("POST /api/v1/admin/faqs/items/{id}/transition", adminAuthMiddleware(http.HandlerFunc(faqHandler.Transition)))
	mux.Handle("GET /api/v1/admin/training-programs", adminAuthMiddleware(http.HandlerFunc(trainingHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/training-programs", adminAuthMiddleware(http.HandlerFunc(trainingHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/training-programs/course-options", adminAuthMiddleware(http.HandlerFunc(trainingHandler.CourseOptions)))
	mux.Handle("GET /api/v1/admin/training-programs/reviews", adminAuthMiddleware(http.HandlerFunc(courseReviewHandler.AdminList)))
	mux.Handle("PATCH /api/v1/admin/training-programs/reviews/{id}/status", adminAuthMiddleware(http.HandlerFunc(courseReviewHandler.AdminUpdateStatus)))
	mux.Handle("GET /api/v1/admin/enrollments", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminList)))
	mux.Handle("GET /api/v1/admin/enrollments/{id}/progress", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminProgress)))
	mux.Handle("POST /api/v1/admin/enrollments/{id}/confirm", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminConfirm)))
	mux.Handle("POST /api/v1/admin/enrollments/{id}/reject", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminReject)))
	mux.Handle("POST /api/v1/admin/enrollments/{id}/verify-document", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminVerifyDocument)))
	mux.Handle("POST /api/v1/admin/enrollments/{id}/substance-test", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminSubstanceTest)))
	mux.Handle("POST /api/v1/admin/enrollments/{id}/promote-waitlist", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminPromoteWaitlist)))
	mux.Handle("POST /api/v1/admin/enrollments/manual", adminAuthMiddleware(http.HandlerFunc(enrollmentHandler.AdminManual)))
	mux.Handle("GET /api/v1/admin/mentors", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminListMentors)))
	mux.Handle("POST /api/v1/admin/mentors", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminCreateMentor)))
	mux.Handle("PATCH /api/v1/admin/mentors/{id}", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminUpdateMentor)))
	mux.Handle("POST /api/v1/admin/mentors/{id}/assign", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminAssignMentor)))
	mux.Handle("GET /api/v1/admin/mentors/feedbacks", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminListAllMentorFeedbacks)))
	mux.Handle("GET /api/v1/admin/mentors/feedbacks/export", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminExportMentorFeedbacksCSV)))
	mux.Handle("GET /api/v1/admin/surveys", adminAuthMiddleware(http.HandlerFunc(evaluationHandler.AdminListSurveys)))
	mux.Handle("GET /api/v1/admin/training-programs/{id}", adminAuthMiddleware(http.HandlerFunc(trainingHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/training-programs/{id}", adminAuthMiddleware(http.HandlerFunc(trainingHandler.AdminUpdate)))
	mux.Handle("POST /api/v1/admin/training-programs/{id}/transition", adminAuthMiddleware(http.HandlerFunc(trainingHandler.AdminTransition)))
	mux.Handle("GET /api/v1/admin/learning-paths", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/learning-paths", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/learning-paths/options", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminOptions)))
	mux.Handle("GET /api/v1/admin/learning-paths/{id}", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/learning-paths/{id}", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminUpdate)))
	mux.Handle("POST /api/v1/admin/learning-paths/{id}/transition", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminTransition)))
	mux.Handle("POST /api/v1/admin/learning-paths/{id}/revisions", adminAuthMiddleware(http.HandlerFunc(learningPathHandler.AdminRevision)))
	mux.Handle("GET /api/v1/admin/learning-journeys", adminAuthMiddleware(http.HandlerFunc(learningJourneyHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/learning-journeys", adminAuthMiddleware(http.HandlerFunc(learningJourneyHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/learning-journeys/{id}", adminAuthMiddleware(http.HandlerFunc(learningJourneyHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/learning-journeys/{id}", adminAuthMiddleware(http.HandlerFunc(learningJourneyHandler.AdminUpdate)))
	mux.Handle("POST /api/v1/admin/learning-journeys/{id}/transition", adminAuthMiddleware(http.HandlerFunc(learningJourneyHandler.AdminTransition)))
	mux.Handle("GET /api/v1/admin/microlearning", adminAuthMiddleware(http.HandlerFunc(microlearningHandler.AdminList)))
	mux.Handle("POST /api/v1/admin/microlearning", adminAuthMiddleware(http.HandlerFunc(microlearningHandler.AdminCreate)))
	mux.Handle("GET /api/v1/admin/microlearning/{id}", adminAuthMiddleware(http.HandlerFunc(microlearningHandler.AdminGet)))
	mux.Handle("PATCH /api/v1/admin/microlearning/{id}", adminAuthMiddleware(http.HandlerFunc(microlearningHandler.AdminUpdate)))
	mux.Handle("POST /api/v1/admin/microlearning/{id}/transition", adminAuthMiddleware(http.HandlerFunc(microlearningHandler.AdminTransition)))

	mux.HandleFunc("GET /api/v1/knowledge", knowledgeHandler.ListPublicArticles)
	mux.HandleFunc("GET /api/v1/knowledge/tree", hierarchyHandler.PublicTree)
	mux.HandleFunc("GET /api/v1/knowledge/{slug}", knowledgeHandler.GetPublicArticle)

	if mediaHandler != nil {
		mux.HandleFunc("GET /api/v1/media/{id}/content", mediaHandler.GetMediaContent)

		// Admin Media Endpoints
		mux.Handle("GET /api/v1/admin/media", adminAuthMiddleware(http.HandlerFunc(mediaHandler.ListAdminMedia)))
		mux.Handle("POST /api/v1/admin/media", adminAuthMiddleware(http.HandlerFunc(mediaHandler.CreateMedia)))
		mux.Handle("GET /api/v1/admin/media/policy", adminAuthMiddleware(http.HandlerFunc(mediaHandler.GetMediaPolicy)))
		mux.Handle("GET /api/v1/admin/media/{id}", adminAuthMiddleware(http.HandlerFunc(mediaHandler.GetAdminMedia)))
		mux.Handle("GET /api/v1/admin/media/{id}/content", adminAuthMiddleware(http.HandlerFunc(mediaHandler.GetAdminMediaContent)))
		mux.Handle("GET /api/v1/admin/media/{id}/usages", adminAuthMiddleware(http.HandlerFunc(mediaHandler.GetMediaUsages)))
		mux.Handle("PATCH /api/v1/admin/media/{id}", adminAuthMiddleware(http.HandlerFunc(mediaHandler.UpdateMediaMetadata)))
		mux.Handle("POST /api/v1/admin/media/{id}/archive", adminAuthMiddleware(http.HandlerFunc(mediaHandler.ArchiveMedia)))

		mux.Handle("POST /api/v1/admin/media/{id}/attach", adminAuthMiddleware(http.HandlerFunc(mediaHandler.AttachMediaUsage)))
		mux.Handle("POST /api/v1/admin/media/{id}/detach", adminAuthMiddleware(http.HandlerFunc(mediaHandler.DetachMediaUsage)))
	}

	mux.Handle("GET /api/v1/admin/knowledge", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.ListAdminArticles)))
	mux.Handle("POST /api/v1/admin/knowledge", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.CreateArticle)))
	mux.Handle("POST /api/v1/admin/knowledge/compliance-scan", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.ScanCompliance)))
	mux.Handle("GET /api/v1/admin/knowledge-hierarchy/nodes", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.AdminTree)))
	mux.Handle("POST /api/v1/admin/knowledge-hierarchy/nodes", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.CreateNode)))
	mux.Handle("PATCH /api/v1/admin/knowledge-hierarchy/nodes/{id}", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.UpdateNode)))
	mux.Handle("POST /api/v1/admin/knowledge-hierarchy/nodes/{id}/move", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.MoveNode)))
	mux.Handle("POST /api/v1/admin/knowledge-hierarchy/nodes/{id}/archive", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.ArchiveNode)))
	mux.Handle("POST /api/v1/admin/knowledge-hierarchy/nodes/reorder", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.ReorderNodes)))
	mux.Handle("GET /api/v1/admin/knowledge/{id}", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.GetAdminArticle)))
	mux.Handle("PUT /api/v1/admin/knowledge/{id}/passport", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.UpsertPassport)))
	mux.Handle("GET /api/v1/admin/knowledge/{id}/compliance-logs", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.ListComplianceLogs)))
	mux.Handle("PUT /api/v1/admin/knowledge/{id}/primary-node", adminAuthMiddleware(http.HandlerFunc(hierarchyHandler.AssignArticle)))
	mux.Handle("POST /api/v1/admin/knowledge/{id}/revisions", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.CreateRevision)))
	mux.Handle("GET /api/v1/admin/knowledge/{id}/revisions", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.ListRevisions)))
	mux.Handle("POST /api/v1/admin/knowledge/{id}/transition", adminAuthMiddleware(http.HandlerFunc(knowledgeHandler.TransitionStatus)))

	// Owner-isolated authoring drafts (TASK-011A).
	mux.Handle("GET /api/v1/admin/form-drafts", adminAuthMiddleware(http.HandlerFunc(draftHandler.List)))
	mux.Handle("GET /api/v1/admin/form-drafts/{draftKey}", adminAuthMiddleware(http.HandlerFunc(draftHandler.Get)))
	mux.Handle("PUT /api/v1/admin/form-drafts/{draftKey}", adminAuthMiddleware(http.HandlerFunc(draftHandler.Save)))
	mux.Handle("DELETE /api/v1/admin/form-drafts/{draftKey}", adminAuthMiddleware(http.HandlerFunc(draftHandler.Delete)))
	mux.Handle("POST /api/v1/admin/form-drafts/{draftKey}/recovered", adminAuthMiddleware(http.HandlerFunc(draftHandler.RecordRecovery)))

	// AI Learning Assistant (ADR-024 — Native RAG + Dedicated ai-db pgvector + CPU-Only Ollama + Graceful Fallback)
	var aiVectorStore assistant.VectorStore
	if aiDBURL := strings.TrimSpace(os.Getenv("AI_DATABASE_URL")); aiDBURL != "" {
		if aiDB, aiErr := sql.Open("postgres", aiDBURL); aiErr == nil {
			aiDB.SetMaxOpenConns(8)
			aiDB.SetMaxIdleConns(3)
			aiDB.SetConnMaxLifetime(30 * time.Minute)
			defer aiDB.Close()
			pgv := assistant.NewPGVectorStore(aiDB)
			schemaCtx, schemaCancel := context.WithTimeout(ctx, 10*time.Second)
			if sErr := pgv.EnsureSchema(schemaCtx); sErr != nil {
				log.Printf("AI vector store schema warning (fallback active): %v", sErr)
			} else {
				log.Println("AI vector store (ai-db pgvector) connected and verified")
			}
			schemaCancel()
			aiVectorStore = pgv
		} else {
			log.Printf("AI database disabled (fallback active): %v", aiErr)
		}
	}
	aiEnabled := strings.ToLower(envOrDefault("AI_ENABLED", "true")) != "false"
	ollamaClient := assistant.NewOllamaClient(envOrDefault("OLLAMA_BASE_URL", "http://ollama:11434"), 90*time.Second)
	var aiLexical assistant.LexicalSearcher
	if searchService != nil {
		aiLexical = &assistantLexicalAdapter{svc: searchService}
	}
	var aiCache assistant.ResponseCache
	if redisClient != nil {
		aiCache = &assistantRedisCacheAdapter{client: redisClient}
	}
	assistantSvc := assistant.NewService(
		assistant.Config{
			Enabled:    aiEnabled,
			ChatModel:  envOrDefault("AI_CHAT_MODEL", "qwen2.5:3b-instruct"),
			EmbedModel: envOrDefault("AI_EMBED_MODEL", "bge-m3"),
		},
		ollamaClient,
		aiVectorStore,
		assistant.NewPortalFactsProvider(db),
		aiLexical,
		aiCache,
	)
	assistantSvc.SetAdminRepository(assistant.NewPostgresAdminRepository(db))
	go assistantSvc.SyncCustomKnowledgeToVectorStore(context.Background())
	assistantHandler := handler.NewAssistantHandler(assistantSvc)
	mux.HandleFunc("GET /api/v1/assistant/status", assistantHandler.Status)
	mux.HandleFunc("POST /api/v1/assistant/chat", assistantHandler.Chat)
	mux.Handle("GET /api/v1/admin/assistant/status", adminAuthMiddleware(http.HandlerFunc(assistantHandler.Status)))
	mux.Handle("GET /api/v1/admin/assistant/overview", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminOverview)))
	mux.Handle("PUT /api/v1/admin/assistant/settings", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminSaveSettings)))
	mux.Handle("POST /api/v1/admin/assistant/knowledge", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminCreateKnowledge)))
	mux.Handle("PATCH /api/v1/admin/assistant/knowledge/{id}", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminUpdateKnowledge)))
	mux.Handle("DELETE /api/v1/admin/assistant/knowledge/{id}", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminDeleteKnowledge)))
	mux.Handle("POST /api/v1/admin/assistant/pull-model", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminPullModel)))
	mux.Handle("POST /api/v1/admin/assistant/clear-cache", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminClearCache)))
	mux.Handle("POST /api/v1/admin/assistant/playground", adminAuthMiddleware(http.HandlerFunc(assistantHandler.AdminPlayground)))

	// Moodle Event Inbox (TASK-011)
	eventIngestSecret := os.Getenv("TB_MOODLE_EVENT_INGEST_SECRET")
	if eventIngestSecret == "" || strings.HasPrefix(eventIngestSecret, "CHANGE_ME") {
		log.Fatal("Missing or placeholder TB_MOODLE_EVENT_INGEST_SECRET — event ingest endpoint disabled for security")
	}
	integrationRepo := postgres.NewIntegrationRepository(db)
	eventService := integrationapplication.NewEventService(integrationRepo, auditRepo)
	integrationHandler := handler.NewIntegrationHandler(eventService)
	hmacAuth := middleware.HMACAuthMiddleware(eventIngestSecret, auditRepo)
	mux.Handle("POST /api/v1/internal/moodle/events", hmacAuth(http.HandlerFunc(integrationHandler.HandleMoodleEventIngest)))
	mux.Handle("GET /api/v1/admin/moodle/events/summary", adminAuthMiddleware(http.HandlerFunc(integrationHandler.HandleGetSummary)))
	mux.Handle("GET /api/v1/admin/moodle/events", adminAuthMiddleware(http.HandlerFunc(integrationHandler.HandleListEvents)))
	mux.Handle("GET /api/v1/admin/moodle/events/{id}", adminAuthMiddleware(http.HandlerFunc(integrationHandler.HandleGetEvent)))
	mux.Handle("POST /api/v1/admin/moodle/events/{id}/requeue", adminAuthMiddleware(http.HandlerFunc(integrationHandler.HandleRequeueEvent)))

	// Start background event processor
	processorCtx, processorCancel := context.WithCancel(ctx)
	var processorWg sync.WaitGroup
	processorWg.Add(1)
	go func() {
		defer processorWg.Done()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-processorCtx.Done():
				return
			case <-ticker.C:
				runCtx, cancel := context.WithTimeout(processorCtx, 20*time.Second)
				if err := accountSvc.Reconcile(runCtx); err != nil {
					log.Printf("Account lifecycle pending: retry scheduled")
				}
				cancel()
			}
		}
	}()
	processor := integrationapplication.NewEventProcessor(integrationRepo, integrationapplication.DefaultProcessorConfig())
	processorWg.Add(1)
	go func() {
		defer processorWg.Done()
		processor.Run(processorCtx)
	}()
	processorWg.Add(1)
	go func() {
		defer processorWg.Done()
		runAuditRetention(processorCtx, auditCenterSvc)
	}()
	processorWg.Add(1)
	go func() {
		defer processorWg.Done()
		runSchedulePublisher(processorCtx, scheduleSvc)
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting teman-belajar-api on :%s", port) // #nosec G706 -- startup operator PORT env config

	var rootHandler http.Handler = mux
	if redisClient != nil {
		rootHandler = redisadapter.PublicReadThroughCache(redisClient, 30*time.Second, observability.RecordRedisCache)(rootHandler)
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           observability.MetricsMiddleware(rootHandler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown on SIGINT/SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Printf("Received signal %v, shutting down...", sig)
		processorCancel()
		processorWg.Wait()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
	log.Println("Server stopped gracefully")
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

type recommendationPinAdapter struct {
	repo recommendationpin.Repository
}

func (a *recommendationPinAdapter) ListActivePins(ctx context.Context, targetType string, limit int) ([]engagementdomain.ActivePin, error) {
	pins, err := a.repo.List(ctx, targetType, limit)
	if err != nil {
		return nil, err
	}
	out := make([]engagementdomain.ActivePin, 0, len(pins))
	for _, p := range pins {
		if !p.Pinned {
			continue
		}
		out = append(out, engagementdomain.ActivePin{
			TargetType: engagementdomain.TargetType(p.TargetType),
			TargetID:   p.TargetID,
			Title:      p.Title,
			Weight:     p.Weight,
		})
	}
	return out, nil
}

type assistantLexicalAdapter struct {
	svc *searchapplication.Service
}

func (a *assistantLexicalAdapter) SearchPublic(ctx context.Context, query string, limit int) ([]assistant.LexicalHit, error) {
	if a == nil || a.svc == nil {
		return nil, nil
	}
	if len([]rune(query)) > 190 {
		query = string([]rune(query)[:190])
	}
	res, err := a.svc.Search(ctx, domainsearch.Query{
		Text:     query,
		Page:     1,
		PageSize: limit,
		Sort:     domainsearch.SortRelevance,
	})
	if err != nil {
		return nil, err
	}
	out := make([]assistant.LexicalHit, 0, len(res.Hits))
	for _, h := range res.Hits {
		out = append(out, assistant.LexicalHit{
			Title:       h.Title,
			Snippet:     h.Snippet,
			URL:         h.URL,
			ContentType: h.ContentType,
		})
	}
	return out, nil
}

type assistantRedisCacheAdapter struct {
	client *redisadapter.Client
}

func (a *assistantRedisCacheAdapter) GetString(ctx context.Context, key string) (string, bool) {
	if a == nil || a.client == nil {
		return "", false
	}
	b, ok, err := a.client.Get(ctx, key)
	if err != nil || !ok {
		return "", false
	}
	return string(b), true
}

func (a *assistantRedisCacheAdapter) SetString(ctx context.Context, key, val string, ttl time.Duration) {
	if a == nil || a.client == nil {
		return
	}
	_ = a.client.SetEX(ctx, key, []byte(val), ttl)
}
