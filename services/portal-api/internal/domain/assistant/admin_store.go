package assistant

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("data pengetahuan AI tidak ditemukan")
)

type Settings struct {
	Enabled            bool      `json:"enabled"`
	AssistantName      string    `json:"assistant_name"`
	GreetingMessage    string    `json:"greeting_message"`
	SystemInstructions string    `json:"system_instructions"`
	ChatModel          string    `json:"chat_model"`
	EmbedModel         string    `json:"embed_model"`
	Temperature        float64   `json:"temperature"`
	MaxTokens          int       `json:"max_tokens"`
	RateLimitPerMin    int       `json:"rate_limit_per_min"`
	UpdatedBy          string    `json:"updated_by,omitempty"`
	UpdatedAt          time.Time `json:"updated_at,omitempty"`
}

type CustomKnowledgeItem struct {
	ID              string    `json:"id"`
	Topic           string    `json:"topic"`
	TriggerKeywords string    `json:"trigger_keywords"`
	Content         string    `json:"content"`
	ReferenceURL    string    `json:"reference_url"`
	Priority        int       `json:"priority"`
	IsActive        bool      `json:"is_active"`
	CreatedBy       string    `json:"created_by,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

type SourceBreakdown struct {
	SourceType    string `json:"source_type"`
	ChunkCount    int    `json:"chunk_count"`
	EmbeddedCount int    `json:"embedded_count"`
	DocCount      int    `json:"doc_count"`
}

type PullJobStatus struct {
	Model     string `json:"model,omitempty"`
	State     string `json:"state"`
	Message   string `json:"message,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type AdminOverview struct {
	Status          AssistantStatus       `json:"status"`
	Settings        Settings              `json:"settings"`
	EnvChatModel    string                `json:"env_chat_model"`
	EnvEmbedModel   string                `json:"env_embed_model"`
	SourceBreakdown []SourceBreakdown     `json:"source_breakdown"`
	CustomKnowledge []CustomKnowledgeItem `json:"custom_knowledge"`
	PullStatus      PullJobStatus         `json:"pull_status"`
}

type PlaygroundResult struct {
	Question       string       `json:"question"`
	Response       ChatResponse `json:"response"`
	ContextPreview string       `json:"context_preview"`
	MatchedCustom  int          `json:"matched_custom"`
	MatchedTrain   int          `json:"matched_trainings"`
	MatchedChunks  int          `json:"matched_chunks"`
}

type AdminRepository interface {
	GetSettings(ctx context.Context) (*Settings, error)
	SaveSettings(ctx context.Context, s Settings, actor string) (Settings, error)
	ListCustomKnowledge(ctx context.Context, activeOnly bool) ([]CustomKnowledgeItem, error)
	CreateCustomKnowledge(ctx context.Context, item CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error)
	UpdateCustomKnowledge(ctx context.Context, id string, item CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error)
	DeleteCustomKnowledge(ctx context.Context, id string) error
}

type PostgresAdminRepository struct {
	db *sql.DB
}

func NewPostgresAdminRepository(db *sql.DB) *PostgresAdminRepository {
	return &PostgresAdminRepository{db: db}
}

func (r *PostgresAdminRepository) GetSettings(ctx context.Context) (*Settings, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	var st Settings
	err := r.db.QueryRowContext(ctx, `
		SELECT enabled, assistant_name, greeting_message, system_instructions,
		       chat_model, embed_model, temperature, max_tokens, rate_limit_per_min,
		       updated_by, updated_at
		FROM ai_assistant_settings
		WHERE id = 1
	`).Scan(
		&st.Enabled, &st.AssistantName, &st.GreetingMessage, &st.SystemInstructions,
		&st.ChatModel, &st.EmbedModel, &st.Temperature, &st.MaxTokens, &st.RateLimitPerMin,
		&st.UpdatedBy, &st.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *PostgresAdminRepository) SaveSettings(ctx context.Context, s Settings, actor string) (Settings, error) {
	if r == nil || r.db == nil {
		return s, errors.New("admin repository unavailable")
	}
	var out Settings
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO ai_assistant_settings (
			id, enabled, assistant_name, greeting_message, system_instructions,
			chat_model, embed_model, temperature, max_tokens, rate_limit_per_min, updated_by, updated_at
		) VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			assistant_name = EXCLUDED.assistant_name,
			greeting_message = EXCLUDED.greeting_message,
			system_instructions = EXCLUDED.system_instructions,
			chat_model = EXCLUDED.chat_model,
			embed_model = EXCLUDED.embed_model,
			temperature = EXCLUDED.temperature,
			max_tokens = EXCLUDED.max_tokens,
			rate_limit_per_min = EXCLUDED.rate_limit_per_min,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()
		RETURNING enabled, assistant_name, greeting_message, system_instructions,
		          chat_model, embed_model, temperature, max_tokens, rate_limit_per_min,
		          updated_by, updated_at
	`, s.Enabled, s.AssistantName, s.GreetingMessage, s.SystemInstructions,
		s.ChatModel, s.EmbedModel, s.Temperature, s.MaxTokens, s.RateLimitPerMin, firstOr(actor, "admin"),
	).Scan(
		&out.Enabled, &out.AssistantName, &out.GreetingMessage, &out.SystemInstructions,
		&out.ChatModel, &out.EmbedModel, &out.Temperature, &out.MaxTokens, &out.RateLimitPerMin,
		&out.UpdatedBy, &out.UpdatedAt,
	)
	return out, err
}

func (r *PostgresAdminRepository) ListCustomKnowledge(ctx context.Context, activeOnly bool) ([]CustomKnowledgeItem, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	query := `
		SELECT id::text, topic, trigger_keywords, content, reference_url, priority, is_active, created_by, updated_at
		FROM ai_custom_knowledge
	`
	if activeOnly {
		query += ` WHERE is_active = TRUE `
	}
	query += ` ORDER BY priority DESC, updated_at DESC LIMIT 200`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CustomKnowledgeItem
	for rows.Next() {
		var it CustomKnowledgeItem
		if err := rows.Scan(&it.ID, &it.Topic, &it.TriggerKeywords, &it.Content, &it.ReferenceURL, &it.Priority, &it.IsActive, &it.CreatedBy, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *PostgresAdminRepository) CreateCustomKnowledge(ctx context.Context, item CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	if r == nil || r.db == nil {
		return item, errors.New("admin repository unavailable")
	}
	var out CustomKnowledgeItem
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO ai_custom_knowledge (topic, trigger_keywords, content, reference_url, priority, is_active, created_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id::text, topic, trigger_keywords, content, reference_url, priority, is_active, created_by, updated_at
	`, item.Topic, item.TriggerKeywords, item.Content, item.ReferenceURL, item.Priority, item.IsActive, firstOr(actor, "admin")).Scan(
		&out.ID, &out.Topic, &out.TriggerKeywords, &out.Content, &out.ReferenceURL, &out.Priority, &out.IsActive, &out.CreatedBy, &out.UpdatedAt,
	)
	return out, err
}

func (r *PostgresAdminRepository) UpdateCustomKnowledge(ctx context.Context, id string, item CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	if r == nil || r.db == nil {
		return item, errors.New("admin repository unavailable")
	}
	var out CustomKnowledgeItem
	err := r.db.QueryRowContext(ctx, `
		UPDATE ai_custom_knowledge
		SET topic = $2, trigger_keywords = $3, content = $4, reference_url = $5,
		    priority = $6, is_active = $7, created_by = $8, updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING id::text, topic, trigger_keywords, content, reference_url, priority, is_active, created_by, updated_at
	`, id, item.Topic, item.TriggerKeywords, item.Content, item.ReferenceURL, item.Priority, item.IsActive, firstOr(actor, "admin")).Scan(
		&out.ID, &out.Topic, &out.TriggerKeywords, &out.Content, &out.ReferenceURL, &out.Priority, &out.IsActive, &out.CreatedBy, &out.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, err
}

func (r *PostgresAdminRepository) DeleteCustomKnowledge(ctx context.Context, id string) error {
	if r == nil || r.db == nil {
		return errors.New("admin repository unavailable")
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM ai_custom_knowledge WHERE id = $1::uuid`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func validateReferenceURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return true
	}
	return strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://")
}
