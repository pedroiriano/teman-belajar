package jp

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"teman-belajar-api/internal/domain/audit"
	"teman-belajar-api/internal/domain/learning"
	"teman-belajar-api/internal/domain/notification"
)

type TranscriptPort interface {
	GetMyTranscript(ctx context.Context, identity learning.FederatedIdentity) (*learning.LearnerTranscript, error)
}

type NotificationPort interface {
	Deliver(ctx context.Context, d notification.Delivery) (notification.DeliveryResult, error)
}

type Service struct {
	repo       Repository
	transcript TranscriptPort
	notifier   NotificationPort
	auditRepo  audit.Repository
	now        func() time.Time
}

func NewService(repo Repository, transcript TranscriptPort, notifier NotificationPort, auditRepo audit.Repository) *Service {
	return &Service{
		repo:       repo,
		transcript: transcript,
		notifier:   notifier,
		auditRepo:  auditRepo,
		now:        time.Now,
	}
}

func jakartaLoc() *time.Location {
	return time.FixedZone("WIB", 7*3600)
}

func RoundQuarterJP(minutes int) float64 {
	if minutes <= 0 {
		return 0.25
	}
	raw := float64(minutes) / 45.0
	rounded := math.Round(raw*4.0) / 4.0
	if rounded < 0.25 {
		rounded = 0.25
	}
	return rounded
}

func RoundTwo(v float64) float64 {
	return math.Round(v*100.0) / 100.0
}

func EffectiveTargetJP(prof Profile, pol Policy) float64 {
	if prof.ExemptionStatus == "exempt" {
		return 0
	}
	if prof.ExemptionStatus == "prorated" && prof.CustomTargetJP != nil && *prof.CustomTargetJP >= 0 {
		return RoundTwo(*prof.CustomTargetJP)
	}
	switch prof.ASNCategory {
	case "pppk":
		return RoundTwo(pol.PPPKTargetJP)
	case "non_asn":
		return RoundTwo(pol.NonASNTargetJP)
	default:
		return RoundTwo(pol.PNSTargetJP)
	}
}

func ComputeComplianceStatus(verifiedJP, targetJP float64, exemptionStatus string, year int, now time.Time) (string, string) {
	if exemptionStatus == "exempt" || targetJP <= 0 {
		return "exempt", "Dikecualikan / Opsional"
	}
	if verifiedJP >= targetJP {
		return "met", "Terpenuhi"
	}
	locNow := now.In(jakartaLoc())
	curYear := locNow.Year()
	if curYear > year {
		return "unmet", "Belum Terpenuhi"
	}
	if curYear < year {
		return "on_track", "Sesuai Laju"
	}
	month := int(locNow.Month())
	if month >= 7 && verifiedJP == 0 {
		return "unmet", "Belum Terpenuhi"
	}
	pct := (verifiedJP / targetJP) * 100.0
	switch {
	case month >= 10:
		if pct < 75.0 {
			return "at_risk", "Perlu Perhatian"
		}
		return "on_track", "Sesuai Laju"
	case month >= 7:
		if pct < 50.0 {
			return "at_risk", "Perlu Perhatian"
		}
		return "on_track", "Sesuai Laju"
	case month >= 4:
		if pct < 25.0 {
			return "at_risk", "Perlu Perhatian"
		}
		return "on_track", "Sesuai Laju"
	default:
		return "on_track", "Sesuai Laju"
	}
}

func SourceLabel(sourceType string) string {
	switch sourceType {
	case "moodle_course":
		return "Kursus Formal Moodle"
	case "training_program":
		return "Pelatihan Penuh"
	case "webinar":
		return "Webinar & Sesi Live"
	case "learning_path":
		return "Jalur Belajar"
	case "microlearning":
		return "Pembelajaran Singkat (Belajar Mandiri)"
	case "kms_article":
		return "Kontribusi Pengetahuan KMS"
	case "external_claim":
		return "Klaim Sertifikat Eksternal"
	default:
		return sourceType
	}
}

func (s *Service) NormalizeYear(year int) int {
	if year < 2020 || year > 2100 {
		return s.now().In(jakartaLoc()).Year()
	}
	return year
}

func (s *Service) EnsureProfile(ctx context.Context, id Identity) (Profile, error) {
	prof, found, err := s.repo.GetProfile(ctx, id.Subject)
	if err != nil {
		return Profile{}, err
	}
	if found {
		if (prof.DisplayName == "" && id.Name != "") || (prof.Email == "" && id.Email != "") {
			if prof.DisplayName == "" {
				prof.DisplayName = firstStr(id.Name, id.Username, "Pegawai ASN")
			}
			if prof.Username == "" {
				prof.Username = id.Username
			}
			if prof.Email == "" {
				prof.Email = id.Email
			}
			prof, _ = s.repo.UpsertProfile(ctx, prof)
		}
		return prof, nil
	}
	prof = Profile{
		UserSubject:     id.Subject,
		DisplayName:     firstStr(id.Name, id.Username, "Pegawai ASN"),
		Username:        id.Username,
		Email:           id.Email,
		ASNCategory:     "pns",
		OPDName:         "Belum Ditetapkan",
		ExemptionStatus: "active",
		UpdatedAt:       s.now().UTC(),
	}
	return s.repo.UpsertProfile(ctx, prof)
}

func (s *Service) SyncMyJP(ctx context.Context, id Identity, year int) (int, error) {
	year = s.NormalizeYear(year)
	if _, err := s.EnsureProfile(ctx, id); err != nil {
		return 0, err
	}
	pol, err := s.repo.GetOrCreatePolicy(ctx, year)
	if err != nil {
		return 0, err
	}

	candidates, err := s.repo.FindPortalSyncCandidates(ctx, id.Subject, year, pol)
	if err != nil {
		return 0, err
	}

	// Optional live Moodle completed course sync via existing learning.Service adapter
	if s.transcript != nil {
		tr, trErr := s.transcript.GetMyTranscript(ctx, learning.FederatedIdentity{
			Subject:  id.Subject,
			Username: id.Username,
			Email:    id.Email,
			Name:     id.Name,
		})
		if trErr == nil && tr != nil {
			loc := jakartaLoc()
			for _, c := range tr.Courses {
				if !c.Completed {
					continue
				}
				compAt := s.now().In(loc)
				if c.CompletedAt != nil && *c.CompletedAt > 0 {
					compAt = time.Unix(*c.CompletedAt, 0).In(loc)
				} else if c.CertificateIssuedAt != nil && *c.CertificateIssuedAt > 0 {
					compAt = time.Unix(*c.CertificateIssuedAt, 0).In(loc)
				}
				if compAt.Year() != year {
					continue
				}
				jpVal, ch := s.repo.LookupCourseJPCredits(ctx, c.CourseID)
				if jpVal <= 0 {
					jpVal = 8.00
				}
				if ch == "" {
					ch = "klasikal"
				}
				candidates = append(candidates, SyncedCandidate{
					SourceType:      "moodle_course",
					SourceRefID:     strconv.Itoa(c.CourseID),
					Title:           firstStr(c.CourseName, c.ShortName, "Kursus Moodle #"+strconv.Itoa(c.CourseID)),
					Organizer:       "Teman Belajar · Moodle LMS",
					Channel:         ch,
					RawJP:           jpVal,
					CertificateCode: c.CertificateCode,
					EvidenceURL:     c.VerificationURL,
					CompletedAt:     compAt.UTC(),
				})
			}
		}
	}

	// Apply deterministic caps across existing + new entries per source
	existing, err := s.repo.ListLedgerByUserYear(ctx, id.Subject, year, "")
	if err != nil {
		return 0, err
	}
	existingKeys := make(map[string]LedgerEntry, len(existing))
	var usedSelf, usedKMS float64
	for _, e := range existing {
		key := e.SourceType + "::" + e.SourceRefID
		existingKeys[key] = e
		if e.Status != "verified" {
			continue
		}
		if e.SourceType == "microlearning" {
			usedSelf += e.CreditedJP
		} else if e.SourceType == "kms_article" {
			usedKMS += e.CreditedJP
		}
	}

	synced := 0
	for _, cand := range candidates {
		key := cand.SourceType + "::" + cand.SourceRefID
		if prev, exists := existingKeys[key]; exists {
			// Respect revoked entries or already recorded entries (idempotent!)
			if prev.Status == "revoked" || prev.Status == "verified" {
				continue
			}
		}
		credited := RoundTwo(cand.RawJP)
		capNote := ""
		if cand.SourceType == "microlearning" {
			rem := RoundTwo(pol.SelfLearningCapJP - usedSelf)
			if rem <= 0 {
				credited = 0
				capNote = "Plafon belajar mandiri tahunan tercapai"
			} else if credited > rem {
				credited = rem
				capNote = "Disesuaikan batas plafon belajar mandiri tahunan"
			}
			usedSelf = RoundTwo(usedSelf + credited)
		} else if cand.SourceType == "kms_article" {
			rem := RoundTwo(pol.KMSContributionCapJP - usedKMS)
			if rem <= 0 {
				credited = 0
				capNote = "Plafon kontribusi KMS tahunan tercapai"
			} else if credited > rem {
				credited = rem
				capNote = "Disesuaikan batas plafon kontribusi KMS tahunan"
			}
			usedKMS = RoundTwo(usedKMS + credited)
		}

		entry := LedgerEntry{
			ID:              uuid.NewString(),
			UserSubject:     id.Subject,
			Year:            year,
			SourceType:      cand.SourceType,
			SourceRefID:     cand.SourceRefID,
			Title:           cand.Title,
			Organizer:       firstStr(cand.Organizer, "Teman Belajar"),
			Channel:         normalizeChannel(cand.Channel),
			RawJP:           RoundTwo(cand.RawJP),
			CreditedJP:      credited,
			CapNote:         capNote,
			Status:          "verified",
			CertificateCode: cand.CertificateCode,
			EvidenceURL:     cand.EvidenceURL,
			CompletedAt:     cand.CompletedAt,
			RecordedAt:      s.now().UTC(),
		}
		if _, err := s.repo.UpsertLedgerEntry(ctx, entry); err == nil {
			synced++
			existingKeys[key] = entry
		}
	}
	return synced, nil
}

func (s *Service) GetMySummary(ctx context.Context, id Identity, year int, doSync bool) (Summary, error) {
	year = s.NormalizeYear(year)
	prof, err := s.EnsureProfile(ctx, id)
	if err != nil {
		return Summary{}, err
	}
	pol, err := s.repo.GetOrCreatePolicy(ctx, year)
	if err != nil {
		return Summary{}, err
	}
	synced := 0
	if doSync {
		synced, _ = s.SyncMyJP(ctx, id, year)
	}
	entries, err := s.repo.ListLedgerByUserYear(ctx, id.Subject, year, "")
	if err != nil {
		return Summary{}, err
	}
	claims, err := s.repo.ListClaimsByUser(ctx, id.Subject, year)
	if err != nil {
		return Summary{}, err
	}

	var verifiedJP, pendingJP, klasikalJP, nonklasikalJP, selfUsed, kmsUsed float64
	bySrc := map[string]*SourceBreakdown{}
	order := []string{"moodle_course", "training_program", "webinar", "learning_path", "microlearning", "kms_article", "external_claim"}
	for _, st := range order {
		b := &SourceBreakdown{SourceType: st, Label: SourceLabel(st)}
		if st == "microlearning" {
			b.CapJP = pol.SelfLearningCapJP
		} else if st == "kms_article" {
			b.CapJP = pol.KMSContributionCapJP
		}
		bySrc[st] = b
	}

	for _, e := range entries {
		if e.Status != "verified" {
			continue
		}
		verifiedJP += e.CreditedJP
		if e.Channel == "klasikal" {
			klasikalJP += e.CreditedJP
		} else {
			nonklasikalJP += e.CreditedJP
		}
		if e.SourceType == "microlearning" {
			selfUsed += e.CreditedJP
		} else if e.SourceType == "kms_article" {
			kmsUsed += e.CreditedJP
		}
		if b, ok := bySrc[e.SourceType]; ok {
			b.RawJP = RoundTwo(b.RawJP + e.RawJP)
			b.CreditedJP = RoundTwo(b.CreditedJP + e.CreditedJP)
			b.Count++
		}
	}
	for _, c := range claims {
		if c.Status == "submitted" {
			pendingJP += c.RequestedJP
		}
	}

	targetJP := EffectiveTargetJP(prof, pol)
	verifiedJP = RoundTwo(verifiedJP)
	pendingJP = RoundTwo(pendingJP)
	remaining := RoundTwo(math.Max(0, targetJP-verifiedJP))
	pct := 100.0
	if targetJP > 0 {
		pct = RoundTwo(math.Min(100.0, (verifiedJP/targetJP)*100.0))
	} else if verifiedJP == 0 {
		pct = 0
	}
	compStatus, compLabel := ComputeComplianceStatus(verifiedJP, targetJP, prof.ExemptionStatus, year, s.now())

	breakdown := make([]SourceBreakdown, 0, len(order))
	for _, st := range order {
		breakdown = append(breakdown, *bySrc[st])
	}
	recs, _ := s.repo.ListRecommendations(ctx, 3)

	return Summary{
		Year:               year,
		Profile:            prof,
		Policy:             pol,
		TargetJP:           targetJP,
		VerifiedJP:         verifiedJP,
		PendingJP:          pendingJP,
		RemainingJP:        remaining,
		ProgressPercent:    pct,
		ComplianceStatus:   compStatus,
		ComplianceLabel:    compLabel,
		KlasikalJP:         RoundTwo(klasikalJP),
		NonklasikalJP:      RoundTwo(nonklasikalJP),
		SelfLearningUsedJP: RoundTwo(selfUsed),
		SelfLearningCapJP:  pol.SelfLearningCapJP,
		KMSUsedJP:          RoundTwo(kmsUsed),
		KMSCapJP:           pol.KMSContributionCapJP,
		Breakdown:          breakdown,
		Recommendations:    recs,
		SyncedCount:        synced,
	}, nil
}

func (s *Service) ListMyLedger(ctx context.Context, subject string, year int, sourceType string) ([]LedgerEntry, error) {
	return s.repo.ListLedgerByUserYear(ctx, subject, s.NormalizeYear(year), strings.TrimSpace(sourceType))
}

func (s *Service) UpdateMyProfile(ctx context.Context, id Identity, in UpdateProfileInput) (Profile, error) {
	prof, err := s.EnsureProfile(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	cat := strings.ToLower(strings.TrimSpace(in.ASNCategory))
	if cat != "pns" && cat != "pppk" && cat != "non_asn" {
		return Profile{}, ErrInvalidInput
	}
	// If already verified by BKPSDM/Admin, prevent self-service tampering of ASN category/OPD
	if prof.ProfileVerifiedAt == nil {
		prof.ASNCategory = cat
		prof.OPDCode = strings.TrimSpace(in.OPDCode)
		if name := strings.TrimSpace(in.OPDName); name != "" {
			prof.OPDName = name
		}
	}
	if jt := strings.TrimSpace(in.JobTitle); jt != "" {
		prof.JobTitle = jt
	}
	if nip := strings.TrimSpace(in.NIPMasked); nip != "" {
		if len(nip) > 4 {
			nip = "••••" + nip[len(nip)-4:]
		}
		prof.NIPMasked = nip
	}
	prof.UpdatedAt = s.now().UTC()
	return s.repo.UpsertProfile(ctx, prof)
}

func (s *Service) ListMyClaims(ctx context.Context, subject string, year int) ([]ExternalClaim, error) {
	return s.repo.ListClaimsByUser(ctx, subject, s.NormalizeYear(year))
}

func (s *Service) SubmitExternalClaim(ctx context.Context, id Identity, in SubmitClaimInput) (ExternalClaim, error) {
	prof, err := s.EnsureProfile(ctx, id)
	if err != nil {
		return ExternalClaim{}, err
	}
	title := strings.TrimSpace(in.Title)
	org := strings.TrimSpace(in.Organizer)
	if len(title) < 4 || len(org) < 2 || in.RequestedJP <= 0 || in.RequestedJP > 200 || in.CompletedAt.IsZero() {
		return ExternalClaim{}, ErrInvalidInput
	}
	year := in.CompletedAt.In(jakartaLoc()).Year()
	pol, err := s.repo.GetOrCreatePolicy(ctx, year)
	if err != nil {
		return ExternalClaim{}, err
	}
	if pol.IsLocked {
		return ExternalClaim{}, ErrForbidden
	}
	claim := ExternalClaim{
		ID:                uuid.NewString(),
		UserSubject:       id.Subject,
		DisplayName:       firstStr(prof.DisplayName, id.Name, id.Username),
		OPDName:           prof.OPDName,
		Year:              year,
		Title:             title,
		Organizer:         org,
		Channel:           normalizeChannel(in.Channel),
		ActivityType:      firstStr(strings.TrimSpace(in.ActivityType), "pelatihan_eksternal"),
		CompletedAt:       in.CompletedAt.UTC(),
		RequestedJP:       RoundTwo(in.RequestedJP),
		CertificateNumber: strings.TrimSpace(in.CertificateNumber),
		EvidenceMediaID:   in.EvidenceMediaID,
		EvidenceURL:       strings.TrimSpace(in.EvidenceURL),
		Notes:             strings.TrimSpace(in.Notes),
		Status:            "submitted",
		CreatedAt:         s.now().UTC(),
		UpdatedAt:         s.now().UTC(),
	}
	created, err := s.repo.CreateClaim(ctx, claim)
	if err != nil {
		return ExternalClaim{}, err
	}
	if s.auditRepo != nil {
		_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
			ID:          uuid.NewString(),
			ActorUserID: id.Subject,
			Action:      "JP_EXTERNAL_CLAIM_SUBMITTED",
			Module:      "jp",
			TargetType:  "jp_external_claim",
			TargetID:    created.ID,
			Result:      "CREATED",
			Metadata:    map[string]string{"title": created.Title, "jp_year": strconv.Itoa(created.Year)},
			OccurredAt:  s.now().UTC(),
		})
	}
	return created, nil
}

// --- Admin / BKPSDM Operations ---

func (s *Service) GetPolicy(ctx context.Context, year int) (Policy, error) {
	return s.repo.GetOrCreatePolicy(ctx, s.NormalizeYear(year))
}

func (s *Service) UpdatePolicy(ctx context.Context, year int, p Policy, actor string) (Policy, error) {
	year = s.NormalizeYear(year)
	if p.PNSTargetJP < 0 || p.PPPKTargetJP < 0 || p.NonASNTargetJP < 0 || p.SelfLearningCapJP < 0 || p.KMSContributionCapJP < 0 || p.KMSArticleJP < 0 {
		return Policy{}, ErrInvalidInput
	}
	if p.PPPKMode != "target" && p.PPPKMode != "cap" {
		p.PPPKMode = "target"
	}
	p.Year = year
	if p.ClaimDeadlineAt.IsZero() {
		p.ClaimDeadlineAt = time.Date(year+1, 1, 15, 16, 59, 59, 0, time.UTC)
	}
	p.UpdatedBy = firstStr(actor, "admin")
	p.UpdatedAt = s.now().UTC()
	saved, err := s.repo.UpsertPolicy(ctx, p)
	if err != nil {
		return Policy{}, err
	}
	if s.auditRepo != nil {
		_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
			ID:          uuid.NewString(),
			ActorUserID: actor,
			Action:      "JP_POLICY_UPDATED",
			Module:      "jp",
			TargetType:  "jp_annual_policy",
			TargetID:    strconv.Itoa(year),
			Result:      "SUCCESS",
			OccurredAt:  s.now().UTC(),
		})
	}
	return saved, nil
}

func (s *Service) AdminOverviewAndLearners(ctx context.Context, year int, opdCode, category, statusFilter, q string) (AdminOverview, []AdminLearnerRow, error) {
	year = s.NormalizeYear(year)
	pol, err := s.repo.GetOrCreatePolicy(ctx, year)
	if err != nil {
		return AdminOverview{}, nil, err
	}
	profiles, err := s.repo.ListProfiles(ctx, strings.TrimSpace(opdCode), strings.TrimSpace(category), strings.TrimSpace(q))
	if err != nil {
		return AdminOverview{}, nil, err
	}
	allLedger, err := s.repo.ListAllLedgerByYear(ctx, year)
	if err != nil {
		return AdminOverview{}, nil, err
	}
	pendingClaims, _ := s.repo.ListAdminClaims(ctx, "submitted", year)

	type agg struct {
		verified float64
		count    int
	}
	byUser := map[string]*agg{}
	pendingByUser := map[string]float64{}
	for _, c := range pendingClaims {
		pendingByUser[c.UserSubject] += c.RequestedJP
	}

	var totalKlasikal, totalNonklasikal float64
	srcMap := map[string]*SourceBreakdown{}
	for _, st := range []string{"moodle_course", "training_program", "webinar", "learning_path", "microlearning", "kms_article", "external_claim"} {
		srcMap[st] = &SourceBreakdown{SourceType: st, Label: SourceLabel(st)}
	}
	for _, e := range allLedger {
		if e.Status != "verified" {
			continue
		}
		a := byUser[e.UserSubject]
		if a == nil {
			a = &agg{}
			byUser[e.UserSubject] = a
		}
		a.verified += e.CreditedJP
		a.count++
		if e.Channel == "klasikal" {
			totalKlasikal += e.CreditedJP
		} else {
			totalNonklasikal += e.CreditedJP
		}
		if b, ok := srcMap[e.SourceType]; ok {
			b.RawJP = RoundTwo(b.RawJP + e.RawJP)
			b.CreditedJP = RoundTwo(b.CreditedJP + e.CreditedJP)
			b.Count++
		}
	}

	opdMap := map[string]*OPDComplianceRow{}
	opdSumJP := map[string]float64{}
	var learners []AdminLearnerRow
	var totalJP float64
	ov := AdminOverview{
		Year:          year,
		Policy:        pol,
		TotalLearners: len(profiles),
		PendingClaims: len(pendingClaims),
		KlasikalJP:    RoundTwo(totalKlasikal),
		NonklasikalJP: RoundTwo(totalNonklasikal),
	}

	for _, prof := range profiles {
		a := byUser[prof.UserSubject]
		var ver float64
		var cnt int
		if a != nil {
			ver = RoundTwo(a.verified)
			cnt = a.count
		}
		pend := RoundTwo(pendingByUser[prof.UserSubject])
		target := EffectiveTargetJP(prof, pol)
		rem := RoundTwo(math.Max(0, target-ver))
		pct := 100.0
		if target > 0 {
			pct = RoundTwo(math.Min(100.0, (ver/target)*100.0))
		} else if ver == 0 {
			pct = 0
		}
		st, lbl := ComputeComplianceStatus(ver, target, prof.ExemptionStatus, year, s.now())
		if st != "exempt" {
			ov.ObligatedCount++
			switch st {
			case "met":
				ov.MetCount++
			case "at_risk":
				ov.AtRiskCount++
			case "unmet":
				ov.UnmetCount++
			}
		}
		totalJP += ver

		opdKey := firstStr(prof.OPDCode, prof.OPDName, "UNASSIGNED")
		orow := opdMap[opdKey]
		if orow == nil {
			orow = &OPDComplianceRow{OPDCode: prof.OPDCode, OPDName: firstStr(prof.OPDName, "Belum Ditetapkan")}
			opdMap[opdKey] = orow
		}
		orow.TotalLearners++
		opdSumJP[opdKey] += ver
		switch st {
		case "met":
			orow.MetCount++
		case "on_track":
			orow.OnTrackCount++
		case "at_risk":
			orow.AtRiskCount++
		case "unmet":
			orow.UnmetCount++
		default:
			orow.ExemptCount++
		}

		if statusFilter != "" && statusFilter != st {
			continue
		}
		learners = append(learners, AdminLearnerRow{
			Profile:          prof,
			TargetJP:         target,
			VerifiedJP:       ver,
			PendingJP:        pend,
			RemainingJP:      rem,
			ProgressPercent:  pct,
			ComplianceStatus: st,
			ComplianceLabel:  lbl,
			EntriesCount:     cnt,
		})
	}

	if ov.TotalLearners > 0 {
		ov.AverageJP = RoundTwo(totalJP / float64(ov.TotalLearners))
	}
	if ov.ObligatedCount > 0 {
		ov.ComplianceRate = RoundTwo((float64(ov.MetCount) / float64(ov.ObligatedCount)) * 100.0)
	}
	for k, orow := range opdMap {
		if orow.TotalLearners > 0 {
			orow.AverageJP = RoundTwo(opdSumJP[k] / float64(orow.TotalLearners))
		}
		obligated := orow.TotalLearners - orow.ExemptCount
		if obligated > 0 {
			orow.ComplianceRate = RoundTwo((float64(orow.MetCount) / float64(obligated)) * 100.0)
		}
		ov.OPDBreakdown = append(ov.OPDBreakdown, *orow)
	}
	sort.Slice(ov.OPDBreakdown, func(i, j int) bool {
		if ov.OPDBreakdown[i].ComplianceRate != ov.OPDBreakdown[j].ComplianceRate {
			return ov.OPDBreakdown[i].ComplianceRate > ov.OPDBreakdown[j].ComplianceRate
		}
		return ov.OPDBreakdown[i].OPDName < ov.OPDBreakdown[j].OPDName
	})
	for _, st := range []string{"moodle_course", "training_program", "webinar", "learning_path", "microlearning", "kms_article", "external_claim"} {
		ov.SourceBreakdown = append(ov.SourceBreakdown, *srcMap[st])
	}
	return ov, learners, nil
}

func (s *Service) AdminUpdateProfile(ctx context.Context, subject string, in UpdateProfileInput, actor string) (Profile, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return Profile{}, ErrInvalidInput
	}
	cat := strings.ToLower(strings.TrimSpace(in.ASNCategory))
	if cat == "" {
		cat = "pns"
	}
	if cat != "pns" && cat != "pppk" && cat != "non_asn" {
		return Profile{}, ErrInvalidInput
	}
	ex := strings.ToLower(strings.TrimSpace(in.ExemptionStatus))
	if ex == "" {
		ex = "active"
	}
	if ex != "active" && ex != "prorated" && ex != "exempt" {
		return Profile{}, ErrInvalidInput
	}
	prof, found, err := s.repo.GetProfile(ctx, subject)
	if err != nil {
		return Profile{}, err
	}
	if !found {
		prof = Profile{UserSubject: subject, DisplayName: firstStr(in.DisplayName, subject)}
	}
	if strings.TrimSpace(in.DisplayName) != "" {
		prof.DisplayName = strings.TrimSpace(in.DisplayName)
	}
	prof.ASNCategory = cat
	prof.OPDCode = strings.TrimSpace(in.OPDCode)
	prof.OPDName = firstStr(strings.TrimSpace(in.OPDName), prof.OPDName, "Belum Ditetapkan")
	prof.JobTitle = strings.TrimSpace(in.JobTitle)
	prof.ExemptionStatus = ex
	prof.ExemptionReason = strings.TrimSpace(in.ExemptionReason)
	prof.CustomTargetJP = in.CustomTargetJP
	if in.Verify {
		now := s.now().UTC()
		prof.ProfileVerifiedBy = actor
		prof.ProfileVerifiedAt = &now
	}
	prof.UpdatedAt = s.now().UTC()
	saved, err := s.repo.UpsertProfile(ctx, prof)
	if err != nil {
		return Profile{}, err
	}
	if s.auditRepo != nil {
		_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
			ID:          uuid.NewString(),
			ActorUserID: actor,
			Action:      "JP_PROFILE_UPDATED",
			Module:      "jp",
			TargetType:  "learner_competency_profile",
			TargetID:    subject,
			Result:      "SUCCESS",
			OccurredAt:  s.now().UTC(),
		})
	}
	return saved, nil
}

func (s *Service) ListAdminClaims(ctx context.Context, status string, year int) ([]ExternalClaim, error) {
	return s.repo.ListAdminClaims(ctx, strings.TrimSpace(status), year)
}

func (s *Service) ReviewExternalClaim(ctx context.Context, claimID string, in ReviewClaimInput, actor string) (ExternalClaim, error) {
	dec := strings.ToLower(strings.TrimSpace(in.Decision))
	if dec != "approved" && dec != "rejected" {
		return ExternalClaim{}, ErrInvalidInput
	}
	note := strings.TrimSpace(in.ReviewNote)
	if dec == "rejected" && note == "" {
		return ExternalClaim{}, ErrInvalidInput
	}
	claim, err := s.repo.GetClaim(ctx, claimID)
	if err != nil {
		return ExternalClaim{}, err
	}
	if claim.Status != "submitted" {
		return ExternalClaim{}, ErrConflict
	}

	approvedJP := claim.RequestedJP
	if in.ApprovedJP != nil && *in.ApprovedJP > 0 && *in.ApprovedJP <= 200 {
		approvedJP = RoundTwo(*in.ApprovedJP)
	}
	var ledger *LedgerEntry
	if dec == "approved" {
		ledger = &LedgerEntry{
			ID:              uuid.NewString(),
			UserSubject:     claim.UserSubject,
			Year:            claim.Year,
			SourceType:      "external_claim",
			SourceRefID:     claim.ID,
			Title:           claim.Title,
			Organizer:       claim.Organizer,
			Channel:         claim.Channel,
			RawJP:           approvedJP,
			CreditedJP:      approvedJP,
			Status:          "verified",
			CertificateCode: claim.CertificateNumber,
			EvidenceURL:     claim.EvidenceURL,
			CompletedAt:     claim.CompletedAt,
			RecordedAt:      s.now().UTC(),
		}
	}

	updated, err := s.repo.ReviewClaimAndCredit(ctx, claimID, dec, approvedJP, note, actor, ledger)
	if err != nil {
		return ExternalClaim{}, err
	}
	if s.notifier != nil {
		title := "Klaim JP Eksternal Disetujui"
		body := "Klaim \"" + updated.Title + "\" telah disetujui sebesar " + strconv.FormatFloat(approvedJP, 'f', -1, 64) + " JP dan masuk ke Buku Besar JP Anda."
		if dec == "rejected" {
			title = "Klaim JP Eksternal Perlu Perbaikan"
			body = "Klaim \"" + updated.Title + "\" ditolak: " + note
		}
		_, _ = s.notifier.Deliver(ctx, notification.Delivery{
			EventID:       "jp-claim-" + updated.ID + "-" + dec,
			SchemaVersion: notification.EventSchemaVersion,
			Source:        "jp",
			UserSubject:   updated.UserSubject,
			Audience:      notification.AudiencePortal,
			EventType:     notification.EventLearningCourseCompleted,
			Title:         title,
			Body:          body,
			DeepLink:      "/profile/jp?year=" + strconv.Itoa(updated.Year),
			Priority:      notification.PriorityNormal,
			AvailableAt:   s.now().UTC(),
		})
	}
	if s.auditRepo != nil {
		_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
			ID:          uuid.NewString(),
			ActorUserID: actor,
			Action:      "JP_EXTERNAL_CLAIM_" + strings.ToUpper(dec),
			Module:      "jp",
			TargetType:  "jp_external_claim",
			TargetID:    updated.ID,
			Result:      "SUCCESS",
			Metadata:    map[string]string{"approved_jp": strconv.FormatFloat(approvedJP, 'f', -1, 64)},
			OccurredAt:  s.now().UTC(),
		})
	}
	return updated, nil
}

func (s *Service) RevokeLedgerEntry(ctx context.Context, entryID, reason, actor string) (LedgerEntry, error) {
	reason = strings.TrimSpace(reason)
	if strings.TrimSpace(entryID) == "" || len(reason) < 3 {
		return LedgerEntry{}, ErrInvalidInput
	}
	revoked, err := s.repo.RevokeLedgerEntry(ctx, entryID, reason, actor)
	if err != nil {
		return LedgerEntry{}, err
	}
	if s.auditRepo != nil {
		_ = s.auditRepo.CreateEvent(ctx, &audit.AuditEvent{
			ID:          uuid.NewString(),
			ActorUserID: actor,
			Action:      "JP_LEDGER_REVOKED",
			Module:      "jp",
			TargetType:  "jp_ledger_entry",
			TargetID:    revoked.ID,
			Result:      "SUCCESS",
			Metadata:    map[string]string{"reason": reason},
			OccurredAt:  s.now().UTC(),
		})
	}
	return revoked, nil
}

func normalizeChannel(ch string) string {
	if strings.EqualFold(strings.TrimSpace(ch), "klasikal") {
		return "klasikal"
	}
	return "nonklasikal"
}

func firstStr(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}
