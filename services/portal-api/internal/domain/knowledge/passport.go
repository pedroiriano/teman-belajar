package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"teman-belajar-api/internal/domain/audit"
)

var (
	ErrInvalidPassport        = errors.New("invalid knowledge passport")
	ErrPrePublishShieldFailed = errors.New("pre-publish KIP/PDP shield blocked publication")
)

const (
	KindExplicit = "explicit"
	KindTacit    = "tacit"

	KIPPublic     = "public"
	KIPInternal   = "internal"
	KIPRestricted = "restricted"

	ValidityActive     = "active"
	ValidityReviewDue  = "review_due"
	ValiditySuperseded = "superseded"

	DecisionPassed          = "passed"
	DecisionWarned          = "warned"
	DecisionBlocked         = "blocked"
	DecisionNonPublicExempt = "non_public_exempt"
)

// Passport represents PerBRIN 2/2024 and UU KIP metadata for a knowledge article.
type Passport struct {
	ArticleID         string     `json:"article_id,omitempty"`
	KnowledgeKind     string     `json:"knowledge_kind"`
	SPBEDomain        string     `json:"spbe_domain"`
	OwnerOPDCode      string     `json:"owner_opd_code"`
	OwnerOPDName      string     `json:"owner_opd_name"`
	KIPClassification string     `json:"kip_classification"`
	ValidityStatus    string     `json:"validity_status"`
	ReviewCycleMonths int        `json:"review_cycle_months"`
	ReviewDueAt       *time.Time `json:"review_due_at,omitempty"`
	TLDRSummary       string     `json:"tldr_summary"`
	TLDRPoints        []string   `json:"tldr_points"`
	LastVerifiedAt    *time.Time `json:"last_verified_at,omitempty"`
	UpdatedAt         time.Time  `json:"updated_at"`
	UpdatedBy         *string    `json:"-"`
}

// PassportInput is the validated write payload for upserting a Knowledge Passport.
type PassportInput struct {
	KnowledgeKind     string   `json:"knowledge_kind"`
	SPBEDomain        string   `json:"spbe_domain"`
	OwnerOPDCode      string   `json:"owner_opd_code"`
	OwnerOPDName      string   `json:"owner_opd_name"`
	KIPClassification string   `json:"kip_classification"`
	ValidityStatus    string   `json:"validity_status"`
	ReviewCycleMonths int      `json:"review_cycle_months"`
	TLDRSummary       string   `json:"tldr_summary"`
	TLDRPoints        []string `json:"tldr_points"`
}

// ShieldFinding holds a single sanitized KIP or UU PDP pre-publish finding.
// Raw PII is NEVER stored in MaskedSample or any other field.
type ShieldFinding struct {
	Code           string `json:"code"`
	Category       string `json:"category"`
	Severity       string `json:"severity"` // "block" | "warn"
	Field          string `json:"field"`
	MaskedSample   string `json:"masked_sample"`
	Message        string `json:"message"`
	Recommendation string `json:"recommendation"`
}

// ShieldScanResult summarizes server-side KIP & UU PDP scan results.
type ShieldScanResult struct {
	Passed            bool            `json:"passed"`
	Blocked           bool            `json:"blocked"`
	Decision          string          `json:"decision"`
	KIPClassification string          `json:"kip_classification"`
	FindingsCount     int             `json:"findings_count"`
	BlockingCount     int             `json:"blocking_count"`
	Findings          []ShieldFinding `json:"findings"`
}

// PrePublishShieldError wraps a blocking scan result so HTTP handlers can surface structured findings.
type PrePublishShieldError struct {
	Result ShieldScanResult
}

func (e *PrePublishShieldError) Error() string {
	return fmt.Sprintf("%s: %d temuan pemblokir terdeteksi", ErrPrePublishShieldFailed.Error(), e.Result.BlockingCount)
}

func (e *PrePublishShieldError) Unwrap() error {
	return ErrPrePublishShieldFailed
}

// ComplianceCheckLog stores a sanitized compliance audit record.
type ComplianceCheckLog struct {
	ID                string          `json:"id"`
	EntityType        string          `json:"entity_type"`
	EntityID          string          `json:"entity_id"`
	RevisionNo        int             `json:"revision_no"`
	KIPClassification string          `json:"kip_classification"`
	FindingsCount     int             `json:"findings_count"`
	BlockingCount     int             `json:"blocking_count"`
	Findings          []ShieldFinding `json:"findings"`
	Decision          string          `json:"decision"`
	ActorUserID       *string         `json:"actor_user_id,omitempty"`
	CheckedAt         time.Time       `json:"checked_at"`
}

// PassportRepository defines persistence operations for passports and compliance logs.
type PassportRepository interface {
	UpsertPassport(ctx context.Context, p *Passport) error
	GetPassport(ctx context.Context, articleID string) (*Passport, error)
	ListPassportsByArticleIDs(ctx context.Context, articleIDs []string) (map[string]*Passport, error)
	RecordComplianceCheck(ctx context.Context, entry *ComplianceCheckLog) error
	ListComplianceChecks(ctx context.Context, entityType, entityID string, limit int) ([]ComplianceCheckLog, error)
}

// DefaultPassport returns a safe PerBRIN 2/2024 default for legacy articles without a passport row.
func DefaultPassport(articleID string, refTime time.Time) *Passport {
	due := refTime.UTC().AddDate(0, 12, 0)
	return &Passport{
		ArticleID:         articleID,
		KnowledgeKind:     KindExplicit,
		SPBEDomain:        "Manajemen Pengetahuan SPBE",
		OwnerOPDCode:      "",
		OwnerOPDName:      "Tim Kurasi & Walidata Pengetahuan",
		KIPClassification: KIPPublic,
		ValidityStatus:    ValidityActive,
		ReviewCycleMonths: 12,
		ReviewDueAt:       &due,
		TLDRSummary:       "",
		TLDRPoints:        []string{},
		UpdatedAt:         refTime.UTC(),
	}
}

// NormalizePassportInput validates and normalizes user input into a canonical Passport.
func NormalizePassportInput(articleID string, input PassportInput, actorID *string, now time.Time) (*Passport, error) {
	kind := strings.ToLower(strings.TrimSpace(input.KnowledgeKind))
	if kind == "" {
		kind = KindExplicit
	}
	if kind != KindExplicit && kind != KindTacit {
		return nil, fmt.Errorf("%w: knowledge_kind must be explicit or tacit", ErrInvalidPassport)
	}

	kip := strings.ToLower(strings.TrimSpace(input.KIPClassification))
	if kip == "" {
		kip = KIPPublic
	}
	if kip != KIPPublic && kip != KIPInternal && kip != KIPRestricted {
		return nil, fmt.Errorf("%w: kip_classification must be public, internal, or restricted", ErrInvalidPassport)
	}

	validity := strings.ToLower(strings.TrimSpace(input.ValidityStatus))
	if validity == "" {
		validity = ValidityActive
	}
	if validity != ValidityActive && validity != ValidityReviewDue && validity != ValiditySuperseded {
		return nil, fmt.Errorf("%w: validity_status must be active, review_due, or superseded", ErrInvalidPassport)
	}

	cycle := input.ReviewCycleMonths
	if cycle == 0 {
		cycle = 12
	}
	if cycle != 6 && cycle != 12 && cycle != 24 {
		return nil, fmt.Errorf("%w: review_cycle_months must be 6, 12, or 24", ErrInvalidPassport)
	}

	domain := strings.TrimSpace(input.SPBEDomain)
	if domain == "" {
		domain = "Manajemen Pengetahuan SPBE"
	}
	if utf8.RuneCountInString(domain) > 120 {
		return nil, fmt.Errorf("%w: spbe_domain exceeds 120 characters", ErrInvalidPassport)
	}

	opdCode := strings.ToUpper(strings.TrimSpace(input.OwnerOPDCode))
	if utf8.RuneCountInString(opdCode) > 64 {
		return nil, fmt.Errorf("%w: owner_opd_code exceeds 64 characters", ErrInvalidPassport)
	}

	opdName := strings.TrimSpace(input.OwnerOPDName)
	if opdName == "" {
		opdName = "Tim Kurasi & Walidata Pengetahuan"
	}
	if utf8.RuneCountInString(opdName) > 180 {
		return nil, fmt.Errorf("%w: owner_opd_name exceeds 180 characters", ErrInvalidPassport)
	}

	tldrSummary := strings.TrimSpace(input.TLDRSummary)
	if utf8.RuneCountInString(tldrSummary) > 600 {
		return nil, fmt.Errorf("%w: tldr_summary exceeds 600 characters", ErrInvalidPassport)
	}

	points := make([]string, 0, len(input.TLDRPoints))
	for _, raw := range input.TLDRPoints {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if utf8.RuneCountInString(trimmed) > 220 {
			return nil, fmt.Errorf("%w: tldr_points item exceeds 220 characters", ErrInvalidPassport)
		}
		points = append(points, trimmed)
		if len(points) == 5 {
			break
		}
	}

	nowUTC := now.UTC()
	reviewDue := nowUTC.AddDate(0, cycle, 0)
	verifiedAt := nowUTC

	return &Passport{
		ArticleID:         articleID,
		KnowledgeKind:     kind,
		SPBEDomain:        domain,
		OwnerOPDCode:      opdCode,
		OwnerOPDName:      opdName,
		KIPClassification: kip,
		ValidityStatus:    validity,
		ReviewCycleMonths: cycle,
		ReviewDueAt:       &reviewDue,
		TLDRSummary:       tldrSummary,
		TLDRPoints:        points,
		LastVerifiedAt:    &verifiedAt,
		UpdatedAt:         nowUTC,
		UpdatedBy:         actorID,
	}, nil
}

// ============================================================================
// Server-Side KIP & UU PDP Pre-Publish Shield (Zero External AI Dependency)
// ============================================================================

var (
	// Indonesian NIP (18 digits, optionally spaced/hyphenated: YYYYMMDD YYYYMM G NNN)
	nipPattern = regexp.MustCompile(`\b((?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01]))[\s-]?((?:19|20)\d{2}(?:0[1-9]|1[0-2]))[\s-]?([12])[\s-]?(\d{3})\b`)
	// Indonesian NIK (16 digits: 2-digit province 11-94, 4-digit regency/district, 6-digit DDMMYY with +40 for female, 4-digit serial)
	nikPattern = regexp.MustCompile(`\b([1-9]\d{5})([0-7]\d)(0[1-9]|1[0-2])(\d{2})(\d{4})\b`)
	// Contextual Bank Account Number (bank/rekening keyword followed by 10-16 digits)
	bankAccountPattern = regexp.MustCompile(`(?i)\b(?:no\.?\s*rek(?:ening)?|rekening|bank\s+(?:bri|bni|bca|mandiri|bsi|btn|bjb|jatim|dki))\s*[:#-]?\s*([0-9][0-9\s-]{8,17}[0-9])\b`)
	// Indonesian Personal Mobile / WhatsApp numbers (+628... or 08...)
	mobilePattern = regexp.MustCompile(`(?i)(?:^|[\s(:;])((?:\+62|62|0)8[1-9][0-9\s-]{7,12})\b`)
	// Personal webmail addresses (official *.go.id addresses are allowed)
	personalEmailPattern = regexp.MustCompile(`(?i)\b([a-z0-9._%+\-]+@(?:gmail\.com|yahoo\.com|yahoo\.co\.id|hotmail\.com|outlook\.com|live\.com|icloud\.com|ymail\.com))\b`)
	// Restricted / Classified document keywords (UU KIP Pasal 17)
	restrictedKeywordPattern = regexp.MustCompile(`(?i)\b(sangat\s+rahasia|dokumen\s+rahasia|bersifat\s+rahasia|rahasia\s+negara|informasi\s+dikecualikan|dikecualikan\s+dari\s+publik|dokumen\s+terbatas|internal\s+only|strictly\s+confidential|confidential|tidak\s+untuk\s+publik)\b`)
	digitsOnlyPattern        = regexp.MustCompile(`\D+`)
)

func maskDigits(raw string) string {
	digits := digitsOnlyPattern.ReplaceAllString(raw, "")
	n := len(digits)
	if n <= 4 {
		return "••••"
	}
	if n <= 8 {
		return digits[:2] + strings.Repeat("•", n-4) + digits[n-2:]
	}
	return digits[:4] + strings.Repeat("•", n-8) + digits[n-4:]
}

func maskEmail(raw string) string {
	parts := strings.SplitN(strings.TrimSpace(raw), "@", 2)
	if len(parts) != 2 {
		return "•••@•••"
	}
	local := parts[0]
	if len(local) <= 2 {
		return "••@" + parts[1]
	}
	return local[:2] + "•••@" + parts[1]
}

func plausibleNIK(match []string) bool {
	if len(match) < 6 {
		return false
	}
	prov, err1 := strconv.Atoi(match[1][:2])
	day, err2 := strconv.Atoi(match[2])
	if err1 != nil || err2 != nil {
		return false
	}
	if prov < 11 || prov > 94 {
		return false
	}
	// Female NIK adds 40 to birth day (41..71)
	if day > 40 {
		day -= 40
	}
	return day >= 1 && day <= 31
}

// ScanForKIPAndPDP scans article fields for UU PDP sensitive personal data and UU KIP restricted markers.
func ScanForKIPAndPDP(title, summary, tldr, body, kipClassification string) ShieldScanResult {
	kip := strings.ToLower(strings.TrimSpace(kipClassification))
	if kip == "" {
		kip = KIPPublic
	}

	fields := []struct {
		name string
		text string
	}{
		{"title", title},
		{"summary", summary},
		{"tldr_summary", tldr},
		{"body", body},
	}

	findings := make([]ShieldFinding, 0)
	seen := make(map[string]struct{})
	addFinding := func(f ShieldFinding) {
		key := f.Code + "|" + f.Field + "|" + f.MaskedSample
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		findings = append(findings, f)
	}

	for _, field := range fields {
		if strings.TrimSpace(field.text) == "" {
			continue
		}

		// Track NIP digit spans so a 18-digit NIP isn't also flagged as a 16-digit NIK.
		nipDigits := make(map[string]struct{})
		for _, m := range nipPattern.FindAllStringSubmatch(field.text, 5) {
			full := digitsOnlyPattern.ReplaceAllString(m[0], "")
			nipDigits[full] = struct{}{}
			addFinding(ShieldFinding{
				Code:           "PDP_NIP_DETECTED",
				Category:       "Data Pribadi (NIP ASN)",
				Severity:       "block",
				Field:          field.name,
				MaskedSample:   maskDigits(m[0]),
				Message:        "Terdeteksi pola NIP (18 digit) yang termasuk data identitas kepegawaian.",
				Recommendation: "Hapus atau samarkan NIP sebelum diterbitkan ke publik, atau ubah klasifikasi menjadi Internal Instansi.",
			})
		}

		for _, m := range nikPattern.FindAllStringSubmatch(field.text, 5) {
			if !plausibleNIK(m) {
				continue
			}
			digits := digitsOnlyPattern.ReplaceAllString(m[0], "")
			overlapsNIP := false
			for nip := range nipDigits {
				if strings.Contains(nip, digits) {
					overlapsNIP = true
					break
				}
			}
			if overlapsNIP {
				continue
			}
			addFinding(ShieldFinding{
				Code:           "PDP_NIK_DETECTED",
				Category:       "Data Pribadi (NIK)",
				Severity:       "block",
				Field:          field.name,
				MaskedSample:   maskDigits(m[0]),
				Message:        "Terdeteksi pola NIK (16 digit) yang dilindungi UU No. 27/2022 tentang PDP.",
				Recommendation: "Hapus atau samarkan NIK sebelum publikasi terbuka, atau ubah klasifikasi KIP menjadi Internal/Terbatas.",
			})
		}

		for _, m := range bankAccountPattern.FindAllStringSubmatch(field.text, 5) {
			digits := digitsOnlyPattern.ReplaceAllString(m[1], "")
			if len(digits) < 10 || len(digits) > 16 {
				continue
			}
			addFinding(ShieldFinding{
				Code:           "PDP_BANK_ACCOUNT_DETECTED",
				Category:       "Data Keuangan Pribadi (Rekening)",
				Severity:       "block",
				Field:          field.name,
				MaskedSample:   maskDigits(digits),
				Message:        "Terdeteksi nomor rekening bank pada naskah konten.",
				Recommendation: "Ganti dengan nomor rekening resmi layanan jika memang informasi publik, atau hapus/samarkan nomor rekening pribadi.",
			})
		}

		for _, m := range restrictedKeywordPattern.FindAllStringSubmatch(field.text, 5) {
			addFinding(ShieldFinding{
				Code:           "KIP_RESTRICTED_MARKER",
				Category:       "Penanda Dokumen Rahasia/Terbatas (UU KIP)",
				Severity:       "block",
				Field:          field.name,
				MaskedSample:   strings.ToUpper(strings.TrimSpace(m[1])),
				Message:        "Naskah memuat kata kunci dokumen rahasia atau informasi dikecualikan.",
				Recommendation: "Pastikan konten bukan informasi dikecualikan UU KIP, atau ubah klasifikasi menjadi Internal/Terbatas.",
			})
		}

		for _, m := range mobilePattern.FindAllStringSubmatch(field.text, 5) {
			digits := digitsOnlyPattern.ReplaceAllString(m[1], "")
			if len(digits) < 10 || len(digits) > 14 {
				continue
			}
			addFinding(ShieldFinding{
				Code:           "PDP_PERSONAL_PHONE_DETECTED",
				Category:       "Kontak Pribadi (Nomor HP/WA)",
				Severity:       "warn",
				Field:          field.name,
				MaskedSample:   maskDigits(digits),
				Message:        "Terdeteksi nomor telepon seluler pribadi pada naskah.",
				Recommendation: "Disarankan memakai nomor pusat layanan resmi/call center instansi alih-alih nomor HP pribadi.",
			})
		}

		for _, m := range personalEmailPattern.FindAllStringSubmatch(field.text, 5) {
			addFinding(ShieldFinding{
				Code:           "PDP_PERSONAL_EMAIL_DETECTED",
				Category:       "Kontak Pribadi (Email Personal)",
				Severity:       "warn",
				Field:          field.name,
				MaskedSample:   maskEmail(m[1]),
				Message:        "Terdeteksi alamat email personal (non-instansi).",
				Recommendation: "Gunakan alamat email resmi instansi (*.go.id) untuk korespondensi layanan publik.",
			})
		}
	}

	blocking := 0
	for _, f := range findings {
		if f.Severity == "block" {
			blocking++
		}
	}

	decision := DecisionPassed
	blocked := false
	if kip != KIPPublic {
		if len(findings) > 0 {
			decision = DecisionNonPublicExempt
		}
	} else if blocking > 0 {
		decision = DecisionBlocked
		blocked = true
	} else if len(findings) > 0 {
		decision = DecisionWarned
	}

	return ShieldScanResult{
		Passed:            !blocked,
		Blocked:           blocked,
		Decision:          decision,
		KIPClassification: kip,
		FindingsCount:     len(findings),
		BlockingCount:     blocking,
		Findings:          findings,
	}
}

// GovernanceService coordinates Knowledge Passports and KIP/PDP Pre-Publish Shield enforcement.
type GovernanceService struct {
	articles  Repository
	passports PassportRepository
	auditRepo audit.Repository
}

func NewGovernanceService(articles Repository, passports PassportRepository, auditRepo audit.Repository) *GovernanceService {
	return &GovernanceService{
		articles:  articles,
		passports: passports,
		auditRepo: auditRepo,
	}
}

func (g *GovernanceService) GetPassport(ctx context.Context, articleID string, fallbackTime time.Time) (*Passport, error) {
	if g.passports == nil {
		return DefaultPassport(articleID, fallbackTime), nil
	}
	p, err := g.passports.GetPassport(ctx, articleID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return DefaultPassport(articleID, fallbackTime), nil
	}
	if p.TLDRPoints == nil {
		p.TLDRPoints = []string{}
	}
	return p, nil
}

func (g *GovernanceService) GetPassportsMap(ctx context.Context, articles []Article) map[string]*Passport {
	out := make(map[string]*Passport, len(articles))
	if len(articles) == 0 {
		return out
	}
	ids := make([]string, len(articles))
	for i, a := range articles {
		ids[i] = a.ID
	}
	if g.passports != nil {
		if found, err := g.passports.ListPassportsByArticleIDs(ctx, ids); err == nil {
			for id, p := range found {
				if p.TLDRPoints == nil {
					p.TLDRPoints = []string{}
				}
				out[id] = p
			}
		}
	}
	for _, a := range articles {
		if _, ok := out[a.ID]; !ok {
			out[a.ID] = DefaultPassport(a.ID, a.UpdatedAt)
		}
	}
	return out
}

func (g *GovernanceService) UpsertPassport(ctx context.Context, articleID string, input PassportInput, actorID *string) (*Passport, error) {
	if _, err := g.articles.GetArticleByID(ctx, articleID); err != nil {
		return nil, err
	}
	p, err := NormalizePassportInput(articleID, input, actorID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := g.passports.UpsertPassport(ctx, p); err != nil {
		return nil, err
	}
	g.logAudit(ctx, actorID, "KNOWLEDGE_PASSPORT_UPDATED", articleID, "SUCCESS")
	return p, nil
}

// EnforcePrePublishShield scans an article's current revision before publishing, records a sanitized compliance log,
// and returns *PrePublishShieldError if blocking findings exist on a public KIP article.
func (g *GovernanceService) EnforcePrePublishShield(ctx context.Context, articleID string, actorID *string) (ShieldScanResult, error) {
	article, err := g.articles.GetArticleByID(ctx, articleID)
	if err != nil {
		return ShieldScanResult{}, err
	}
	rev, err := g.articles.GetRevision(ctx, article.ID, article.CurrentRevisionNo)
	if err != nil {
		return ShieldScanResult{}, err
	}
	passport, err := g.GetPassport(ctx, article.ID, article.UpdatedAt)
	if err != nil {
		return ShieldScanResult{}, err
	}

	summary := ""
	if article.Summary != nil {
		summary = *article.Summary
	}
	tldr := passport.TLDRSummary
	if len(passport.TLDRPoints) > 0 {
		tldr += "\n" + strings.Join(passport.TLDRPoints, "\n")
	}

	result := ScanForKIPAndPDP(article.Title, summary, tldr, rev.Body, passport.KIPClassification)

	if g.passports != nil {
		logEntry := &ComplianceCheckLog{
			ID:                uuid.New().String(),
			EntityType:        "knowledge",
			EntityID:          article.ID,
			RevisionNo:        rev.RevisionNo,
			KIPClassification: result.KIPClassification,
			FindingsCount:     result.FindingsCount,
			BlockingCount:     result.BlockingCount,
			Findings:          result.Findings,
			Decision:          result.Decision,
			ActorUserID:       actorID,
			CheckedAt:         time.Now().UTC(),
		}
		_ = g.passports.RecordComplianceCheck(ctx, logEntry)
	}

	if result.Blocked {
		g.logAudit(ctx, actorID, "KNOWLEDGE_KIP_PDP_SHIELD_BLOCKED", article.ID, "DENIED")
		return result, &PrePublishShieldError{Result: result}
	}
	g.logAudit(ctx, actorID, "KNOWLEDGE_KIP_PDP_SHIELD_PASSED", article.ID, "SUCCESS")
	return result, nil
}

func (g *GovernanceService) ListComplianceLogs(ctx context.Context, articleID string) ([]ComplianceCheckLog, error) {
	if _, err := g.articles.GetArticleByID(ctx, articleID); err != nil {
		return nil, err
	}
	if g.passports == nil {
		return []ComplianceCheckLog{}, nil
	}
	logs, err := g.passports.ListComplianceChecks(ctx, "knowledge", articleID, 20)
	if err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []ComplianceCheckLog{}
	}
	return logs, nil
}

func (g *GovernanceService) logAudit(ctx context.Context, actorID *string, action, targetID, result string) {
	if g.auditRepo == nil {
		return
	}
	actorStr := ""
	if actorID != nil {
		actorStr = *actorID
	}
	_ = g.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
		ID:          uuid.New().String(),
		ActorUserID: actorStr,
		Action:      action,
		TargetType:  "knowledge",
		TargetID:    targetID,
		Result:      result,
		OccurredAt:  time.Now().UTC(),
	})
}

// MarshalFindingsJSON safely encodes sanitized findings for storage.
func MarshalFindingsJSON(findings []ShieldFinding) ([]byte, error) {
	if findings == nil {
		findings = []ShieldFinding{}
	}
	return json.Marshal(findings)
}
