package searchindex

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"

	domainsearch "teman-belajar-api/internal/domain/search"
)

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type NewsSource struct{ db queryer }
type KnowledgeSource struct{ db queryer }
type AnnouncementSource struct{ db queryer }
type FAQSource struct{ db queryer }
type MicrolearningSource struct{ db queryer }
type TrainingProgramSource struct{ db queryer }
type LearningPathSource struct{ db queryer }
type LearningJourneySource struct{ db queryer }
type WebinarSource struct{ db queryer }
type MediaCollectionSource struct{ db queryer }
type CommunitySource struct{ db queryer }

func NewNewsSource(db queryer) *NewsSource                       { return &NewsSource{db: db} }
func NewKnowledgeSource(db queryer) *KnowledgeSource             { return &KnowledgeSource{db: db} }
func NewAnnouncementSource(db queryer) *AnnouncementSource       { return &AnnouncementSource{db: db} }
func NewFAQSource(db queryer) *FAQSource                         { return &FAQSource{db: db} }
func NewMicrolearningSource(db queryer) *MicrolearningSource     { return &MicrolearningSource{db: db} }
func NewTrainingProgramSource(db queryer) *TrainingProgramSource { return &TrainingProgramSource{db: db} }
func NewLearningPathSource(db queryer) *LearningPathSource       { return &LearningPathSource{db: db} }
func NewLearningJourneySource(db queryer) *LearningJourneySource { return &LearningJourneySource{db: db} }
func NewWebinarSource(db queryer) *WebinarSource                 { return &WebinarSource{db: db} }
func NewMediaCollectionSource(db queryer) *MediaCollectionSource { return &MediaCollectionSource{db: db} }
func NewCommunitySource(db queryer) *CommunitySource             { return &CommunitySource{db: db} }

func (*NewsSource) Type() string            { return string(domainsearch.ContentTypeNews) }
func (*KnowledgeSource) Type() string       { return string(domainsearch.ContentTypeKnowledge) }
func (*AnnouncementSource) Type() string    { return string(domainsearch.ContentTypeAnnouncement) }
func (*FAQSource) Type() string             { return string(domainsearch.ContentTypeFAQ) }
func (*MicrolearningSource) Type() string   { return string(domainsearch.ContentTypeMicrolearning) }
func (*TrainingProgramSource) Type() string { return string(domainsearch.ContentTypeTrainingProgram) }
func (*LearningPathSource) Type() string    { return string(domainsearch.ContentTypeLearningPath) }
func (*LearningJourneySource) Type() string { return string(domainsearch.ContentTypeLearningJourney) }
func (*WebinarSource) Type() string         { return string(domainsearch.ContentTypeWebinar) }
func (*MediaCollectionSource) Type() string { return string(domainsearch.ContentTypeMediaCollection) }
func (*CommunitySource) Type() string       { return string(domainsearch.ContentTypeCommunity) }

func (s *MicrolearningSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id::text,title,summary,body,slug,format,duration_minutes,published_at,updated_at FROM microlearning_items WHERE status='published' AND published_at IS NOT NULL AND published_at<=NOW() AND indexable ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("fetch published microlearning: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, title, summary, body, slug, format string
		var duration int
		var publishedAt, updatedAt time.Time
		if err := rows.Scan(&id, &title, &summary, &body, &slug, &format, &duration, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published microlearning: %w", err)
		}
		documents = append(documents, domainsearch.IndexDocument{DocumentID: "microlearning_" + id, SourceType: s.Type(), SourceID: id, Title: plainText(title), Summary: plainText(summary), BodyText: plainText(body), Tags: []string{format, fmt.Sprintf("%d menit", duration)}, URL: "/microlearning/" + slug, PublishedAt: &publishedAt, UpdatedAt: updatedAt})
	}
	return documents, rows.Err()
}

func (s *NewsSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT n.id::text, n.title, COALESCE(n.excerpt, ''), n.body, n.slug,
		       COALESCE(c.id::text, ''), COALESCE(c.name, ''),
		       COALESCE(tag_data.tags, ARRAY[]::text[]), n.published_at, n.updated_at
		FROM news n
		LEFT JOIN categories c ON c.id = n.category_id AND c.status='active'
		LEFT JOIN seo_profiles seo ON seo.content_type='news' AND seo.content_id=n.id
		LEFT JOIN LATERAL (
			SELECT ARRAY_AGG(t.name ORDER BY t.name) tags FROM content_tags ct JOIN tags t ON t.id=ct.tag_id
			WHERE ct.content_type='news' AND ct.content_id=n.id AND t.status='active'
		) tag_data ON true
		WHERE n.status = 'published'
		  AND n.published_at IS NOT NULL
		  AND n.published_at <= NOW()
		  AND COALESCE(seo.indexable, true)
		ORDER BY n.id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published news: %w", err)
	}
	defer rows.Close()

	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, title, summary, body, slug, categoryID, categoryName string
		var tags pq.StringArray
		var publishedAt time.Time
		var updatedAt time.Time
		if err := rows.Scan(&id, &title, &summary, &body, &slug, &categoryID, &categoryName, &tags, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published news: %w", err)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "news_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(body),
			CategoryID: categoryID, CategoryName: categoryName, Tags: []string(tags), URL: "/news/" + slug,
			PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *KnowledgeSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT a.id::text, a.title, COALESCE(a.summary, ''), r.body, a.slug,
		       COALESCE(c.id::text, ''), COALESCE(c.name, ''),
		       COALESCE(h.path, ARRAY[]::text[]), COALESCE(tag_data.tags, ARRAY[]::text[]), r.created_at, a.updated_at
		FROM knowledge_articles a
		JOIN knowledge_revisions r
		  ON r.article_id = a.id AND r.revision_no = a.published_revision_no
		LEFT JOIN categories c ON c.id = a.category_id AND c.status='active'
		LEFT JOIN seo_profiles seo ON seo.content_type='knowledge' AND seo.content_id=a.id
		LEFT JOIN LATERAL (
			SELECT ARRAY_AGG(t.name ORDER BY t.name) tags FROM content_tags ct JOIN tags t ON t.id=ct.tag_id
			WHERE ct.content_type='knowledge' AND ct.content_id=a.id AND t.status='active'
		) tag_data ON true
		LEFT JOIN LATERAL (
			WITH RECURSIVE ancestors AS (
				SELECT n.id,n.parent_id,n.title,n.status,1 depth
				FROM knowledge_article_nodes an JOIN knowledge_nodes n ON n.id=an.node_id
				WHERE an.article_id=a.id
				UNION ALL
				SELECT n.id,n.parent_id,n.title,n.status,x.depth+1
				FROM knowledge_nodes n JOIN ancestors x ON n.id=x.parent_id WHERE x.depth<8
			)
			SELECT ARRAY_AGG(title ORDER BY depth DESC) path,
			       BOOL_AND(status='active') all_active FROM ancestors
		) h ON true
		WHERE a.published_revision_no IS NOT NULL AND COALESCE(h.all_active, true) AND COALESCE(seo.indexable, true)
		ORDER BY a.id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published knowledge revisions: %w", err)
	}
	defer rows.Close()

	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, title, summary, body, slug, categoryID, categoryName string
		var hierarchyPath, tags pq.StringArray
		var publishedAt time.Time
		var updatedAt time.Time
		if err := rows.Scan(&id, &title, &summary, &body, &slug, &categoryID, &categoryName, &hierarchyPath, &tags, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published knowledge revision: %w", err)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "knowledge_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(body),
			CategoryID: categoryID, CategoryName: categoryName, HierarchyPath: []string(hierarchyPath), Tags: []string(tags), URL: "/knowledge/" + slug,
			PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *AnnouncementSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT a.id::text,a.title,a.body,a.slug,COALESCE(c.id::text,''),COALESCE(c.name,''),
		       COALESCE(tag_data.tags,ARRAY[]::text[]),a.published_at,a.updated_at
		FROM announcements a
		LEFT JOIN categories c ON c.id=a.category_id AND c.status='active'
		LEFT JOIN seo_profiles seo ON seo.content_type='announcement' AND seo.content_id=a.id
		LEFT JOIN LATERAL (
			SELECT ARRAY_AGG(t.name ORDER BY t.name) tags FROM content_tags ct JOIN tags t ON t.id=ct.tag_id
			WHERE ct.content_type='announcement' AND ct.content_id=a.id AND t.status='active'
		) tag_data ON true
		WHERE a.status = 'published'
		  AND a.published_at IS NOT NULL
		  AND a.published_at <= NOW()
		  AND (a.start_at IS NULL OR a.start_at <= NOW())
		  AND (a.end_at IS NULL OR a.end_at > NOW())
		  AND COALESCE(seo.indexable,true)
		ORDER BY a.id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch active announcements: %w", err)
	}
	defer rows.Close()

	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, title, body, slug, categoryID, categoryName string
		var tags pq.StringArray
		var publishedAt time.Time
		var updatedAt time.Time
		if err := rows.Scan(&id, &title, &body, &slug, &categoryID, &categoryName, &tags, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan active announcement: %w", err)
		}
		summary := plainText(body)
		if len([]rune(summary)) > 300 {
			summary = string([]rune(summary)[:300])
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "announcement_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: summary, BodyText: plainText(body), CategoryID: categoryID, CategoryName: categoryName, Tags: []string(tags),
			URL: "/announcements/" + slug, PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *FAQSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT i.id::text, i.question, i.answer, i.slug,
		       c.id::text, c.name, i.published_at, i.updated_at
		FROM faq_items i
		JOIN faq_categories c ON c.id=i.category_id AND c.status='active'
		WHERE i.status='published'
		  AND i.published_at IS NOT NULL
		  AND i.published_at <= NOW()
		  AND i.indexable
		ORDER BY c.sort_order, i.sort_order, i.question`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published FAQs: %w", err)
	}
	defer rows.Close()

	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, question, answer, slug, categoryID, categoryName string
		var publishedAt, updatedAt time.Time
		if err := rows.Scan(&id, &question, &answer, &slug, &categoryID, &categoryName, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published FAQ: %w", err)
		}
		summary := plainText(answer)
		if len([]rune(summary)) > 300 {
			summary = string([]rune(summary)[:300])
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "faq_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(question), Summary: summary, BodyText: plainText(answer),
			CategoryID: categoryID, CategoryName: categoryName, Tags: []string{},
			URL: "/help#" + slug, PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *TrainingProgramSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT id::text, slug, title, COALESCE(summary, ''), COALESCE(description, ''),
		       COALESCE(category, ''), COALESCE(level, ''),
		       COALESCE(academy_name, ''), COALESCE(organizer_name, ''), COALESCE(location_name, ''), COALESCE(delivery_mode, 'online'), COALESCE(program_year, 2026),
		       COALESCE(tags, ARRAY[]::text[]),
		       published_at, updated_at
		FROM training_programs
		WHERE status = 'published' AND published_at IS NOT NULL AND published_at <= NOW()
		ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published training programs: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, slug, title, summary, desc, category, level, academy, organizer, location, deliveryMode string
		var programYear int
		var tags pq.StringArray
		var publishedAt, updatedAt time.Time
		if err := rows.Scan(&id, &slug, &title, &summary, &desc, &category, &level, &academy, &organizer, &location, &deliveryMode, &programYear, &tags, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published training program: %w", err)
		}
		tagList := append([]string{}, []string(tags)...)
		for _, extra := range []string{level, academy, organizer, location, deliveryMode, fmt.Sprintf("%d", programYear)} {
			if extra != "" {
				tagList = append(tagList, extra)
			}
		}
		var hierarchy []string
		if academy != "" {
			hierarchy = append(hierarchy, academy)
		}
		if organizer != "" {
			hierarchy = append(hierarchy, organizer)
		}
		bodyParts := plainText(desc)
		if academy != "" || organizer != "" {
			bodyParts = fmt.Sprintf("Akademi: %s. Penyelenggara: %s. Lokasi: %s. %s", academy, organizer, location, bodyParts)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "training_program_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: bodyParts,
			CategoryName: category, HierarchyPath: hierarchy, Tags: tagList, URL: "/training-programs/" + slug,
			PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *LearningJourneySource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT id::text, slug, title, COALESCE(summary, ''), COALESCE(description, ''), COALESCE(academy_name, ''),
		       published_at, updated_at
		FROM learning_journeys
		WHERE status = 'published' AND published_at IS NOT NULL AND published_at <= NOW()
		ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published learning journeys: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, slug, title, summary, desc, academy string
		var publishedAt sql.NullTime
		var updatedAt time.Time
		if err := rows.Scan(&id, &slug, &title, &summary, &desc, &academy, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published learning journey: %w", err)
		}
		pub := updatedAt
		if publishedAt.Valid {
			pub = publishedAt.Time
		}
		tags := []string{"learning-journey", "jalur-berjenjang"}
		var hierarchy []string
		if academy != "" {
			tags = append(tags, academy)
			hierarchy = append(hierarchy, academy)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "learning_journey_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(desc),
			CategoryName: academy, HierarchyPath: hierarchy, Tags: tags, URL: "/learning-journeys/" + slug,
			PublishedAt: &pub, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *LearningPathSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT p.id::text, p.slug, v.title, COALESCE(v.summary, ''), COALESCE(v.description, ''),
		       v.published_at, v.updated_at
		FROM learning_paths p
		JOIN learning_path_versions v ON v.path_id = p.id AND v.version_number = p.published_version_number
		WHERE p.archived_at IS NULL AND p.published_version_number IS NOT NULL AND v.status = 'published'
		ORDER BY p.id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published learning paths: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, slug, title, summary, desc string
		var publishedAt sql.NullTime
		var updatedAt time.Time
		if err := rows.Scan(&id, &slug, &title, &summary, &desc, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published learning path: %w", err)
		}
		pub := updatedAt
		if publishedAt.Valid {
			pub = publishedAt.Time
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "learning_path_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(desc),
			Tags: []string{"jalur-belajar"}, URL: "/learning-paths/" + slug,
			PublishedAt: &pub, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *WebinarSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT id::text, title, COALESCE(summary, ''), COALESCE(description, ''),
		       COALESCE(speaker, ''), starts_at, updated_at
		FROM webinars
		WHERE status <> 'cancelled'
		ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch webinars: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, title, summary, desc, speaker string
		var startsAt, updatedAt time.Time
		if err := rows.Scan(&id, &title, &summary, &desc, &speaker, &startsAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan webinar: %w", err)
		}
		tags := []string{"webinar"}
		if speaker != "" {
			tags = append(tags, plainText(speaker))
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "webinar_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(desc),
			Tags: tags, URL: "/webinars/" + id,
			PublishedAt: &startsAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *MediaCollectionSource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT id::text, slug, title, COALESCE(summary, ''), COALESCE(kind, ''),
		       published_at, updated_at
		FROM media_collections
		WHERE status = 'published' AND published_at IS NOT NULL AND published_at <= NOW() AND indexable
		ORDER BY id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch published media collections: %w", err)
	}
	defer rows.Close()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, slug, title, summary, kind string
		var publishedAt, updatedAt time.Time
		if err := rows.Scan(&id, &slug, &title, &summary, &kind, &publishedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan published media collection: %w", err)
		}
		tags := []string{"galeri"}
		if kind != "" {
			tags = append(tags, kind)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "media_collection_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(summary), BodyText: plainText(summary),
			Tags: tags, URL: "/media-gallery/" + slug,
			PublishedAt: &publishedAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}

func (s *CommunitySource) Fetch(ctx context.Context) ([]domainsearch.IndexDocument, error) {
	const query = `
		SELECT t.id::text, t.slug, t.title, t.body, t.category,
		       COALESCE((
		           SELECT string_agg('Jawaban Terverifikasi (' || r.author_name || '): ' || r.body, E'\n\n' ORDER BY r.helpful_count DESC, r.created_at ASC)
		           FROM community_replies r
		           WHERE r.topic_id = t.id AND r.status = 'published' AND r.is_verified_answer = true
		       ), ''),
		       t.created_at, t.updated_at
		FROM community_topics t
		WHERE t.status IN ('published', 'pinned', 'locked')
		ORDER BY t.id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetch public community topics: %w", err)
	}
	defer func() { _ = rows.Close() }()
	documents := make([]domainsearch.IndexDocument, 0)
	for rows.Next() {
		var id, slug, title, body, category, verifiedReplies string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &slug, &title, &body, &category, &verifiedReplies, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan community topic: %w", err)
		}
		combined := plainText(body)
		if verifiedReplies != "" {
			combined += "\n\n" + plainText(verifiedReplies)
		}
		tags := []string{"komunitas"}
		if category != "" {
			tags = append(tags, category)
		}
		documents = append(documents, domainsearch.IndexDocument{
			DocumentID: "community_" + id, SourceType: s.Type(), SourceID: id,
			Title: plainText(title), Summary: plainText(body), BodyText: combined,
			Tags: tags, URL: "/community/" + slug,
			PublishedAt: &createdAt, UpdatedAt: updatedAt,
		})
	}
	return documents, rows.Err()
}
