package learningjourney

import (
	"context"
	"errors"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusInReview  Status = "in_review"
	StatusApproved  Status = "approved"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
)

var (
	ErrValidation        = errors.New("learning journey validation failed")
	ErrNotFound          = errors.New("learning journey not found")
	ErrForbidden         = errors.New("learning journey operation forbidden")
	ErrConflict          = errors.New("learning journey version conflict")
	ErrInvalidTransition = errors.New("invalid learning journey transition")
)

type JourneyPath struct {
	LearningPathID      string   `json:"learning_path_id"`
	Slug                string   `json:"slug"`
	Title               string   `json:"title"`
	Summary             string   `json:"summary,omitempty"`
	JPCredits           float64  `json:"jp_credits"`
	SortOrder           int      `json:"sort_order"`
	Required            bool     `json:"required"`
	PrerequisitePathIDs []string `json:"prerequisite_path_ids"`
	PrerequisiteTitles  []string `json:"prerequisite_titles,omitempty"`
}

type Journey struct {
	ID          string        `json:"id"`
	Slug        string        `json:"slug"`
	Title       string        `json:"title"`
	Summary     string        `json:"summary"`
	Description string        `json:"description"`
	AcademyName string        `json:"academy_name"`
	Status      Status        `json:"status"`
	Version     int64         `json:"version"`
	PublishedAt *time.Time    `json:"published_at,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Paths       []JourneyPath `json:"paths"`
}

type PathInput struct {
	LearningPathID      string   `json:"learning_path_id"`
	Required            bool     `json:"required"`
	PrerequisitePathIDs []string `json:"prerequisite_path_ids"`
}

type Input struct {
	Slug            string      `json:"slug"`
	Title           string      `json:"title"`
	Summary         string      `json:"summary"`
	Description     string      `json:"description"`
	AcademyName     string      `json:"academy_name,omitempty"`
	Paths           []PathInput `json:"paths"`
	ExpectedVersion int64       `json:"expected_version"`
}

type Filter struct {
	Query    string
	Status   string
	Academy  string
	Page     int
	PageSize int
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type List struct {
	Data       []Journey  `json:"data"`
	Pagination Pagination `json:"pagination"`
}

type StageProgress struct {
	LearningPathID     string   `json:"learning_path_id"`
	Slug               string   `json:"slug"`
	Title              string   `json:"title"`
	Summary            string   `json:"summary,omitempty"`
	JPCredits          float64  `json:"jp_credits"`
	Required           bool     `json:"required"`
	ProgressPercent    float64  `json:"progress_percent"`
	State              string   `json:"state"` // completed, in_progress, available, locked
	Locked             bool     `json:"locked"`
	WarningLabel       string   `json:"warning_label,omitempty"`
	UnmetPrerequisites []string `json:"unmet_prerequisites,omitempty"`
}

type Progress struct {
	Journey         Journey         `json:"journey"`
	ProgressPercent float64         `json:"progress_percent"`
	CompletedPaths  int             `json:"completed_paths"`
	TotalPaths      int             `json:"total_paths"`
	Stages          []StageProgress `json:"stages"`
	NextStage       *StageProgress  `json:"next_stage,omitempty"`
}

type Repository interface {
	Create(context.Context, *Journey, string) error
	Update(context.Context, *Journey, int64, string) error
	GetByID(context.Context, string) (*Journey, error)
	GetPublishedBySlug(context.Context, string) (*Journey, error)
	ListPublic(context.Context, Filter) ([]Journey, int, error)
	ListAdmin(context.Context, Filter) ([]Journey, int, error)
}
