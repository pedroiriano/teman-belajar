package postgres

import (
	"context"
	"teman-belajar-api/internal/domain/knowledge"
)

// Search only sources accepted by the existing learning-path publication rule.
func (r *KnowledgeRepository) SearchPublishedArticles(ctx context.Context, query string, page, size int) ([]knowledge.Article, int, error) {
	const predicate = `status='published' AND published_revision_no IS NOT NULL AND (title ILIKE '%' || $1 || '%' OR COALESCE(summary,'') ILIKE '%' || $1 || '%')`
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM knowledge_articles WHERE `+predicate, query).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id,slug,title,summary,status,category_id,published_revision_no,current_revision_no,created_at,created_by,updated_at,updated_by,last_reviewed_at FROM knowledge_articles WHERE `+predicate+` ORDER BY title,id LIMIT $2 OFFSET $3`, query, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items, err := scanKnowledgeArticles(rows)
	return items, total, err
}
