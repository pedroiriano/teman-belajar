package dashboard

import (
	"context"
	"errors"
	"teman-belajar-api/internal/domain/learning"
	"testing"
)

type summaryStub struct{ Repository }

func (summaryStub) GetSummary(context.Context, int) (*Summary, error) {
	return &Summary{KPI: KPI{TotalPublished: 9}}, nil
}

type coursesStub struct{ err error }

func (c coursesStub) ListCourses(context.Context, learning.CourseFilter) ([]learning.LearningCourse, error) {
	return []learning.LearningCourse{{ID: 28}, {ID: 29}}, c.err
}
func TestMoodleInventoryDoesNotInventLearnersOrZeroOnFailure(t *testing.T) {
	svc := NewService(summaryStub{})
	svc.SetCourseSource(coursesStub{})
	item, err := svc.GetSummary(context.Background())
	if err != nil || !item.Moodle.Available || item.Moodle.TotalCourses == nil || *item.Moodle.TotalCourses != 2 || item.Moodle.ObservedAt == nil {
		t.Fatal("live course inventory missing")
	}
	svc.SetCourseSource(coursesStub{err: errors.New("unavailable")})
	item, err = svc.GetSummary(context.Background())
	if err != nil || item.Moodle.Available || item.Moodle.TotalCourses != nil || item.KPI.TotalPublished != 9 {
		t.Fatal("Moodle outage hid Portal data or fabricated zero")
	}
}
