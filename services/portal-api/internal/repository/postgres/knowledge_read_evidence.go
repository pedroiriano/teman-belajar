package postgres

import (
	"context"
	"github.com/lib/pq"
)

// KnowledgeReadEvidence reads only requested sources for the authenticated actor.
func (r *EngagementRepository) KnowledgeReadEvidence(ctx context.Context, subject string, ids []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT article_id FROM engagement_knowledge_reads WHERE user_subject=$1 AND article_id=ANY($2)`, subject, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
