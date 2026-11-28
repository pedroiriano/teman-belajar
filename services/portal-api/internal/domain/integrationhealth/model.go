package integrationhealth

import (
	"context"
	"time"
)

type Status string

const (
	StatusHealthy  Status = "healthy"
	StatusDegraded Status = "degraded"
	StatusDown     Status = "down"
	StatusUnknown  Status = "unknown"
)

type SLAStatus string

const (
	SLAMet      SLAStatus = "met"
	SLAWarning  SLAStatus = "warning"
	SLABreached SLAStatus = "breached"
	SLAUnknown  SLAStatus = "unknown"
)

type Definition struct {
	Key   string
	Name  string
	Group string
}

type Observation struct {
	Status      Status
	LastSuccess *time.Time
	ErrorClass  string
}

type Probe interface {
	Definition() Definition
	Check(context.Context) Observation
}

type Dependency struct {
	Key              string     `json:"key"`
	Name             string     `json:"name"`
	Group            string     `json:"group"`
	Status           Status     `json:"status"`
	CheckedAt        time.Time  `json:"checked_at"`
	LastSuccessAt    *time.Time `json:"last_success_at,omitempty"`
	FreshnessSeconds *int64     `json:"freshness_seconds,omitempty"`
	ErrorClass       string     `json:"error_class,omitempty"`
	CorrelationPath  string     `json:"correlation_path,omitempty"`
	SLATargetLabel   string     `json:"sla_target_label,omitempty"`
	SLABudgetSeconds *int64     `json:"sla_budget_seconds,omitempty"`
	SLAStatus        SLAStatus  `json:"sla_status,omitempty"`
}

type SLASummary struct {
	TargetCount       int       `json:"target_count"`
	MetCount          int       `json:"met_count"`
	WarningCount      int       `json:"warning_count"`
	BreachedCount     int       `json:"breached_count"`
	CompliancePercent float64   `json:"compliance_percent"`
	Status            SLAStatus `json:"status"`
	CriticalServices  []string  `json:"critical_services"`
	CriticalMet       bool      `json:"critical_met"`
}

type Snapshot struct {
	Status        Status       `json:"status"`
	CheckedAt     time.Time    `json:"checked_at"`
	CorrelationID string       `json:"correlation_id"`
	Dependencies  []Dependency `json:"dependencies"`
	SLASummary    *SLASummary  `json:"sla_summary,omitempty"`
}
