CREATE TABLE engagement_knowledge_reads (
    user_subject VARCHAR(255) NOT NULL,
    article_id VARCHAR(255) NOT NULL,
    first_read_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_subject, article_id)
);

-- Only retained, server-validated historical views with an existing source.
-- Never reconstruct evidence already removed by the recent-view retention cap.
INSERT INTO engagement_knowledge_reads(user_subject, article_id, first_read_at)
SELECT v.user_subject, v.target_id, v.first_viewed_at
FROM engagement_recent_views v
JOIN knowledge_articles a ON a.id::text = v.target_id
WHERE v.target_type = 'knowledge'
ON CONFLICT DO NOTHING;
