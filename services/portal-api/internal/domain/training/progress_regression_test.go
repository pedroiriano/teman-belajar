package training

import (
	"context"
	"teman-belajar-api/internal/domain/learning"
	"testing"
)

func TestUnknownProgressIsNotFreshZero(t *testing.T) {
	provider := &fakeLearning{courses: []learning.LearningCourse{{ID: 10, Visible: true}, {ID: 20, Visible: true}}, enrolled: []learning.EnrolledCourse{{ID: 10}}}
	svc := NewService(&fakeRepository{item: publishedProgram()}, provider, nil, "https://moodle.test")
	result, err := svc.GetProgress(context.Background(), "kepemimpinan-dasar", learning.FederatedIdentity{Subject: "learner"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProgressPercent != nil || result.Courses[0].Progress != nil || result.Provenance.State != "degraded" || result.EnrolledCourses != 1 || result.CTA.Kind != "start" {
		t.Fatalf("unknown progress must preserve access and degradation: %#v", result)
	}
}

func TestProgressRereadsMoodleAndDoesNotInventFormalCompletion(t *testing.T) {
	progress := 25.0
	provider := &fakeLearning{courses: []learning.LearningCourse{{ID: 10, Visible: true}, {ID: 20, Visible: true}}, enrolled: []learning.EnrolledCourse{{ID: 10, Progress: &progress}, {ID: 20, Completed: true}}}
	svc := NewService(&fakeRepository{item: publishedProgram()}, provider, nil, "https://moodle.test")
	for _, value := range []float64{25, 100} {
		progress = value
		result, err := svc.GetProgress(context.Background(), "kepemimpinan-dasar", learning.FederatedIdentity{Subject: "learner"})
		if err != nil {
			t.Fatal(err)
		}
		if result.ProgressPercent == nil || *result.ProgressPercent != (value+100)/2 || result.CompletedCourses != 1 || result.Courses[0].LearnerState != "enrolled" || result.CTA.Kind != "start" {
			t.Fatalf("activity progress must stay separate from formal completion: %#v", result)
		}
	}
	provider.enrolled[0].Completed = true
	result, _ := svc.GetProgress(context.Background(), "kepemimpinan-dasar", learning.FederatedIdentity{Subject: "learner"})
	if result.CompletedCourses != 2 || result.CTA.Kind != "review" {
		t.Fatalf("official completion must update CTA: %#v", result)
	}
}
