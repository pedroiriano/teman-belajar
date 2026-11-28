package assistant

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

type VectorStoreStats struct {
	TotalChunks    int `json:"total_chunks"`
	EmbeddedChunks int `json:"embedded_chunks"`
	TotalDocuments int `json:"total_documents"`
}

type VectorStore interface {
	EnsureSchema(ctx context.Context) error
	UpsertSourceChunks(ctx context.Context, sourceType string, chunks []Chunk, embedModel string, embedFn func(context.Context, []string) ([][]float32, error)) (int, error)
	SearchChunks(ctx context.Context, queryVec []float32, queryText string, limit int) ([]RetrievedChunk, error)
	Stats(ctx context.Context) (VectorStoreStats, error)
	SourceStats(ctx context.Context) ([]SourceBreakdown, error)
}

type PGVectorStore struct {
	db *sql.DB
}

func NewPGVectorStore(db *sql.DB) *PGVectorStore {
	return &PGVectorStore{db: db}
}

func (s *PGVectorStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.db == nil {
		return nil
	}
	ddl := []string{
		`CREATE EXTENSION IF NOT EXISTS vector`,
		`CREATE TABLE IF NOT EXISTS ai_document_chunks (
			chunk_id TEXT PRIMARY KEY,
			document_id TEXT NOT NULL,
			source_type TEXT NOT NULL,
			title TEXT NOT NULL,
			url TEXT NOT NULL,
			chunk_index INT NOT NULL,
			chunk_text TEXT NOT NULL,
			content_hash TEXT NOT NULL,
			embedding vector(1024),
			embed_model TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_chunks_source_doc ON ai_document_chunks (source_type, document_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_chunks_fts ON ai_document_chunks USING GIN (to_tsvector('simple', title || ' ' || chunk_text))`,
		`CREATE INDEX IF NOT EXISTS idx_ai_chunks_hnsw ON ai_document_chunks USING hnsw (embedding vector_cosine_ops)`,
	}
	for _, stmt := range ddl {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("ensure ai_db pgvector schema: %w", err)
		}
	}
	return nil
}

func formatVectorLiteral(vec []float32) string {
	var b strings.Builder
	b.Grow(len(vec)*10 + 2)
	b.WriteByte('[')
	for i, v := range vec {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(v), 'f', 6, 32))
	}
	b.WriteByte(']')
	return b.String()
}

func (s *PGVectorStore) UpsertSourceChunks(ctx context.Context, sourceType string, chunks []Chunk, embedModel string, embedFn func(context.Context, []string) ([][]float32, error)) (int, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	type existingMeta struct {
		hash        string
		hasModelVec bool
	}
	existing := make(map[string]existingMeta)
	rows, err := s.db.QueryContext(ctx, `SELECT chunk_id, content_hash, (embedding IS NOT NULL AND embed_model = $2) FROM ai_document_chunks WHERE source_type = $1`, sourceType, embedModel)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var id, hash string
		var hasVec bool
		if err := rows.Scan(&id, &hash, &hasVec); err != nil {
			_ = rows.Close()
			return 0, err
		}
		existing[id] = existingMeta{hash: hash, hasModelVec: hasVec}
	}
	_ = rows.Close()

	keep := make(map[string]struct{}, len(chunks))
	var needEmbed []Chunk
	for _, ch := range chunks {
		keep[ch.ChunkID] = struct{}{}
		ex, ok := existing[ch.ChunkID]
		if !ok || ex.hash != ch.ContentHash {
			if _, err := s.db.ExecContext(ctx, `
				INSERT INTO ai_document_chunks (chunk_id, document_id, source_type, title, url, chunk_index, chunk_text, content_hash, embedding, embed_model, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, '', NOW())
				ON CONFLICT (chunk_id) DO UPDATE SET
					document_id = EXCLUDED.document_id,
					title = EXCLUDED.title,
					url = EXCLUDED.url,
					chunk_index = EXCLUDED.chunk_index,
					chunk_text = EXCLUDED.chunk_text,
					content_hash = EXCLUDED.content_hash,
					embedding = CASE WHEN ai_document_chunks.content_hash = EXCLUDED.content_hash THEN ai_document_chunks.embedding ELSE NULL END,
					embed_model = CASE WHEN ai_document_chunks.content_hash = EXCLUDED.content_hash THEN ai_document_chunks.embed_model ELSE '' END,
					updated_at = NOW()
			`, ch.ChunkID, ch.DocumentID, ch.SourceType, ch.Title, ch.URL, ch.ChunkIndex, ch.ChunkText, ch.ContentHash); err != nil {
				return 0, err
			}
			needEmbed = append(needEmbed, ch)
		} else if !ex.hasModelVec {
			needEmbed = append(needEmbed, ch)
		}
	}

	// Remove chunks from unpublished/deleted documents in this sourceType
	for oldID := range existing {
		if _, ok := keep[oldID]; !ok {
			_, _ = s.db.ExecContext(ctx, `DELETE FROM ai_document_chunks WHERE chunk_id = $1`, oldID)
		}
	}

	embeddedNow := 0
	if embedFn != nil && embedModel != "" && len(needEmbed) > 0 {
		// Cap per source per sync cycle so CPU-only Ollama remains responsive
		if len(needEmbed) > 16 {
			needEmbed = needEmbed[:16]
		}
		texts := make([]string, len(needEmbed))
		for i, ch := range needEmbed {
			texts[i] = ch.ChunkText
		}
		vecs, embErr := embedFn(ctx, texts)
		if embErr == nil && len(vecs) == len(needEmbed) {
			for i, ch := range needEmbed {
				if len(vecs[i]) != VectorDimension {
					continue
				}
				lit := formatVectorLiteral(vecs[i])
				if _, uErr := s.db.ExecContext(ctx, `UPDATE ai_document_chunks SET embedding = $1::vector, embed_model = $2, updated_at = NOW() WHERE chunk_id = $3`, lit, embedModel, ch.ChunkID); uErr == nil {
					embeddedNow++
				}
			}
		}
	}
	return embeddedNow, nil
}

func (s *PGVectorStore) SearchChunks(ctx context.Context, queryVec []float32, queryText string, limit int) ([]RetrievedChunk, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	if limit <= 0 || limit > 12 {
		limit = 6
	}
	seen := make(map[string]struct{})
	var out []RetrievedChunk

	if len(queryVec) == VectorDimension {
		lit := formatVectorLiteral(queryVec)
		rows, err := s.db.QueryContext(ctx, `
			SELECT chunk_id, document_id, source_type, title, url, chunk_text, 1 - (embedding <=> $1::vector) AS score
			FROM ai_document_chunks
			WHERE embedding IS NOT NULL
			ORDER BY embedding <=> $1::vector
			LIMIT $2
		`, lit, limit)
		if err == nil {
			for rows.Next() {
				var item RetrievedChunk
				if scanErr := rows.Scan(&item.ChunkID, &item.DocumentID, &item.SourceType, &item.Title, &item.URL, &item.ChunkText, &item.Score); scanErr == nil && item.Score >= 0.25 {
					seen[item.ChunkID] = struct{}{}
					out = append(out, item)
				}
			}
			_ = rows.Close()
		}
	}

	cleaned := strings.TrimSpace(queryText)
	if len(out) < limit && cleaned != "" {
		rem := limit - len(out)
		rows, err := s.db.QueryContext(ctx, `
			SELECT chunk_id, document_id, source_type, title, url, chunk_text,
			       ts_rank_cd(to_tsvector('simple', title || ' ' || chunk_text), plainto_tsquery('simple', $1)) AS score
			FROM ai_document_chunks
			WHERE to_tsvector('simple', title || ' ' || chunk_text) @@ plainto_tsquery('simple', $1)
			ORDER BY score DESC
			LIMIT $2
		`, cleaned, rem+3)
		if err == nil {
			for rows.Next() {
				var item RetrievedChunk
				if scanErr := rows.Scan(&item.ChunkID, &item.DocumentID, &item.SourceType, &item.Title, &item.URL, &item.ChunkText, &item.Score); scanErr == nil {
					if _, dup := seen[item.ChunkID]; !dup {
						seen[item.ChunkID] = struct{}{}
						out = append(out, item)
						if len(out) >= limit {
							break
						}
					}
				}
			}
			_ = rows.Close()
		}
	}
	return out, nil
}

func (s *PGVectorStore) Stats(ctx context.Context) (VectorStoreStats, error) {
	if s == nil || s.db == nil {
		return VectorStoreStats{}, nil
	}
	var st VectorStoreStats
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE embedding IS NOT NULL), COUNT(DISTINCT document_id)
		FROM ai_document_chunks
	`).Scan(&st.TotalChunks, &st.EmbeddedChunks, &st.TotalDocuments)
	return st, err
}

func (s *PGVectorStore) SourceStats(ctx context.Context) ([]SourceBreakdown, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT source_type, COUNT(*), COUNT(*) FILTER (WHERE embedding IS NOT NULL), COUNT(DISTINCT document_id)
		FROM ai_document_chunks
		GROUP BY source_type
		ORDER BY source_type ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceBreakdown
	for rows.Next() {
		var sb SourceBreakdown
		if err := rows.Scan(&sb.SourceType, &sb.ChunkCount, &sb.EmbeddedCount, &sb.DocCount); err != nil {
			return nil, err
		}
		out = append(out, sb)
	}
	return out, rows.Err()
}
