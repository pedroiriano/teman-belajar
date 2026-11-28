package learningpath

import (
	"context"
	"teman-belajar-api/internal/domain/learning"
	domain "teman-belajar-api/internal/domain/learningpath"
	"testing"
)

type courseSpy struct {
	identity learning.FederatedIdentity
	courses  []learning.EnrolledCourse
}

func (s *courseSpy) ListCourses(context.Context, learning.CourseFilter) ([]learning.LearningCourse, error) {
	return nil, nil
}
func (s *courseSpy) ResolveCurrentUser(_ context.Context, id learning.FederatedIdentity) (*learning.LearningUser, error) {
	s.identity = id
	return &learning.LearningUser{ID: 7}, nil
}
func (s *courseSpy) ListUserCourses(context.Context, *learning.LearningUser) ([]learning.EnrolledCourse, error) {
	return s.courses, nil
}
func TestProgressUsesValidatedMoodleIdentityAndCompletion(t *testing.T) {
	percent := 100.0
	courses := &courseSpy{courses: []learning.EnrolledCourse{{ID: 10, Progress: &percent}}}
	adapter := NewSourceAdapter(courses, nil, nil, nil, nil, "https://moodle.example")
	items := []domain.Item{{Key: "course", Kind: domain.KindCourse, SourceRef: "10"}}
	identity := domain.LearnerIdentity{Subject: "learner", Username: "linked-user", Email: "learner@example.test"}
	result, _ := adapter.ProgressForLearner(context.Background(), items, identity)
	if courses.identity.Subject != identity.Subject || courses.identity.Username != identity.Username || courses.identity.Email != identity.Email {
		t.Fatal("validated identity hints were lost")
	}
	if result["course"].State == "completed" {
		t.Fatal("percentage must not replace formal completion")
	}
	courses.courses[0].Completed = true
	result, _ = adapter.ProgressForLearner(context.Background(), items, identity)
	if result["course"].State != "completed" || result["course"].Progress != 100 {
		t.Fatal("formal completion was lost")
	}
}
func TestEditorialPathDoesNotCallUnrelatedMoodleOrEngagement(t *testing.T) {
	adapter := NewSourceAdapter(nil, nil, nil, nil, nil, "")
	result, _ := adapter.ProgressForLearner(context.Background(), nil, domain.LearnerIdentity{Subject: "learner"})
	if len(result) != 0 {
		t.Fatal("empty path returned progress")
	}
}
