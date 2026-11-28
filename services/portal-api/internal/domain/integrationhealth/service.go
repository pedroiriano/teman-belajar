package integrationhealth

import (
	"context"
	"sync"
	"time"
)

const correlationPath = "/dashboard/statistics#api"

var allowedErrorClasses = map[string]struct{}{
	"circuit_open":        {},
	"connection_failed":   {},
	"never_reported":      {},
	"probe_misconfigured": {},
	"stale":               {},
	"timeout":             {},
	"unhealthy_response":  {},
	"worker_failed":       {},
}

type circuitState struct {
	failures    int
	lastSuccess *time.Time
	openUntil   time.Time
}

type Service struct {
	probes           []Probe
	timeout          time.Duration
	failureThreshold int
	coolDown         time.Duration
	now              func() time.Time
	mu               sync.Mutex
	circuits         map[string]circuitState
}

func NewService(probes []Probe, timeout time.Duration) *Service {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Service{
		probes: probes, timeout: timeout, failureThreshold: 3,
		coolDown: 30 * time.Second, now: func() time.Time { return time.Now().UTC() },
		circuits: make(map[string]circuitState, len(probes)),
	}
}

func (s *Service) Snapshot(ctx context.Context, correlationID string) Snapshot {
	checkedAt := s.now()
	items := make([]Dependency, len(s.probes))
	var wg sync.WaitGroup
	for index, probe := range s.probes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items[index] = s.check(ctx, probe, checkedAt)
		}()
	}
	wg.Wait()
	for i := range items {
		applySLA(&items[i])
	}
	slaSummary := summarizeSLA(items)
	return Snapshot{
		Status:        aggregateStatus(items),
		CheckedAt:     checkedAt,
		CorrelationID: correlationID,
		Dependencies:  items,
		SLASummary:    &slaSummary,
	}
}

func (s *Service) check(parent context.Context, probe Probe, checkedAt time.Time) Dependency {
	definition := probe.Definition()
	dependency := Dependency{Key: definition.Key, Name: definition.Name, Group: definition.Group, Status: StatusUnknown, CheckedAt: checkedAt}

	s.mu.Lock()
	state := s.circuits[definition.Key]
	if checkedAt.Before(state.openUntil) {
		s.mu.Unlock()
		dependency.LastSuccessAt = state.lastSuccess
		dependency.ErrorClass = "circuit_open"
		dependency.CorrelationPath = correlationPath
		dependency.Status = StatusDown
		if state.lastSuccess != nil {
			dependency.Status = StatusDegraded
		}
		setFreshness(&dependency, checkedAt)
		return dependency
	}
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(parent, s.timeout)
	defer cancel()
	result := make(chan Observation, 1)
	go func() { result <- probe.Check(ctx) }()

	var observation Observation
	select {
	case observation = <-result:
		if ctx.Err() != nil {
			observation = Observation{Status: StatusDown, ErrorClass: "timeout"}
		}
	case <-ctx.Done():
		observation = Observation{Status: StatusDown, ErrorClass: "timeout"}
	}
	if !validStatus(observation.Status) {
		observation.Status = StatusUnknown
		observation.ErrorClass = "unhealthy_response"
	}
	observation.ErrorClass = sanitizeErrorClass(observation.ErrorClass)

	s.mu.Lock()
	state = s.circuits[definition.Key]
	if observation.Status == StatusHealthy {
		state.failures = 0
		state.openUntil = time.Time{}
		if observation.LastSuccess == nil {
			success := checkedAt
			observation.LastSuccess = &success
		}
		state.lastSuccess = observation.LastSuccess
	} else if observation.Status == StatusDown {
		state.failures++
		if observation.LastSuccess == nil {
			observation.LastSuccess = state.lastSuccess
		}
		if observation.LastSuccess != nil {
			observation.Status = StatusDegraded
		}
		if state.failures >= s.failureThreshold {
			state.openUntil = checkedAt.Add(s.coolDown)
		}
	}
	s.circuits[definition.Key] = state
	s.mu.Unlock()

	dependency.Status = observation.Status
	dependency.LastSuccessAt = observation.LastSuccess
	dependency.ErrorClass = observation.ErrorClass
	if dependency.Status != StatusHealthy {
		dependency.CorrelationPath = correlationPath
	}
	setFreshness(&dependency, checkedAt)
	return dependency
}

func setFreshness(dependency *Dependency, checkedAt time.Time) {
	if dependency.LastSuccessAt == nil {
		return
	}
	seconds := int64(checkedAt.Sub(dependency.LastSuccessAt.UTC()).Seconds())
	if seconds < 0 {
		seconds = 0
	}
	dependency.FreshnessSeconds = &seconds
}

type slaPolicy struct {
	label         string
	budgetSeconds int64
	critical      bool
}

var dependencySLAPolicies = map[string]slaPolicy{
	"portal-api":       {label: "Uptime ≥ 99,9% · p95 ≤ 750ms", budgetSeconds: 300, critical: true},
	"portal-db":        {label: "Uptime ≥ 99,9% · RPO ≤ 24j", budgetSeconds: 300, critical: true},
	"keycloak":         {label: "Uptime ≥ 99,9% · SSO OIDC", budgetSeconds: 300, critical: true},
	"moodle":           {label: "Uptime ≥ 99,5% · Sync LMS ≤ 15 mnt", budgetSeconds: 900, critical: true},
	"redis":            {label: "Uptime ≥ 99,5% · Cache", budgetSeconds: 300},
	"minio":            {label: "Uptime ≥ 99,5% · Media S3", budgetSeconds: 300},
	"meilisearch":      {label: "Uptime ≥ 99,5% · Pencarian", budgetSeconds: 300},
	"search-worker":    {label: "Sync Indeks ≤ 15 menit", budgetSeconds: 900},
	"analytics-worker": {label: "Rollup Analitik ≤ 30 menit", budgetSeconds: 1800},
	"prometheus":       {label: "Telemetri ≥ 99,0%", budgetSeconds: 600},
	"grafana":          {label: "Dashboard ≥ 99,0%", budgetSeconds: 600},
	"otel-collector":   {label: "Ingest OTLP ≥ 99,0%", budgetSeconds: 600},
	"loki":             {label: "Log Stream ≥ 99,0%", budgetSeconds: 600},
	"tempo":            {label: "Trace Store ≥ 99,0%", budgetSeconds: 600},
}

func applySLA(dep *Dependency) {
	policy, ok := dependencySLAPolicies[dep.Key]
	if !ok {
		policy = slaPolicy{label: "Uptime ≥ 99,0%", budgetSeconds: 600}
	}
	dep.SLATargetLabel = policy.label
	budget := policy.budgetSeconds
	dep.SLABudgetSeconds = &budget

	switch dep.Status {
	case StatusDown:
		dep.SLAStatus = SLABreached
	case StatusDegraded:
		if dep.FreshnessSeconds != nil && *dep.FreshnessSeconds > budget {
			dep.SLAStatus = SLABreached
		} else {
			dep.SLAStatus = SLAWarning
		}
	case StatusHealthy:
		if dep.FreshnessSeconds != nil && *dep.FreshnessSeconds > budget {
			dep.SLAStatus = SLABreached
		} else if dep.FreshnessSeconds != nil && *dep.FreshnessSeconds > (budget*4)/5 {
			dep.SLAStatus = SLAWarning
		} else {
			dep.SLAStatus = SLAMet
		}
	default:
		dep.SLAStatus = SLAUnknown
	}
}

func summarizeSLA(deps []Dependency) SLASummary {
	summary := SLASummary{
		TargetCount:      len(deps),
		Status:           SLAMet,
		CriticalServices: []string{},
		CriticalMet:      true,
	}
	for _, dep := range deps {
		if policy, ok := dependencySLAPolicies[dep.Key]; ok && policy.critical {
			summary.CriticalServices = append(summary.CriticalServices, dep.Key)
			if dep.SLAStatus != SLAMet {
				summary.CriticalMet = false
			}
		}
		switch dep.SLAStatus {
		case SLAMet:
			summary.MetCount++
		case SLAWarning:
			summary.WarningCount++
		case SLABreached:
			summary.BreachedCount++
		}
	}
	if summary.TargetCount > 0 {
		pct := (float64(summary.MetCount) / float64(summary.TargetCount)) * 100.0
		summary.CompliancePercent = float64(int(pct*10+0.5)) / 10.0
	}
	switch {
	case summary.BreachedCount > 0 || !summary.CriticalMet:
		summary.Status = SLABreached
	case summary.WarningCount > 0 || summary.MetCount < summary.TargetCount:
		summary.Status = SLAWarning
	default:
		summary.Status = SLAMet
	}
	return summary
}

func validStatus(status Status) bool {
	return status == StatusHealthy || status == StatusDegraded || status == StatusDown || status == StatusUnknown
}

func sanitizeErrorClass(value string) string {
	if value == "" {
		return ""
	}
	if _, ok := allowedErrorClasses[value]; ok {
		return value
	}
	return "unhealthy_response"
}

func aggregateStatus(items []Dependency) Status {
	if len(items) == 0 {
		return StatusUnknown
	}
	healthy, down, degraded := 0, 0, 0
	for _, item := range items {
		switch item.Status {
		case StatusHealthy:
			healthy++
		case StatusDown:
			down++
		case StatusDegraded:
			degraded++
		}
	}
	if healthy == len(items) {
		return StatusHealthy
	}
	if healthy == 0 && degraded == 0 && down > 0 {
		return StatusDown
	}
	return StatusDegraded
}
