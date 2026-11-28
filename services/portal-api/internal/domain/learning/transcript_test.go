package learning

import (
	"context"
	"testing"
)

type transcriptProvider struct {
	formalProgressProvider
	courses []EnrolledCourse
	grades  []GradeItem
	fail    bool
}

func (p *transcriptProvider) ListUserCourses(context.Context, *LearningUser) ([]EnrolledCourse, error) {
	return p.courses, nil
}
func (p *transcriptProvider) GetCourseGrades(context.Context, *LearningUser, int) ([]GradeItem, error) {
	if p.fail {
		return nil, ErrMoodleUnavailable
	}
	return p.grades, nil
}
func (p *transcriptProvider) GetUserCertificates(context.Context, *LearningUser) ([]UserCertificate, error) {
	if p.fail {
		return nil, ErrMoodleUnavailable
	}
	return []UserCertificate{{CourseID: 28, Code: "private", TimeCreated: 456}}, nil
}

func TestTranscriptNeverInventsAcademicEvidence(t *testing.T) {
	p := 100.0
	completedAt := int64(123)
	activityGrade := 95.0
	totalGrade := 0.0
	provider := &transcriptProvider{courses: []EnrolledCourse{{ID: 28, Progress: &p, Completed: true, CompletedAt: &completedAt, GradesVisible: true}}, grades: []GradeItem{{ItemType: "mod", Grade: &activityGrade, GradeMax: 100}, {ItemType: "course", Grade: &totalGrade, GradeMax: 100}}}
	result, err := NewService(provider).GetMyTranscript(context.Background(), FederatedIdentity{})
	if err != nil {
		t.Fatal(err)
	}
	item := result.Courses[0]
	if item.FinalGrade != "0.0" || !result.Summary.AverageScoreAvailable || *item.CompletedAt != 123 || *item.CertificateIssuedAt != 456 || item.VerificationURL != "" || result.Summary.LearningHoursAvailable || result.Summary.TotalLearningHours != 0 {
		t.Fatalf("invalid provenance: %#v %#v", item, result.Summary)
	}
	provider.grades = nil
	result, _ = NewService(provider).GetMyTranscript(context.Background(), FederatedIdentity{})
	if result.Courses[0].FinalGrade != "Belum tersedia" || result.Summary.AverageScoreAvailable {
		t.Fatal("progress or completion became a grade")
	}
	provider.grades = []GradeItem{{ItemType: "course", Grade: &activityGrade, GradeMax: 100, Hidden: true}}
	result, _ = NewService(provider).GetMyTranscript(context.Background(), FederatedIdentity{})
	if result.Courses[0].GradeState == "available" {
		t.Fatal("hidden grade exposed")
	}
	provider.fail = true
	result, err = NewService(provider).GetMyTranscript(context.Background(), FederatedIdentity{})
	if err != nil || len(result.Courses) != 1 || len(result.Warnings) != 2 || result.Summary.CertificatesAvailable {
		t.Fatal("partial outage discarded data or was hidden")
	}
}
