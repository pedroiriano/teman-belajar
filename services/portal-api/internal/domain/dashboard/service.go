package dashboard

import (
	"context"
	"teman-belajar-api/internal/domain/learning"
	"time"
)

const defaultReviewLimit = 25

// Service orchestrates the dashboard summary retrieval.
type Service struct {
	repo    Repository
	courses interface {
		ListCourses(context.Context, learning.CourseFilter) ([]learning.LearningCourse, error)
	}
}

// NewService creates a new dashboard Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// GetSummary returns the aggregated admin dashboard summary.
func (s *Service) GetSummary(ctx context.Context) (*Summary, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	summary, err := s.repo.GetSummary(ctx, defaultReviewLimit)
	if err != nil {
		return nil, err
	}
	if s.courses != nil {
		sourceCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		courses, sourceErr := s.courses.ListCourses(sourceCtx, learning.CourseFilter{})
		cancel()
		if sourceErr == nil {
			count := len(courses)
			now := time.Now().UTC()
			summary.Moodle = MoodleInventory{Available: true, TotalCourses: &count, ObservedAt: &now}
		}
	}
	summary.GeneratedAt = time.Now().UTC()
	return summary, nil
}

// GetWorkflowItems returns editorial workflow items matching the filter.
func (s *Service) GetWorkflowItems(ctx context.Context, filter WorkflowFilter) ([]WorkflowItem, error) {
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 150
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.repo.GetWorkflowItems(ctx, filter)
}

func (s *Service) SetCourseSource(source interface {
	ListCourses(context.Context, learning.CourseFilter) ([]learning.LearningCourse, error)
}) {
	s.courses = source
}
