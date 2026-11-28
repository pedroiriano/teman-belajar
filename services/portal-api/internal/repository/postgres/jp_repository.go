package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"teman-belajar-api/internal/domain/jp"
)

type JPRepository struct {
	db *sql.DB
}

func NewJPRepository(db *sql.DB) *JPRepository {
	return &JPRepository{db: db}
}

func (r *JPRepository) GetOrCreatePolicy(ctx context.Context, year int) (jp.Policy, error) {
	var p jp.Policy
	err := r.db.QueryRowContext(ctx, `
		SELECT jp_year, pns_target_jp, pppk_target_jp, pppk_mode, non_asn_target_jp,
		       self_learning_cap_jp, kms_contribution_cap_jp, kms_article_jp,
		       claim_deadline_at, is_locked, updated_by, updated_at
		FROM jp_annual_policies
		WHERE jp_year = $1
	`, year).Scan(
		&p.Year, &p.PNSTargetJP, &p.PPPKTargetJP, &p.PPPKMode, &p.NonASNTargetJP,
		&p.SelfLearningCapJP, &p.KMSContributionCapJP, &p.KMSArticleJP,
		&p.ClaimDeadlineAt, &p.IsLocked, &p.UpdatedBy, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		p = jp.Policy{
			Year:                 year,
			PNSTargetJP:          20.0,
			PPPKTargetJP:         24.0,
			PPPKMode:             "target",
			NonASNTargetJP:       0.0,
			SelfLearningCapJP:    4.0,
			KMSContributionCapJP: 6.0,
			KMSArticleJP:         2.0,
			ClaimDeadlineAt:      time.Date(year+1, 1, 15, 16, 59, 59, 0, time.UTC),
			IsLocked:             false,
			UpdatedBy:            "system",
			UpdatedAt:            time.Now().UTC(),
		}
		return r.UpsertPolicy(ctx, p)
	}
	return p, err
}

func (r *JPRepository) UpsertPolicy(ctx context.Context, p jp.Policy) (jp.Policy, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO jp_annual_policies (
			jp_year, pns_target_jp, pppk_target_jp, pppk_mode, non_asn_target_jp,
			self_learning_cap_jp, kms_contribution_cap_jp, kms_article_jp,
			claim_deadline_at, is_locked, updated_by, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
		ON CONFLICT (jp_year) DO UPDATE SET
			pns_target_jp = EXCLUDED.pns_target_jp,
			pppk_target_jp = EXCLUDED.pppk_target_jp,
			pppk_mode = EXCLUDED.pppk_mode,
			non_asn_target_jp = EXCLUDED.non_asn_target_jp,
			self_learning_cap_jp = EXCLUDED.self_learning_cap_jp,
			kms_contribution_cap_jp = EXCLUDED.kms_contribution_cap_jp,
			kms_article_jp = EXCLUDED.kms_article_jp,
			claim_deadline_at = EXCLUDED.claim_deadline_at,
			is_locked = EXCLUDED.is_locked,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()
		RETURNING jp_year, pns_target_jp, pppk_target_jp, pppk_mode, non_asn_target_jp,
		          self_learning_cap_jp, kms_contribution_cap_jp, kms_article_jp,
		          claim_deadline_at, is_locked, updated_by, updated_at
	`, p.Year, p.PNSTargetJP, p.PPPKTargetJP, p.PPPKMode, p.NonASNTargetJP,
		p.SelfLearningCapJP, p.KMSContributionCapJP, p.KMSArticleJP,
		p.ClaimDeadlineAt, p.IsLocked, p.UpdatedBy,
	).Scan(
		&p.Year, &p.PNSTargetJP, &p.PPPKTargetJP, &p.PPPKMode, &p.NonASNTargetJP,
		&p.SelfLearningCapJP, &p.KMSContributionCapJP, &p.KMSArticleJP,
		&p.ClaimDeadlineAt, &p.IsLocked, &p.UpdatedBy, &p.UpdatedAt,
	)
	return p, err
}

func (r *JPRepository) GetProfile(ctx context.Context, subject string) (jp.Profile, bool, error) {
	var p jp.Profile
	var custom sql.NullFloat64
	var verAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT user_subject, display_name, username, email, asn_category, nip_masked,
		       opd_code, opd_name, job_title, exemption_status, exemption_reason,
		       custom_target_jp, profile_verified_by, profile_verified_at, updated_at
		FROM learner_competency_profiles
		WHERE user_subject = $1
	`, subject).Scan(
		&p.UserSubject, &p.DisplayName, &p.Username, &p.Email, &p.ASNCategory, &p.NIPMasked,
		&p.OPDCode, &p.OPDName, &p.JobTitle, &p.ExemptionStatus, &p.ExemptionReason,
		&custom, &p.ProfileVerifiedBy, &verAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return jp.Profile{}, false, nil
	}
	if err != nil {
		return jp.Profile{}, false, err
	}
	if custom.Valid {
		v := custom.Float64
		p.CustomTargetJP = &v
	}
	if verAt.Valid {
		t := verAt.Time
		p.ProfileVerifiedAt = &t
	}
	return p, true, nil
}

func (r *JPRepository) UpsertProfile(ctx context.Context, p jp.Profile) (jp.Profile, error) {
	var custom any
	if p.CustomTargetJP != nil {
		custom = *p.CustomTargetJP
	}
	var verAt any
	if p.ProfileVerifiedAt != nil {
		verAt = *p.ProfileVerifiedAt
	}
	var outCustom sql.NullFloat64
	var outVerAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO learner_competency_profiles (
			user_subject, display_name, username, email, asn_category, nip_masked,
			opd_code, opd_name, job_title, exemption_status, exemption_reason,
			custom_target_jp, profile_verified_by, profile_verified_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,NOW())
		ON CONFLICT (user_subject) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			username = COALESCE(NULLIF(EXCLUDED.username,''), learner_competency_profiles.username),
			email = COALESCE(NULLIF(EXCLUDED.email,''), learner_competency_profiles.email),
			asn_category = EXCLUDED.asn_category,
			nip_masked = EXCLUDED.nip_masked,
			opd_code = EXCLUDED.opd_code,
			opd_name = EXCLUDED.opd_name,
			job_title = EXCLUDED.job_title,
			exemption_status = EXCLUDED.exemption_status,
			exemption_reason = EXCLUDED.exemption_reason,
			custom_target_jp = EXCLUDED.custom_target_jp,
			profile_verified_by = EXCLUDED.profile_verified_by,
			profile_verified_at = EXCLUDED.profile_verified_at,
			updated_at = NOW()
		RETURNING user_subject, display_name, username, email, asn_category, nip_masked,
		          opd_code, opd_name, job_title, exemption_status, exemption_reason,
		          custom_target_jp, profile_verified_by, profile_verified_at, updated_at
	`, p.UserSubject, p.DisplayName, p.Username, p.Email, p.ASNCategory, p.NIPMasked,
		p.OPDCode, p.OPDName, p.JobTitle, p.ExemptionStatus, p.ExemptionReason,
		custom, p.ProfileVerifiedBy, verAt,
	).Scan(
		&p.UserSubject, &p.DisplayName, &p.Username, &p.Email, &p.ASNCategory, &p.NIPMasked,
		&p.OPDCode, &p.OPDName, &p.JobTitle, &p.ExemptionStatus, &p.ExemptionReason,
		&outCustom, &p.ProfileVerifiedBy, &outVerAt, &p.UpdatedAt,
	)
	if err != nil {
		return jp.Profile{}, err
	}
	if outCustom.Valid {
		v := outCustom.Float64
		p.CustomTargetJP = &v
	} else {
		p.CustomTargetJP = nil
	}
	if outVerAt.Valid {
		t := outVerAt.Time
		p.ProfileVerifiedAt = &t
	} else {
		p.ProfileVerifiedAt = nil
	}
	return p, nil
}

func (r *JPRepository) ListProfiles(ctx context.Context, opdCode, category, q string) ([]jp.Profile, error) {
	where := []string{"1=1"}
	args := []any{}
	idx := 1
	if opdCode != "" {
		where = append(where, fmt.Sprintf("(LOWER(opd_code) = LOWER($%d) OR LOWER(opd_name) LIKE LOWER($%d))", idx, idx+1))
		args = append(args, opdCode, "%"+opdCode+"%")
		idx += 2
	}
	if category != "" {
		where = append(where, fmt.Sprintf("asn_category = $%d", idx))
		args = append(args, category)
		idx++
	}
	if q != "" {
		where = append(where, fmt.Sprintf("(LOWER(display_name) LIKE LOWER($%d) OR LOWER(opd_name) LIKE LOWER($%d) OR LOWER(job_title) LIKE LOWER($%d) OR LOWER(username) LIKE LOWER($%d))", idx, idx, idx, idx))
		args = append(args, "%"+q+"%")
		idx++
	}
	// #nosec G202 -- where clauses contain only static column filters and $N placeholders
	query := `
		SELECT user_subject, display_name, username, email, asn_category, nip_masked,
		       opd_code, opd_name, job_title, exemption_status, exemption_reason,
		       custom_target_jp, profile_verified_by, profile_verified_at, updated_at
		FROM learner_competency_profiles
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY opd_name ASC, display_name ASC
		LIMIT 500
	`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []jp.Profile
	for rows.Next() {
		var p jp.Profile
		var custom sql.NullFloat64
		var verAt sql.NullTime
		if err := rows.Scan(
			&p.UserSubject, &p.DisplayName, &p.Username, &p.Email, &p.ASNCategory, &p.NIPMasked,
			&p.OPDCode, &p.OPDName, &p.JobTitle, &p.ExemptionStatus, &p.ExemptionReason,
			&custom, &p.ProfileVerifiedBy, &verAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if custom.Valid {
			v := custom.Float64
			p.CustomTargetJP = &v
		}
		if verAt.Valid {
			t := verAt.Time
			p.ProfileVerifiedAt = &t
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *JPRepository) UpsertLedgerEntry(ctx context.Context, e jp.LedgerEntry) (jp.LedgerEntry, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO jp_ledger_entries (
			id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
			channel, raw_jp, credited_jp, cap_note, status, certificate_code,
			evidence_url, completed_at, recorded_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		ON CONFLICT (user_subject, source_type, source_ref_id, jp_year) DO UPDATE SET
			title = EXCLUDED.title,
			organizer = EXCLUDED.organizer,
			certificate_code = COALESCE(NULLIF(EXCLUDED.certificate_code,''), jp_ledger_entries.certificate_code),
			evidence_url = COALESCE(NULLIF(EXCLUDED.evidence_url,''), jp_ledger_entries.evidence_url)
		WHERE jp_ledger_entries.status = 'verified'
		RETURNING id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
		          channel, raw_jp, credited_jp, cap_note, status, certificate_code,
		          evidence_url, completed_at, recorded_at, revoked_reason, revoked_by
	`, e.ID, e.UserSubject, e.Year, e.SourceType, e.SourceRefID, e.Title, e.Organizer,
		e.Channel, e.RawJP, e.CreditedJP, e.CapNote, e.Status, e.CertificateCode,
		e.EvidenceURL, e.CompletedAt, e.RecordedAt,
	).Scan(
		&e.ID, &e.UserSubject, &e.Year, &e.SourceType, &e.SourceRefID, &e.Title, &e.Organizer,
		&e.Channel, &e.RawJP, &e.CreditedJP, &e.CapNote, &e.Status, &e.CertificateCode,
		&e.EvidenceURL, &e.CompletedAt, &e.RecordedAt, &e.RevokedReason, &e.RevokedBy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return e, nil
	}
	return e, err
}

func scanLedgerRows(rows *sql.Rows) ([]jp.LedgerEntry, error) {
	var out []jp.LedgerEntry
	for rows.Next() {
		var e jp.LedgerEntry
		if err := rows.Scan(
			&e.ID, &e.UserSubject, &e.Year, &e.SourceType, &e.SourceRefID, &e.Title, &e.Organizer,
			&e.Channel, &e.RawJP, &e.CreditedJP, &e.CapNote, &e.Status, &e.CertificateCode,
			&e.EvidenceURL, &e.CompletedAt, &e.RecordedAt, &e.RevokedReason, &e.RevokedBy,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *JPRepository) ListLedgerByUserYear(ctx context.Context, subject string, year int, sourceType string) ([]jp.LedgerEntry, error) {
	query := `
		SELECT id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
		       channel, raw_jp, credited_jp, cap_note, status, certificate_code,
		       evidence_url, completed_at, recorded_at, revoked_reason, revoked_by
		FROM jp_ledger_entries
		WHERE user_subject = $1 AND jp_year = $2
	`
	args := []any{subject, year}
	if sourceType != "" {
		query += " AND source_type = $3"
		args = append(args, sourceType)
	}
	query += " ORDER BY completed_at DESC, recorded_at DESC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLedgerRows(rows)
}

func (r *JPRepository) ListAllLedgerByYear(ctx context.Context, year int) ([]jp.LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
		       channel, raw_jp, credited_jp, cap_note, status, certificate_code,
		       evidence_url, completed_at, recorded_at, revoked_reason, revoked_by
		FROM jp_ledger_entries
		WHERE jp_year = $1
		ORDER BY completed_at DESC
	`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLedgerRows(rows)
}

func (r *JPRepository) RevokeLedgerEntry(ctx context.Context, id, reason, actor string) (jp.LedgerEntry, error) {
	var e jp.LedgerEntry
	err := r.db.QueryRowContext(ctx, `
		UPDATE jp_ledger_entries
		SET status = 'revoked', credited_jp = 0, revoked_reason = $2, revoked_by = $3
		WHERE id = $1
		RETURNING id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
		          channel, raw_jp, credited_jp, cap_note, status, certificate_code,
		          evidence_url, completed_at, recorded_at, revoked_reason, revoked_by
	`, id, reason, actor).Scan(
		&e.ID, &e.UserSubject, &e.Year, &e.SourceType, &e.SourceRefID, &e.Title, &e.Organizer,
		&e.Channel, &e.RawJP, &e.CreditedJP, &e.CapNote, &e.Status, &e.CertificateCode,
		&e.EvidenceURL, &e.CompletedAt, &e.RecordedAt, &e.RevokedReason, &e.RevokedBy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return jp.LedgerEntry{}, jp.ErrNotFound
	}
	return e, err
}

func scanClaimRows(rows *sql.Rows) ([]jp.ExternalClaim, error) {
	var out []jp.ExternalClaim
	for rows.Next() {
		var c jp.ExternalClaim
		var appJP sql.NullFloat64
		var medID, ledID sql.NullString
		var revAt sql.NullTime
		if err := rows.Scan(
			&c.ID, &c.UserSubject, &c.DisplayName, &c.OPDName, &c.Year, &c.Title, &c.Organizer,
			&c.Channel, &c.ActivityType, &c.CompletedAt, &c.RequestedJP, &appJP,
			&c.CertificateNumber, &medID, &c.EvidenceURL, &c.Notes, &c.Status,
			&c.ReviewerSubject, &c.ReviewNote, &revAt, &ledID, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if appJP.Valid {
			v := appJP.Float64
			c.ApprovedJP = &v
		}
		if medID.Valid {
			v := medID.String
			c.EvidenceMediaID = &v
		}
		if revAt.Valid {
			t := revAt.Time
			c.ReviewedAt = &t
		}
		if ledID.Valid {
			v := ledID.String
			c.LedgerEntryID = &v
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *JPRepository) CreateClaim(ctx context.Context, c jp.ExternalClaim) (jp.ExternalClaim, error) {
	var medID any
	if c.EvidenceMediaID != nil && strings.TrimSpace(*c.EvidenceMediaID) != "" {
		medID = strings.TrimSpace(*c.EvidenceMediaID)
	}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO jp_external_claims (
			id, user_subject, display_name, opd_name, jp_year, title, organizer,
			channel, activity_type, completed_at, requested_jp, certificate_number,
			evidence_media_id, evidence_url, notes, status, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,'submitted',NOW(),NOW())
		RETURNING id, created_at, updated_at
	`, c.ID, c.UserSubject, c.DisplayName, c.OPDName, c.Year, c.Title, c.Organizer,
		c.Channel, c.ActivityType, c.CompletedAt, c.RequestedJP, c.CertificateNumber,
		medID, c.EvidenceURL, c.Notes,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *JPRepository) GetClaim(ctx context.Context, id string) (jp.ExternalClaim, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_subject, display_name, opd_name, jp_year, title, organizer,
		       channel, activity_type, completed_at, requested_jp, approved_jp,
		       certificate_number, evidence_media_id, evidence_url, notes, status,
		       reviewer_subject, review_note, reviewed_at, ledger_entry_id, created_at, updated_at
		FROM jp_external_claims
		WHERE id = $1
	`, id)
	if err != nil {
		return jp.ExternalClaim{}, err
	}
	defer rows.Close()
	list, err := scanClaimRows(rows)
	if err != nil {
		return jp.ExternalClaim{}, err
	}
	if len(list) == 0 {
		return jp.ExternalClaim{}, jp.ErrNotFound
	}
	return list[0], nil
}

func (r *JPRepository) ListClaimsByUser(ctx context.Context, subject string, year int) ([]jp.ExternalClaim, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_subject, display_name, opd_name, jp_year, title, organizer,
		       channel, activity_type, completed_at, requested_jp, approved_jp,
		       certificate_number, evidence_media_id, evidence_url, notes, status,
		       reviewer_subject, review_note, reviewed_at, ledger_entry_id, created_at, updated_at
		FROM jp_external_claims
		WHERE user_subject = $1 AND jp_year = $2
		ORDER BY created_at DESC
	`, subject, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanClaimRows(rows)
}

func (r *JPRepository) ListAdminClaims(ctx context.Context, status string, year int) ([]jp.ExternalClaim, error) {
	where := []string{"1=1"}
	args := []any{}
	idx := 1
	if status != "" {
		where = append(where, fmt.Sprintf("status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if year > 0 {
		where = append(where, fmt.Sprintf("jp_year = $%d", idx))
		args = append(args, year)
		idx++
	}
	// #nosec G202 -- where clauses contain only static column filters and $N placeholders
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_subject, display_name, opd_name, jp_year, title, organizer,
		       channel, activity_type, completed_at, requested_jp, approved_jp,
		       certificate_number, evidence_media_id, evidence_url, notes, status,
		       reviewer_subject, review_note, reviewed_at, ledger_entry_id, created_at, updated_at
		FROM jp_external_claims
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY CASE WHEN status = 'submitted' THEN 0 ELSE 1 END, created_at DESC
		LIMIT 200
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanClaimRows(rows)
}

func (r *JPRepository) ReviewClaimAndCredit(ctx context.Context, claimID, decision string, approvedJP float64, note, reviewer string, entry *jp.LedgerEntry) (jp.ExternalClaim, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return jp.ExternalClaim{}, err
	}
	defer tx.Rollback() // #nosec G104

	var ledID any
	if decision == "approved" && entry != nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO jp_ledger_entries (
				id, user_subject, jp_year, source_type, source_ref_id, title, organizer,
				channel, raw_jp, credited_jp, cap_note, status, certificate_code,
				evidence_url, completed_at, recorded_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'verified',$12,$13,$14,$15)
			ON CONFLICT (user_subject, source_type, source_ref_id, jp_year) DO NOTHING
		`, entry.ID, entry.UserSubject, entry.Year, entry.SourceType, entry.SourceRefID, entry.Title, entry.Organizer,
			entry.Channel, entry.RawJP, entry.CreditedJP, entry.CapNote, entry.CertificateCode,
			entry.EvidenceURL, entry.CompletedAt, entry.RecordedAt,
		)
		if err != nil {
			return jp.ExternalClaim{}, err
		}
		ledID = entry.ID
	}

	var appJP any
	if decision == "approved" {
		appJP = approvedJP
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE jp_external_claims
		SET status = $2, approved_jp = $3, review_note = $4, reviewer_subject = $5,
		    reviewed_at = NOW(), ledger_entry_id = $6, updated_at = NOW()
		WHERE id = $1 AND status = 'submitted'
	`, claimID, decision, appJP, note, reviewer, ledID)
	if err != nil {
		return jp.ExternalClaim{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return jp.ExternalClaim{}, jp.ErrConflict
	}
	if err := tx.Commit(); err != nil {
		return jp.ExternalClaim{}, err
	}
	return r.GetClaim(ctx, claimID)
}

func (r *JPRepository) FindPortalSyncCandidates(ctx context.Context, subject string, year int, policy jp.Policy) ([]jp.SyncedCandidate, error) {
	loc := time.FixedZone("WIB", 7*3600)
	startWIB := time.Date(year, 1, 1, 0, 0, 0, 0, loc).UTC()
	endWIB := time.Date(year+1, 1, 1, 0, 0, 0, 0, loc).UTC()
	var out []jp.SyncedCandidate

	// 1. Attended Webinars
	if rows, err := r.db.QueryContext(ctx, `
		SELECT w.id, w.title, COALESCE(w.jp_credits, 2.00), COALESCE(w.ends_at, r.updated_at)
		FROM webinar_registrations r
		JOIN webinars w ON w.id = r.webinar_id
		WHERE r.user_id = $1 AND r.status = 'attended'
		  AND COALESCE(w.ends_at, r.updated_at) >= $2 AND COALESCE(w.ends_at, r.updated_at) < $3
	`, subject, startWIB, endWIB); err == nil {
		for rows.Next() {
			var wid int
			var title string
			var credits float64
			var comp time.Time
			if rows.Scan(&wid, &title, &credits, &comp) == nil && credits > 0 {
				out = append(out, jp.SyncedCandidate{
					SourceType:  "webinar",
					SourceRefID: strconv.Itoa(wid),
					Title:       title,
					Organizer:   "Teman Belajar · Webinar & Live",
					Channel:     "nonklasikal",
					RawJP:       credits,
					CompletedAt: comp.UTC(),
				})
			}
		}
		_ = rows.Close()
	}

	// 2. Completed Microlearning (progress_percent >= 100)
	if rows, err := r.db.QueryContext(ctx, `
		SELECT m.id::text, m.title, m.duration_minutes, m.jp_credits, p.updated_at
		FROM microlearning_progress p
		JOIN microlearning_items m ON m.id = p.item_id
		WHERE p.user_subject = $1 AND p.progress_percent >= 100
		  AND p.updated_at >= $2 AND p.updated_at < $3
		ORDER BY p.updated_at ASC
	`, subject, startWIB, endWIB); err == nil {
		for rows.Next() {
			var mid, title string
			var mins int
			var explicitJP sql.NullFloat64
			var comp time.Time
			if rows.Scan(&mid, &title, &mins, &explicitJP, &comp) == nil {
				credits := jp.RoundQuarterJP(mins)
				if explicitJP.Valid && explicitJP.Float64 > 0 {
					credits = explicitJP.Float64
				}
				out = append(out, jp.SyncedCandidate{
					SourceType:  "microlearning",
					SourceRefID: mid,
					Title:       title,
					Organizer:   "Teman Belajar · Pembelajaran Singkat",
					Channel:     "nonklasikal",
					RawJP:       credits,
					CompletedAt: comp.UTC(),
				})
			}
		}
		_ = rows.Close()
	}

	// 3. Published Knowledge Articles authored by user (KMS Contribution)
	if policy.KMSArticleJP > 0 {
		if rows, err := r.db.QueryContext(ctx, `
			SELECT id::text, title, updated_at
			FROM knowledge_articles
			WHERE created_by::text = $1 AND status = 'published'
			  AND updated_at >= $2 AND updated_at < $3
			ORDER BY updated_at ASC
		`, subject, startWIB, endWIB); err == nil {
			for rows.Next() {
				var kid, title string
				var comp time.Time
				if rows.Scan(&kid, &title, &comp) == nil {
					out = append(out, jp.SyncedCandidate{
						SourceType:  "kms_article",
						SourceRefID: kid,
						Title:       "Kontribusi KMS: " + title,
						Organizer:   "Teman Belajar · Pusat Pengetahuan",
						Channel:     "nonklasikal",
						RawJP:       policy.KMSArticleJP,
						CompletedAt: comp.UTC(),
					})
				}
			}
			_ = rows.Close()
		}
	}

	return out, nil
}

func (r *JPRepository) LookupCourseJPCredits(ctx context.Context, moodleCourseID int) (float64, string) {
	var credits float64
	var ch string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(tp.jp_credits, 8.00), COALESCE(tp.jp_channel, 'klasikal')
		FROM training_program_courses tpc
		JOIN training_programs tp ON tp.id = tpc.training_program_id
		WHERE tpc.moodle_course_id = $1
		LIMIT 1
	`, moodleCourseID).Scan(&credits, &ch)
	if err != nil {
		return 8.00, "klasikal"
	}
	return credits, ch
}

func (r *JPRepository) ListRecommendations(ctx context.Context, limit int) ([]jp.Recommendation, error) {
	if limit <= 0 {
		limit = 3
	}
	var recs []jp.Recommendation
	// 1. Active Training Programs
	if rows, err := r.db.QueryContext(ctx, `
		SELECT slug, title, COALESCE(summary,''), COALESCE(jp_credits, 8.00)
		FROM training_programs
		WHERE status = 'published'
		ORDER BY updated_at DESC
		LIMIT 2
	`); err == nil {
		for rows.Next() {
			var slug, title, sum string
			var credits float64
			if rows.Scan(&slug, &title, &sum, &credits) == nil {
				recs = append(recs, jp.Recommendation{
					Kind: "Pelatihan Penuh", Title: title, Summary: sum, JPCredits: credits, Href: "/training-programs/" + slug,
				})
			}
		}
		_ = rows.Close()
	}
	// 2. Upcoming Webinars
	if len(recs) < limit {
		if rows, err := r.db.QueryContext(ctx, `
			SELECT id, title, COALESCE(summary,''), COALESCE(jp_credits, 2.00)
			FROM webinars
			WHERE status IN ('upcoming','live')
			ORDER BY starts_at ASC
			LIMIT 2
		`); err == nil {
			for rows.Next() && len(recs) < limit {
				var id int
				var title, sum string
				var credits float64
				if rows.Scan(&id, &title, &sum, &credits) == nil {
					recs = append(recs, jp.Recommendation{
						Kind: "Webinar & Live", Title: title, Summary: sum, JPCredits: credits, Href: "/webinars/" + strconv.Itoa(id),
					})
				}
			}
			_ = rows.Close()
		}
	}
	// 3. Published Microlearning
	if len(recs) < limit {
		if rows, err := r.db.QueryContext(ctx, `
			SELECT slug, title, COALESCE(summary,''), duration_minutes, jp_credits
			FROM microlearning_items
			WHERE status = 'published'
			ORDER BY updated_at DESC
			LIMIT 2
		`); err == nil {
			for rows.Next() && len(recs) < limit {
				var slug, title, sum string
				var mins int
				var explicit sql.NullFloat64
				if rows.Scan(&slug, &title, &sum, &mins, &explicit) == nil {
					cr := jp.RoundQuarterJP(mins)
					if explicit.Valid && explicit.Float64 > 0 {
						cr = explicit.Float64
					}
					recs = append(recs, jp.Recommendation{
						Kind: "Pembelajaran Singkat", Title: title, Summary: sum, JPCredits: cr, Href: "/microlearning/" + slug,
					})
				}
			}
			_ = rows.Close()
		}
	}
	return recs, nil
}
