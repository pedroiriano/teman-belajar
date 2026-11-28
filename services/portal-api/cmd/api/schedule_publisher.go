package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"log"
	"time"

	"teman-belajar-api/internal/domain/schedule"
)

// CompositeEntityPublisher handles publishing individual content items by module.
type CompositeEntityPublisher struct {
	db         *sql.DB
	publishers map[string]func(context.Context, string) error
}

func NewCompositeEntityPublisher(db *sql.DB) *CompositeEntityPublisher {
	return &CompositeEntityPublisher{db: db, publishers: make(map[string]func(context.Context, string) error)}
}

var _ schedule.EntityPublisher = (*CompositeEntityPublisher)(nil)

// ValidatePublication checks the authoritative content state without changing it.
func (p *CompositeEntityPublisher) publicationStatus(ctx context.Context, entityType, entityID string) (string, error) {
	if _, err := uuid.Parse(entityID); err != nil {
		return "", fmt.Errorf("%w: a real content ID is required", schedule.ErrInvalidInput)
	}
	var query string
	switch entityType {
	case "news", "announcements", "knowledge", "microlearning", "training_programs", "faqs":
		table := map[string]string{"news": "news", "announcements": "announcements", "knowledge": "knowledge_articles", "microlearning": "microlearning_items", "training_programs": "training_programs", "faqs": "faq_items"}[entityType]
		query = "SELECT status FROM " + table + " WHERE id=$1"
	case "learning_paths":
		query = `SELECT v.status FROM learning_paths p JOIN learning_path_versions v ON v.path_id=p.id AND v.version_number=p.latest_version_number WHERE p.id=$1 AND p.archived_at IS NULL`
	default:
		return "", fmt.Errorf("%w: use the owning module for this activity", schedule.ErrInvalidInput)
	}
	var status string
	if err := p.db.QueryRowContext(ctx, query, entityID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%w: content not found", schedule.ErrInvalidInput)
		}
		return "", fmt.Errorf("read publication source: %w", err)
	}
	return status, nil
}
func (p *CompositeEntityPublisher) ValidatePublication(ctx context.Context, entityType, entityID string) error {
	status, err := p.publicationStatus(ctx, entityType, entityID)
	if err != nil {
		return err
	}
	if status != "approved" {
		return fmt.Errorf("%w: content must be approved", schedule.ErrInvalidInput)
	}
	return nil
}
func (p *CompositeEntityPublisher) PublishEntity(ctx context.Context, entityType, entityID string) error {
	status, err := p.publicationStatus(ctx, entityType, entityID)
	if err != nil {
		return err
	}
	if status == "published" {
		return nil
	} // Idempotent recovery after a successful module transition.
	if status != "approved" {
		return fmt.Errorf("%w: content must be approved", schedule.ErrInvalidInput)
	}
	publish, ok := p.publishers[entityType]
	if !ok {
		return fmt.Errorf("publication adapter unavailable: %s", entityType)
	}
	return publish(ctx, entityID)
}

func runSchedulePublisher(ctx context.Context, service *schedule.Service) {
	run := func() {
		executed, err := service.ExecutePending(ctx, time.Now())
		if err != nil {
			log.Printf("Schedule publisher error: %v", err)
			return
		}
		if executed > 0 {
			log.Printf("Schedule publisher successfully auto-published %d scheduled items", executed) // #nosec G706 -- integer count
		}
	}

	// Initial run on startup
	run()

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
