package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"teman-belajar-api/internal/domain/integrationhealth"
)

var (
	HttpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"method", "route", "status_class"})

	HttpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Duration of HTTP requests",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})

	HttpInFlight = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "http_in_flight_requests",
		Help: "Current number of in-flight requests",
	}, []string{"method", "route"})

	RedisCacheOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "redis_cache_operations_total",
		Help: "Total Redis public read-through cache lookups by outcome",
	}, []string{"result"})
)

func RecordRedisCache(hit bool) {
	if hit {
		RedisCacheOperationsTotal.WithLabelValues("hit").Inc()
	} else {
		RedisCacheOperationsTotal.WithLabelValues("miss").Inc()
	}
}

// responseWriter captures the status code for metrics
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Flush() {
	if fl, ok := rw.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

func MetricsMiddleware(next http.Handler) http.Handler {
	tracer := otel.Tracer("teman-belajar-api/http")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		route := r.Pattern
		if route == "" {
			route = r.URL.Path
			if route == "" {
				route = "unknown"
			}
		}

		ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := tracer.Start(ctx, r.Method+" "+route,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.request.method", r.Method),
				attribute.String("url.path", r.URL.Path),
			),
		)
		defer span.End()

		metricRoute := r.Pattern
		if metricRoute == "" {
			metricRoute = "unknown"
		}
		HttpInFlight.WithLabelValues(r.Method, metricRoute).Inc()
		defer HttpInFlight.WithLabelValues(r.Method, metricRoute).Dec()

		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r.WithContext(ctx))

		span.SetAttributes(attribute.Int("http.response.status_code", rw.status))
		if rw.status >= 500 {
			span.SetStatus(codes.Error, http.StatusText(rw.status))
		}

		duration := time.Since(start).Seconds()
		statusClass := strconv.Itoa(rw.status/100) + "xx"

		HttpRequestsTotal.WithLabelValues(r.Method, metricRoute, statusClass).Inc()
		HttpRequestDuration.WithLabelValues(r.Method, metricRoute).Observe(duration)
	})
}

var (
	SSOEventsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "sso_events_total",
		Help: "Total number of SSO events",
	}, []string{"event_type", "status"})

	// Event Inbox Metrics (TASK-011)
	EventInboxIngestTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "event_inbox_ingest_total",
		Help: "Total number of event inbox ingestion attempts",
	}, []string{"event_type", "result"})

	EventInboxProcessTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "event_inbox_process_total",
		Help: "Total number of event inbox processing results",
	}, []string{"event_type", "result"})

	EventInboxBacklog = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "event_inbox_backlog",
		Help: "Current number of events in each inbox status",
	}, []string{"status"})

	EventInboxProcessDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "event_inbox_process_duration_seconds",
		Help:    "Duration of event processing",
		Buckets: prometheus.DefBuckets,
	}, []string{"event_type"})

	NotificationActionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notification_actions_total",
		Help: "Total in-app notification actions by bounded result",
	}, []string{"action"})

	TrainingAggregationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "training_program_aggregations_total",
		Help: "Total training program aggregations by bounded operation and state",
	}, []string{"operation", "state"})

	MicrolearningActionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "microlearning_actions_total",
		Help: "Total microlearning actions by bounded operation and result",
	}, []string{"operation", "result"})

	WebinarActionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "webinar_actions_total",
		Help: "Total Moodle webinar adapter actions by bounded operation and result",
	}, []string{"operation", "result"})

	IntegrationHealthStatus = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "integration_health_dependency_status",
		Help: "Current allowlisted dependency state: healthy=1, all other states=0",
	}, []string{"dependency", "status"})

	AuditCenterOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "audit_center_operations_total",
		Help: "Total bounded Audit Center operations by result",
	}, []string{"operation", "result"})

	PlatformConfigOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "platform_configuration_operations_total",
		Help: "Total bounded platform configuration operations by result",
	}, []string{"operation", "result"})

	MediaGalleryOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "media_gallery_operations_total",
		Help: "Total bounded Media Gallery operations by result",
	}, []string{"operation", "result"})

	LearningPathOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "learning_path_operations_total",
		Help: "Total bounded learning path operations by operation and result",
	}, []string{"operation", "result"})
)

func RecordSSOEvent(eventType, status string) {
	SSOEventsTotal.WithLabelValues(eventType, status).Inc()
}

// RecordEventIngest records an event ingestion result metric.
func RecordEventIngest(eventType, result string) {
	if eventType == "" {
		eventType = "unknown"
	}
	EventInboxIngestTotal.WithLabelValues(eventType, result).Inc()
}

// RecordEventProcess records an event processing result metric.
func RecordEventProcess(eventType, result string) {
	EventInboxProcessTotal.WithLabelValues(eventType, result).Inc()
}

// SetEventInboxBacklog sets the current backlog gauge for a given status.
func SetEventInboxBacklog(status string, count float64) {
	EventInboxBacklog.WithLabelValues(status).Set(count)
}

// RecordEventProcessDuration records event processing duration.
func RecordEventProcessDuration(eventType string, durationSec float64) {
	EventInboxProcessDuration.WithLabelValues(eventType).Observe(durationSec)
}

func RecordNotificationAction(action string) {
	NotificationActionsTotal.WithLabelValues(action).Inc()
}

func RecordTrainingAggregation(operation, state string) {
	TrainingAggregationsTotal.WithLabelValues(operation, state).Inc()
}

func RecordMicrolearningAction(operation, result string) {
	MicrolearningActionsTotal.WithLabelValues(operation, result).Inc()
}

func RecordWebinarAction(operation, result string) {
	WebinarActionsTotal.WithLabelValues(operation, result).Inc()
}

func RecordIntegrationHealth(snapshot integrationhealth.Snapshot) {
	statuses := []integrationhealth.Status{
		integrationhealth.StatusHealthy,
		integrationhealth.StatusDegraded,
		integrationhealth.StatusDown,
		integrationhealth.StatusUnknown,
	}
	for _, dependency := range snapshot.Dependencies {
		for _, status := range statuses {
			value := 0.0
			if dependency.Status == status {
				value = 1
			}
			IntegrationHealthStatus.WithLabelValues(dependency.Key, string(status)).Set(value)
		}
	}
}

func RecordAuditCenter(operation, result string) {
	AuditCenterOperationsTotal.WithLabelValues(operation, result).Inc()
}

func RecordPlatformConfig(operation, result string) {
	PlatformConfigOperationsTotal.WithLabelValues(operation, result).Inc()
}

func RecordMediaGallery(operation, result string) {
	MediaGalleryOperationsTotal.WithLabelValues(operation, result).Inc()
}

func RecordLearningPath(operation, result string) {
	LearningPathOperationsTotal.WithLabelValues(operation, result).Inc()
}
