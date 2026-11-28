package jp

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidInput = errors.New("input data JP tidak valid")
	ErrNotFound     = errors.New("rekaman JP tidak ditemukan")
	ErrConflict     = errors.New("konflik atau duplikasi rekaman JP")
	ErrForbidden    = errors.New("akses pengelolaan JP ditolak")
)

type Identity struct {
	Subject  string
	Username string
	Name     string
	Email    string
}

type Policy struct {
	Year                 int       `json:"jp_year"`
	PNSTargetJP          float64   `json:"pns_target_jp"`
	PPPKTargetJP         float64   `json:"pppk_target_jp"`
	PPPKMode             string    `json:"pppk_mode"` // "target" or "cap"
	NonASNTargetJP       float64   `json:"non_asn_target_jp"`
	SelfLearningCapJP    float64   `json:"self_learning_cap_jp"`
	KMSContributionCapJP float64   `json:"kms_contribution_cap_jp"`
	KMSArticleJP         float64   `json:"kms_article_jp"`
	ClaimDeadlineAt      time.Time `json:"claim_deadline_at"`
	IsLocked             bool      `json:"is_locked"`
	UpdatedBy            string    `json:"updated_by"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Profile struct {
	UserSubject       string     `json:"user_subject"`
	DisplayName       string     `json:"display_name"`
	Username          string     `json:"username"`
	Email             string     `json:"email"`
	ASNCategory       string     `json:"asn_category"` // "pns", "pppk", "non_asn"
	NIPMasked         string     `json:"nip_masked"`
	OPDCode           string     `json:"opd_code"`
	OPDName           string     `json:"opd_name"`
	JobTitle          string     `json:"job_title"`
	ExemptionStatus   string     `json:"exemption_status"` // "active", "prorated", "exempt"
	ExemptionReason   string     `json:"exemption_reason"`
	CustomTargetJP    *float64   `json:"custom_target_jp,omitempty"`
	ProfileVerifiedBy string     `json:"profile_verified_by,omitempty"`
	ProfileVerifiedAt *time.Time `json:"profile_verified_at,omitempty"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type LedgerEntry struct {
	ID              string    `json:"id"`
	UserSubject     string    `json:"user_subject"`
	Year            int       `json:"jp_year"`
	SourceType      string    `json:"source_type"`
	SourceRefID     string    `json:"source_ref_id"`
	Title           string    `json:"title"`
	Organizer       string    `json:"organizer"`
	Channel         string    `json:"channel"`
	RawJP           float64   `json:"raw_jp"`
	CreditedJP      float64   `json:"credited_jp"`
	CapNote         string    `json:"cap_note,omitempty"`
	Status          string    `json:"status"` // "verified", "revoked"
	CertificateCode string    `json:"certificate_code,omitempty"`
	EvidenceURL     string    `json:"evidence_url,omitempty"`
	CompletedAt     time.Time `json:"completed_at"`
	RecordedAt      time.Time `json:"recorded_at"`
	RevokedReason   string    `json:"revoked_reason,omitempty"`
	RevokedBy       string    `json:"revoked_by,omitempty"`
}

type ExternalClaim struct {
	ID                string     `json:"id"`
	UserSubject       string     `json:"user_subject"`
	DisplayName       string     `json:"display_name"`
	OPDName           string     `json:"opd_name"`
	Year              int        `json:"jp_year"`
	Title             string     `json:"title"`
	Organizer         string     `json:"organizer"`
	Channel           string     `json:"channel"`
	ActivityType      string     `json:"activity_type"`
	CompletedAt       time.Time  `json:"completed_at"`
	RequestedJP       float64    `json:"requested_jp"`
	ApprovedJP        *float64   `json:"approved_jp,omitempty"`
	CertificateNumber string     `json:"certificate_number"`
	EvidenceMediaID   *string    `json:"evidence_media_id,omitempty"`
	EvidenceURL       string     `json:"evidence_url,omitempty"`
	Notes             string     `json:"notes,omitempty"`
	Status            string     `json:"status"` // "submitted", "approved", "rejected"
	ReviewerSubject   string     `json:"reviewer_subject,omitempty"`
	ReviewNote        string     `json:"review_note,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
	LedgerEntryID     *string    `json:"ledger_entry_id,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SourceBreakdown struct {
	SourceType string  `json:"source_type"`
	Label      string  `json:"label"`
	RawJP      float64 `json:"raw_jp"`
	CreditedJP float64 `json:"credited_jp"`
	Count      int     `json:"count"`
	CapJP      float64 `json:"cap_jp,omitempty"`
}

type Recommendation struct {
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Summary   string  `json:"summary"`
	JPCredits float64 `json:"jp_credits"`
	Href      string  `json:"href"`
}

type Summary struct {
	Year                 int               `json:"jp_year"`
	Profile              Profile           `json:"profile"`
	Policy               Policy            `json:"policy"`
	TargetJP             float64           `json:"target_jp"`
	VerifiedJP           float64           `json:"verified_jp"`
	PendingJP            float64           `json:"pending_jp"`
	RemainingJP          float64           `json:"remaining_jp"`
	ProgressPercent      float64           `json:"progress_percent"`
	ComplianceStatus     string            `json:"compliance_status"`
	ComplianceLabel      string            `json:"compliance_label"`
	KlasikalJP           float64           `json:"klasikal_jp"`
	NonklasikalJP        float64           `json:"nonklasikal_jp"`
	SelfLearningUsedJP   float64           `json:"self_learning_used_jp"`
	SelfLearningCapJP    float64           `json:"self_learning_cap_jp"`
	KMSUsedJP            float64           `json:"kms_used_jp"`
	KMSCapJP             float64           `json:"kms_cap_jp"`
	Breakdown            []SourceBreakdown `json:"breakdown"`
	Recommendations      []Recommendation  `json:"recommendations"`
	SyncedCount          int               `json:"synced_count"`
}

type OPDComplianceRow struct {
	OPDCode        string  `json:"opd_code"`
	OPDName        string  `json:"opd_name"`
	TotalLearners  int     `json:"total_learners"`
	MetCount       int     `json:"met_count"`
	OnTrackCount   int     `json:"on_track_count"`
	AtRiskCount    int     `json:"at_risk_count"`
	UnmetCount     int     `json:"unmet_count"`
	ExemptCount    int     `json:"exempt_count"`
	AverageJP      float64 `json:"average_jp"`
	ComplianceRate float64 `json:"compliance_rate"`
}

type AdminLearnerRow struct {
	Profile          Profile `json:"profile"`
	TargetJP         float64 `json:"target_jp"`
	VerifiedJP       float64 `json:"verified_jp"`
	PendingJP        float64 `json:"pending_jp"`
	RemainingJP      float64 `json:"remaining_jp"`
	ProgressPercent  float64 `json:"progress_percent"`
	ComplianceStatus string  `json:"compliance_status"`
	ComplianceLabel  string  `json:"compliance_label"`
	EntriesCount     int     `json:"entries_count"`
}

type AdminOverview struct {
	Year             int                `json:"jp_year"`
	Policy           Policy             `json:"policy"`
	TotalLearners    int                `json:"total_learners"`
	ObligatedCount   int                `json:"obligated_count"`
	MetCount         int                `json:"met_count"`
	AtRiskCount      int                `json:"at_risk_count"`
	UnmetCount       int                `json:"unmet_count"`
	PendingClaims    int                `json:"pending_claims"`
	AverageJP        float64            `json:"average_jp"`
	ComplianceRate   float64            `json:"compliance_rate"`
	KlasikalJP       float64            `json:"klasikal_jp"`
	NonklasikalJP    float64            `json:"nonklasikal_jp"`
	OPDBreakdown     []OPDComplianceRow `json:"opd_breakdown"`
	SourceBreakdown  []SourceBreakdown  `json:"source_breakdown"`
}

type SyncedCandidate struct {
	SourceType      string
	SourceRefID     string
	Title           string
	Organizer       string
	Channel         string
	RawJP           float64
	CertificateCode string
	EvidenceURL     string
	CompletedAt     time.Time
}

type SubmitClaimInput struct {
	Title             string    `json:"title"`
	Organizer         string    `json:"organizer"`
	Channel           string    `json:"channel"`
	ActivityType      string    `json:"activity_type"`
	CompletedAt       time.Time `json:"completed_at"`
	RequestedJP       float64   `json:"requested_jp"`
	CertificateNumber string    `json:"certificate_number"`
	EvidenceMediaID   *string   `json:"evidence_media_id,omitempty"`
	EvidenceURL       string    `json:"evidence_url,omitempty"`
	Notes             string    `json:"notes,omitempty"`
}

type ReviewClaimInput struct {
	Decision   string   `json:"decision"` // "approved" or "rejected"
	ApprovedJP *float64 `json:"approved_jp,omitempty"`
	ReviewNote string   `json:"review_note"`
}

type UpdateProfileInput struct {
	DisplayName     string   `json:"display_name,omitempty"`
	ASNCategory     string   `json:"asn_category"`
	NIPMasked       string   `json:"nip_masked,omitempty"`
	OPDCode         string   `json:"opd_code"`
	OPDName         string   `json:"opd_name"`
	JobTitle        string   `json:"job_title"`
	ExemptionStatus string   `json:"exemption_status,omitempty"`
	ExemptionReason string   `json:"exemption_reason,omitempty"`
	CustomTargetJP  *float64 `json:"custom_target_jp,omitempty"`
	Verify          bool     `json:"verify,omitempty"`
}

type Repository interface {
	GetOrCreatePolicy(ctx context.Context, year int) (Policy, error)
	UpsertPolicy(ctx context.Context, p Policy) (Policy, error)
	GetProfile(ctx context.Context, subject string) (Profile, bool, error)
	UpsertProfile(ctx context.Context, p Profile) (Profile, error)
	ListProfiles(ctx context.Context, opdCode, category, q string) ([]Profile, error)
	UpsertLedgerEntry(ctx context.Context, e LedgerEntry) (LedgerEntry, error)
	ListLedgerByUserYear(ctx context.Context, subject string, year int, sourceType string) ([]LedgerEntry, error)
	ListAllLedgerByYear(ctx context.Context, year int) ([]LedgerEntry, error)
	RevokeLedgerEntry(ctx context.Context, id, reason, actor string) (LedgerEntry, error)
	CreateClaim(ctx context.Context, c ExternalClaim) (ExternalClaim, error)
	GetClaim(ctx context.Context, id string) (ExternalClaim, error)
	ListClaimsByUser(ctx context.Context, subject string, year int) ([]ExternalClaim, error)
	ListAdminClaims(ctx context.Context, status string, year int) ([]ExternalClaim, error)
	ReviewClaimAndCredit(ctx context.Context, claimID, decision string, approvedJP float64, note, reviewer string, entry *LedgerEntry) (ExternalClaim, error)
	FindPortalSyncCandidates(ctx context.Context, subject string, year int, policy Policy) ([]SyncedCandidate, error)
	ListRecommendations(ctx context.Context, limit int) ([]Recommendation, error)
	LookupCourseJPCredits(ctx context.Context, moodleCourseID int) (float64, string)
}
