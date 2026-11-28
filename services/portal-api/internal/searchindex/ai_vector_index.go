package searchindex

import (
	"context"
	"log"
	"time"

	"teman-belajar-api/internal/domain/assistant"
	domainsearch "teman-belajar-api/internal/domain/search"
)

// CompositeVectorIndex wraps a primary search index (Meilisearch) and asynchronously
// maintains semantic chunks & embeddings in ai-db (pgvector) without ever blocking
// or failing the primary search index when Ollama is offline or warming up.
type CompositeVectorIndex struct {
	primary    Index
	vectors    *assistant.PGVectorStore
	ollama     *assistant.OllamaClient
	embedModel string
}

func NewCompositeVectorIndex(primary Index, vectors *assistant.PGVectorStore, ollama *assistant.OllamaClient, embedModel string) *CompositeVectorIndex {
	return &CompositeVectorIndex{
		primary:    primary,
		vectors:    vectors,
		ollama:     ollama,
		embedModel: embedModel,
	}
}

func (c *CompositeVectorIndex) Configure(ctx context.Context) error {
	if err := c.primary.Configure(ctx); err != nil {
		return err
	}
	if c.vectors != nil {
		if err := c.vectors.EnsureSchema(ctx); err != nil {
			log.Printf("ai-db vector schema warning (non-fatal to Meilisearch): %v", err)
		}
	}
	return nil
}

func (c *CompositeVectorIndex) ReplaceSource(ctx context.Context, sourceType string, documents []domainsearch.IndexDocument) error {
	if err := c.primary.ReplaceSource(ctx, sourceType, documents); err != nil {
		return err
	}
	if c.vectors == nil {
		return nil
	}

	vCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var allChunks []assistant.Chunk
	for _, doc := range documents {
		allChunks = append(allChunks, assistant.BuildChunks(doc.DocumentID, sourceType, doc.Title, doc.Summary, doc.BodyText, doc.URL, doc.Tags)...)
	}

	var embedFn func(context.Context, []string) ([][]float32, error)
	if c.ollama != nil && c.embedModel != "" {
		mh := c.ollama.InspectModels(vCtx, "", c.embedModel)
		if mh.EmbedModelReady {
			embedFn = func(eCtx context.Context, texts []string) ([][]float32, error) {
				return c.ollama.Embed(eCtx, c.embedModel, texts)
			}
		}
	}

	if _, err := c.vectors.UpsertSourceChunks(vCtx, sourceType, allChunks, c.embedModel, embedFn); err != nil {
		log.Printf("ai-db vector sync source=%s warning=%v", sourceType, err)
	}
	return nil
}
