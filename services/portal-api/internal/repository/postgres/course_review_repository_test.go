package postgres

import (
	"teman-belajar-api/internal/domain/coursereview"
	"testing"
)

func TestCourseReviewAdminOrder(t *testing.T) {
	for _, tc := range []struct{ sort, direction, want string }{
		{"rating", "asc", "rating ASC, id ASC"},
		{"author_name", "desc", "author_name DESC, id ASC"},
		{"rating; DROP TABLE training_program_reviews", "ASC;SELECT", "created_at DESC, id ASC"},
	} {
		got := courseReviewAdminOrder(coursereview.AdminFilter{SortBy: tc.sort, SortDirection: tc.direction})
		if got != tc.want {
			t.Fatalf("unsafe or incorrect order: %q", got)
		}
	}
}
