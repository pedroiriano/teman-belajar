package moodle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"teman-belajar-api/internal/domain/learning"
	"testing"
)

func TestCourseCategoryEntitiesArePlainText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":28,"visible":1,"categoryname":"Audit &amp; Infrastruktur"}]`))
	}))
	defer server.Close()
	courses, err := NewClient(Config{BaseURL: server.URL, Token: "fixture"}).ListCourses(context.Background(), learning.CourseFilter{})
	if err != nil || len(courses) != 1 || courses[0].Category != "Audit & Infrastruktur" {
		t.Fatalf("category rendering: %#v %v", courses, err)
	}
}

func TestLearnerGradeVisibilityContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("wsfunction") != "local_temanbelajar_get_user_course_grades" || r.Form.Get("userid") != "13" || r.Form.Get("courseid") != "28" {
			t.Error("wrong learner grade contract")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"usergrades":[{"gradeitems":[{"id":1,"itemtype":"course","graderaw":0,"grademax":100},{"id":2,"graderaw":99,"gradeishidden":true},{"id":3,"graderaw":99,"gradehiddenbydate":true},{"id":4,"graderaw":99,"gradeneedsupdate":true}]}]}`))
	}))
	defer server.Close()
	got, err := NewClient(Config{BaseURL: server.URL, Token: "fixture"}).GetCourseGrades(context.Background(), &learning.LearningUser{ID: 13}, 28)
	if err != nil || len(got) != 1 || got[0].ItemType != "course" || got[0].Grade == nil || *got[0].Grade != 0 {
		t.Fatalf("visibility or zero lost: %#v %v", got, err)
	}
}
