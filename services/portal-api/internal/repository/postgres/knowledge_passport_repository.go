package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"teman-belajar-api/internal/domain/knowledge"
)

type KnowledgePassportRepository struct {
	db *sql.DB
}

func NewKnowledgePassportRepository(db *sql.DB) *KnowledgePassportRepository {
	return &KnowledgePassportRepository{db: db}
}

func (r *KnowledgePassportRepository) UpsertPassport(ctx context.Context, p *knowledge.Passport) error {
	pointsJSON, err := json.Marshal(p.TLDRPoints)
	if err != nil {
		return err
	}
	const query = `
		INSERT INTO knowledge_passports (
			article_id, knowledge_kind, spbe_domain, owner_opd_code, owner_opd_name,
			kip_classification, validity_status, review_cycle_months, review_due_at,
			tldr_summary, tldr_points, last_verified_at, updated_at, updated_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12, $13, $14)
		ON CONFLICT (article_id) DO UPDATE SET
			knowledge_kind = EXCLUDED.knowledge_kind,
			spbe_domain = EXCLUDED.spbe_domain,
			owner_opd_code = EXCLUDED.owner_opd_code,
			owner_opd_name = EXCLUDED.owner_opd_name,
			kip_classification = EXCLUDED.kip_classification,
			validity_status = EXCLUDED.validity_status,
			review_cycle_months = EXCLUDED.review_cycle_months,
			review_due_at = EXCLUDED.review_due_at,
			tldr_summary = EXCLUDED.tldr_summary,
			tldr_points = EXCLUDED.tldr_points,
			last_verified_at = EXCLUDED.last_verified_at,
			updated_at = EXCLUDED.updated_at,
			updated_by = EXCLUDED.updated_by
	`
	_, err = r.db.ExecContext(ctx, query,
		p.ArticleID, p.KnowledgeKind, p.SPBEDomain, p.OwnerOPDCode, p.OwnerOPDName,
		p.KIPClassification, p.ValidityStatus, p.ReviewCycleMonths, p.ReviewDueAt,
		p.TLDRSummary, string(pointsJSON), p.LastVerifiedAt, p.UpdatedAt, p.UpdatedBy,
	)
	return err
}

func (r *KnowledgePassportRepository) GetPassport(ctx context.Context, articleID string) (*knowledge.Passport, error) {
	const query = `
		SELECT article_id, knowledge_kind, spbe_domain, owner_opd_code, owner_opd_name,
		       kip_classification, validity_status, review_cycle_months, review_due_at,
		       tldr_summary, tldr_points, last_verified_at, updated_at, updated_by
		FROM knowledge_passports
		WHERE article_id = $1
	`
	var p knowledge.Passport
	var pointsRaw []byte
	err := r.db.QueryRowContext(ctx, query, articleID).Scan(
		&p.ArticleID, &p.KnowledgeKind, &p.SPBEDomain, &p.OwnerOPDCode, &p.OwnerOPDName,
		&p.KIPClassification, &p.ValidityStatus, &p.ReviewCycleMonths, &p.ReviewDueAt,
		&p.TLDRSummary, &pointsRaw, &p.LastVerifiedAt, &p.UpdatedAt, &p.UpdatedBy,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if len(pointsRaw) > 0 {
		_ = json.Unmarshal(pointsRaw, &p.TLDRPoints)
	}
	if p.TLDRPoints == nil {
		p.TLDRPoints = []string{}
	}
	return &p, nil
}

func (r *KnowledgePassportRepository) ListPassportsByArticleIDs(ctx context.Context, articleIDs []string) (map[string]*knowledge.Passport, error) {
	result := make(map[string]*knowledge.Passport, len(articleIDs))
	if len(articleIDs) == 0 {
		return result, nil
	}
	placeholders := make([]string, len(articleIDs))
	args := make([]any, len(articleIDs))
	for i, id := range articleIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	// #nosec G201 -- placeholders are strictly generated $1..$N parameter markers
	query := fmt.Sprintf(`
		SELECT article_id, knowledge_kind, spbe_domain, owner_opd_code, owner_opd_name,
		       kip_classification, validity_status, review_cycle_months, review_due_at,
		       tldr_summary, tldr_points, last_verified_at, updated_at, updated_by
		FROM knowledge_passports
		WHERE article_id IN (%s)
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p knowledge.Passport
		var pointsRaw []byte
		if err := rows.Scan(
			&p.ArticleID, &p.KnowledgeKind, &p.SPBEDomain, &p.OwnerOPDCode, &p.OwnerOPDName,
			&p.KIPClassification, &p.ValidityStatus, &p.ReviewCycleMonths, &p.ReviewDueAt,
			&p.TLDRSummary, &pointsRaw, &p.LastVerifiedAt, &p.UpdatedAt, &p.UpdatedBy,
		); err != nil {
			return nil, err
		}
		if len(pointsRaw) > 0 {
			_ = json.Unmarshal(pointsRaw, &p.TLDRPoints)
		}
		if p.TLDRPoints == nil {
			p.TLDRPoints = []string{}
		}
		cp := p
		result[p.ArticleID] = &cp
	}
	return result, rows.Err()
}

func (r *KnowledgePassportRepository) RecordComplianceCheck(ctx context.Context, entry *knowledge.ComplianceCheckLog) error {
	findingsJSON, err := knowledge.MarshalFindingsJSON(entry.Findings)
	if err != nil {
		return err
	}
	const query = `
		INSERT INTO prepublish_compliance_checks (
			id, entity_type, entity_id, revision_no, kip_classification,
			findings_count, blocking_count, findings_summary_json, decision, actor_user_id, checked_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10, $11)
	`
	_, err = r.db.ExecContext(ctx, query,
		entry.ID, entry.EntityType, entry.EntityID, entry.RevisionNo, entry.KIPClassification,
		entry.FindingsCount, entry.BlockingCount, string(findingsJSON), entry.Decision, entry.ActorUserID, entry.CheckedAt,
	)
	return err
}

func (r *KnowledgePassportRepository) ListComplianceChecks(ctx context.Context, entityType, entityID string, limit int) ([]knowledge.ComplianceCheckLog, error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	const query = `
		SELECT id, entity_type, entity_id, revision_no, kip_classification,
		       findings_count, blocking_count, findings_summary_json, decision, actor_user_id, checked_at
		FROM prepublish_compliance_checks
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY checked_at DESC
		LIMIT $3
	`
	rows, err := r.db.QueryContext(ctx, query, entityType, entityID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]knowledge.ComplianceCheckLog, 0)
	for rows.Next() {
		var entry knowledge.ComplianceCheckLog
		var findingsRaw []byte
		if err := rows.Scan(
			&entry.ID, &entry.EntityType, &entry.EntityID, &entry.RevisionNo, &entry.KIPClassification,
			&entry.FindingsCount, &entry.BlockingCount, &findingsRaw, &entry.Decision, &entry.ActorUserID, &entry.CheckedAt,
		); err != nil {
			return nil, err
		}
		if len(findingsRaw) > 0 {
			_ = json.Unmarshal(findingsRaw, &entry.Findings)
		}
		if entry.Findings == nil {
			entry.Findings = []knowledge.ShieldFinding{}
		}
		logs = append(logs, entry)
	}
	return logs, rows.Err()
}
