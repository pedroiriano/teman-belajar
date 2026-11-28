package learning

import (
	"context"
	"testing"
)

type formalProgressProvider struct{ LearningProvider }

func (*formalProgressProvider) ResolveCurrentUser(context.Context, FederatedIdentity) (*LearningUser, error) {
	return &LearningUser{ID: 13}, nil
}
func (*formalProgressProvider) ListUserCourses(context.Context, *LearningUser) ([]EnrolledCourse, error) {
	value := 100.0
	return []EnrolledCourse{{ID: 28, Progress: &value, CompletionStatus: "unavailable"}}, nil
}
func (*formalProgressProvider) GetCourseCompletion(context.Context, *LearningUser, int) (*CourseCompletion, error) {
	panic("core report endpoint must not be called when plugin supplied formal completion")
}
func (*formalProgressProvider) GetUserCertificates(context.Context, *LearningUser) ([]UserCertificate, error) {
	return nil, nil
}
func (*formalProgressProvider) ListCourses(context.Context, CourseFilter) ([]LearningCourse, error) {
	return nil, nil
}
func (*formalProgressProvider) GetCourseGrades(context.Context, *LearningUser, int) ([]GradeItem, error) {
	return nil, nil
}

func TestActivityHundredDoesNotBecomeFormalCompletion(t *testing.T) {
	svc := NewService(&formalProgressProvider{})
	completion, err := svc.GetMyCourseCompletion(context.Background(), FederatedIdentity{Subject: "participant"}, 28)
	if err != nil || completion.Completed || completion.Status != "unavailable" {
		t.Fatalf("formal completion: %#v %v", completion, err)
	}
	transcript, err := svc.GetMyTranscript(context.Background(), FederatedIdentity{Subject: "participant"})
	if err != nil || transcript.Summary.CompletedCourses != 0 || transcript.Courses[0].Completed || transcript.Courses[0].CompletedAt != nil {
		t.Fatalf("activity completion must not manufacture course graduation: %#v %v", transcript, err)
	}
}
